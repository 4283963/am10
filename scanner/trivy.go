package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Vulnerability struct {
	ID          string   `json:"VulnerabilityID"`
	Severity    string   `json:"Severity"`
	Title       string   `json:"Title"`
	Description string   `json:"Description"`
	Package     string   `json:"PkgName"`
	Version     string   `json:"InstalledVersion"`
	FixedVersion string  `json:"FixedVersion"`
	References  []string `json:"References"`
}

type ScanResult struct {
	Target          string          `json:"Target"`
	Vulnerabilities []Vulnerability `json:"Vulnerabilities"`
}

type TrivyReport struct {
	Results []ScanResult `json:"Results"`
}

const (
	SecurityThresholdHigh = 3
)

type VulnerabilitySummary struct {
	CriticalCount int
	HighCount     int
	MediumCount   int
	LowCount      int
	UnknownCount  int
	TotalCount    int
	Vulns         []Vulnerability
}

type Scanner interface {
	Scan(ctx context.Context, image string) (*VulnerabilitySummary, error)
	CheckInstalled() bool
}

type TrivyScanner struct {
	binaryPath string
}

func NewTrivyScanner() *TrivyScanner {
	return &TrivyScanner{
		binaryPath: "trivy",
	}
}

func (s *TrivyScanner) CheckInstalled() bool {
	_, err := exec.LookPath(s.binaryPath)
	return err == nil
}

func (s *TrivyScanner) Scan(ctx context.Context, image string) (*VulnerabilitySummary, error) {
	fmt.Println("\n[2/4] 🔍 漏洞扫描中...")

	if !s.CheckInstalled() {
		return nil, fmt.Errorf("未检测到 trivy 命令，请先安装 Trivy 扫描器: https://aquasecurity.github.io/trivy/latest/getting-started/installation/")
	}

	tmpFile, err := os.CreateTemp("", "trivy-report-*.json")
	if err != nil {
		return nil, fmt.Errorf("创建临时文件失败: %w", err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	args := []string{
		"image",
		"--format", "json",
		"--output", tmpFile.Name(),
		"--quiet",
		"--severity", "CRITICAL,HIGH,MEDIUM,LOW,UNKNOWN",
		image,
	}

	fmt.Printf("  → 扫描镜像: %s\n", image)

	cmd := exec.CommandContext(ctx, s.binaryPath, args...)
	cmd.Env = os.Environ()
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("Trivy 扫描失败: %w", err)
	}

	reportData, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		return nil, fmt.Errorf("读取扫描报告失败: %w", err)
	}

	var report TrivyReport
	if err := json.Unmarshal(reportData, &report); err != nil {
		return nil, fmt.Errorf("解析扫描报告失败: %w", err)
	}

	summary := &VulnerabilitySummary{}
	for _, result := range report.Results {
		for _, vuln := range result.Vulnerabilities {
			summary.Vulns = append(summary.Vulns, vuln)
			summary.TotalCount++

			switch strings.ToUpper(vuln.Severity) {
			case "CRITICAL":
				summary.CriticalCount++
			case "HIGH":
				summary.HighCount++
			case "MEDIUM":
				summary.MediumCount++
			case "LOW":
				summary.LowCount++
			default:
				summary.UnknownCount++
			}
		}
	}

	return summary, nil
}

