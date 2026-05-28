package cmd

import (
	"fmt"
	"os"
	"skymcube/registry"
	"skymcube/scanner"
	"skymcube/sync"

	"github.com/spf13/cobra"
)

var (
	fromRegistry string
	toRegistry   string
	imageName    string
	skipScan     bool
	forcePush    bool
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "在不同云厂商镜像仓库之间同步镜像",
	Long: `sync 命令用于将 Docker 镜像从一个云厂商的镜像仓库同步到另一个。
同步过程包括：拉取镜像、漏洞扫描、推送镜像三个步骤。
示例:
  skymcube sync --from ali --to tx --image nginx:latest
  skymcube sync --from ali --to tx --image myapp:v1.0 --skip-scan`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if fromRegistry == "" || toRegistry == "" || imageName == "" {
			return fmt.Errorf("必须指定 --from、--to 和 --image 参数")
		}

		supported := map[string]bool{"ali": true, "tx": true, "hw": true}
		if !supported[fromRegistry] {
			return fmt.Errorf("不支持的源仓库: %s (支持: ali, tx, hw)", fromRegistry)
		}
		if !supported[toRegistry] {
			return fmt.Errorf("不支持的目标仓库: %s (支持: ali, tx, hw)", toRegistry)
		}

		srcClient, err := registry.NewClient(fromRegistry)
		if err != nil {
			return fmt.Errorf("创建源仓库客户端失败: %w", err)
		}

		dstClient, err := registry.NewClient(toRegistry)
		if err != nil {
			return fmt.Errorf("创建目标仓库客户端失败: %w", err)
		}

		trivyScanner := scanner.NewTrivyScanner()

		syncOpts := sync.Options{
			Source:      srcClient,
			Destination: dstClient,
			Image:       imageName,
			SkipScan:    skipScan,
			ForcePush:   forcePush,
		}

		ctx := cmd.Context()
		if err := sync.Run(ctx, syncOpts, trivyScanner); err != nil {
			fmt.Fprintf(os.Stderr, "\n同步失败: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("\n✓ 同步完成！")
		return nil
	},
}

func init() {
	syncCmd.Flags().StringVar(&fromRegistry, "from", "", "源仓库类型 (ali: 阿里云, tx: 腾讯云, hw: 华为云)")
	syncCmd.Flags().StringVar(&toRegistry, "to", "", "目标仓库类型 (ali: 阿里云, tx: 腾讯云, hw: 华为云)")
	syncCmd.Flags().StringVar(&imageName, "image", "", "要同步的镜像名称 (如: nginx:latest)")
	syncCmd.Flags().BoolVar(&skipScan, "skip-scan", false, "跳过漏洞扫描（不推荐）")
	syncCmd.Flags().BoolVar(&forcePush, "force", false, "即使有低危漏洞也强制推送")
}