func (s *VulnerabilitySummary) Print() {
	fmt.Println("\n┌─────────────────────────────────────────┐")
	fmt.Println("│           漏洞扫描结果                  │")
	fmt.Println("├─────────────────────────────────────────┤")
	fmt.Printf("│  严重 (CRITICAL): %-3d                    │\n", s.CriticalCount)
	fmt.Printf("│  高危 (HIGH):     %-3d                    │\n", s.HighCount)
	fmt.Printf("│  中危 (MEDIUM):   %-3d                    │\n", s.MediumCount)
	fmt.Printf("│  低危 (LOW):      %-3d                    │\n", s.LowCount)
	fmt.Printf("│  未知 (UNKNOWN):  %-3d                    │\n", s.UnknownCount)
	fmt.Println("├─────────────────────────────────────────┤")
	fmt.Printf("│  总计:            %-3d                    │\n", s.TotalCount)
	fmt.Println("└─────────────────────────────────────────┘")

	if s.TotalCount > 0 && len(s.Vulns) > 0 {
		fmt.Println("\n  前 5 个漏洞详情:")
		count := 0
		for _, v := range s.Vulns {
			if count >= 5 {
				break
			}
			severityColor := s.getSeverityColor(v.Severity)
			fmt.Printf("  %s[%s] %s - %s (包: %s v%s)\033[0m\n",
				severityColor, v.Severity, v.ID, v.Title, v.Package, v.Version)
			count++
		}
		if len(s.Vulns) > 5 {
			fmt.Printf("  ... 还有 %d 个漏洞未显示\n", len(s.Vulns)-5)
		}
	}
}

func (s *VulnerabilitySummary) HasCriticalOrHigh() bool {
	return s.CriticalCount > 0 || s.HighCount > 0
}

func (s *VulnerabilitySummary) HasVulnerabilities() bool {
	return s.TotalCount > 0
}

func (s *VulnerabilitySummary) HighAndAboveCount() int {
	return s.CriticalCount + s.HighCount
}

func (s *VulnerabilitySummary) ExceedsSecurityThreshold() bool {
	return s.HighAndAboveCount() > SecurityThresholdHigh
}

func (s *VulnerabilitySummary) GetHighAndAboveVulns() []Vulnerability {
	var result []Vulnerability
	for _, v := range s.Vulns {
		sev := strings.ToUpper(v.Severity)
		if sev == "CRITICAL" || sev == "HIGH" {
			result = append(result, v)
		}
	}
	return result
}

func (s *VulnerabilitySummary) PrintBlockedVulns() {
	highVulns := s.GetHighAndAboveVulns()
	if len(highVulns) == 0 {
		return
	}

	fmt.Println()
	fmt.Println("\033[1;31m╔══════════════════════════════════════════════════════════════════════════════╗\033[0m")
	fmt.Println("\033[1;31m║                        🚫 安全阈值阻断 - 同步已终止                          ║\033[0m")
	fmt.Println("\033[1;31m╠══════════════════════════════════════════════════════════════════════════════╣\033[0m")
	fmt.Printf("\033[1;31m║  高危及以上漏洞数量: %d > 阈值: %d                                     ║\033[0m\n",
		s.HighAndAboveCount(), SecurityThresholdHigh)
	fmt.Println("\033[1;31m║                                                                             ║\033[0m")
	fmt.Println("\033[1;31m║  被拦截的高危漏洞ID列表:                                                     ║\033[0m")
	fmt.Println("\033[1;31m║                                                                             ║\033[0m")

	for i, v := range highVulns {
		sevColor := s.getSeverityColor(v.Severity)
		fmt.Printf("\033[1;31m║   %2d. %s[%s] %-20s %-40s ║\033[0m\n",
			i+1, sevColor, v.Severity, v.ID, v.Title)
	}

	fmt.Println("\033[1;31m║                                                                             ║\033[0m")
	fmt.Println("\033[1;31m║  请修复上述高危漏洞后再尝试同步。此阻断无法通过 --force 绕过。               ║\033[0m")
	fmt.Println("\033[1;31m╚══════════════════════════════════════════════════════════════════════════════╝\033[0m")
	fmt.Println()
}

func (s *VulnerabilitySummary) getSeverityColor(severity string) string {
	switch strings.ToUpper(severity) {
	case "CRITICAL":
		return "\033[1;41m"
	case "HIGH":
		return "\033[1;31m"
	case "MEDIUM":
		return "\033[1;33m"
	case "LOW":
		return "\033[1;32m"
	default:
		return "\033[1;37m"
	}
}
