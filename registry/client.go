package registry

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type ProgressCallback func(current, total int64)

type Client interface {
	Name() string
	Endpoint() string
	PullImage(ctx context.Context, image string, cb ProgressCallback) error
	PushImage(ctx context.Context, image string, cb ProgressCallback) error
	TagImage(sourceImage, targetImage string) error
	ImageExists(image string) (bool, error)
}

type RegistryConfig struct {
	Region     string `yaml:"region"`
	Namespace  string `yaml:"namespace"`
	Username   string `yaml:"username,omitempty"`
	Password   string `yaml:"password,omitempty"`
	SecretId   string `yaml:"secret_id,omitempty"`
	SecretKey  string `yaml:"secret_key,omitempty"`
}

type Config struct {
	Aliyun  RegistryConfig `yaml:"aliyun"`
	Tencent RegistryConfig `yaml:"tencent"`
	Huawei  RegistryConfig `yaml:"huawei"`
}

type baseClient struct {
	name     string
	endpoint string
}

var globalConfig *Config

func (c *baseClient) Name() string {
	if c == nil {
		return ""
	}
	return c.name
}

func (c *baseClient) Endpoint() string {
	if c == nil {
		return ""
	}
	return c.endpoint
}

func (c *baseClient) runDockerCommand(ctx context.Context, args ...string) ([]byte, error) {
	if c == nil {
		return nil, fmt.Errorf("客户端未初始化: baseClient 为 nil")
	}
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Env = os.Environ()
	return cmd.CombinedOutput()
}

func (c *baseClient) runDockerCommandWithProgress(ctx context.Context, cb ProgressCallback, args ...string) error {
	if c == nil {
		return fmt.Errorf("客户端未初始化: baseClient 为 nil")
	}

	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Env = os.Environ()

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("创建输出管道失败: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("创建错误管道失败: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动命令失败: %w", err)
	}

	go func() {
		buf := make([]byte, 4096)
		var total int64 = 100 * 1024 * 1024
		var current int64 = 0
		for {
			n, err := stdout.Read(buf)
			if n > 0 && cb != nil {
				current += int64(n)
				if current > total {
					total = current * 2
				}
				cb(current, total)
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				break
			}
		}
	}()

	go func() {
		buf := make([]byte, 4096)
		for {
			_, err := stderr.Read(buf)
			if err == io.EOF {
				break
			}
			if err != nil {
				break
			}
		}
	}()

	if err := cmd.Wait(); err != nil {
		if cb != nil {
			cb(100, 100)
		}
		return fmt.Errorf("docker 命令执行失败: %w", err)
	}

	if cb != nil {
		cb(100, 100)
	}
	return nil
}

func (c *baseClient) PullImage(ctx context.Context, image string, cb ProgressCallback) error {
	if c == nil {
		return fmt.Errorf("客户端未初始化，无法拉取镜像")
	}
	fullImage := c.buildFullImageName(image)
	fmt.Printf("  → 从 %s 拉取镜像: %s\n", c.name, fullImage)
	return c.runDockerCommandWithProgress(ctx, cb, "pull", fullImage)
}

func (c *baseClient) PushImage(ctx context.Context, image string, cb ProgressCallback) error {
	if c == nil {
		return fmt.Errorf("客户端未初始化，无法推送镜像")
	}
	fullImage := c.buildFullImageName(image)
	fmt.Printf("  → 推送到 %s: %s\n", c.name, fullImage)
	return c.runDockerCommandWithProgress(ctx, cb, "push", fullImage)
}

func (c *baseClient) TagImage(sourceImage, targetImage string) error {
	if c == nil {
		return fmt.Errorf("客户端未初始化，无法标记镜像")
	}
	srcFull := c.buildFullImageName(sourceImage)
	dstFull := c.buildFullImageName(targetImage)
	fmt.Printf("  → 标记镜像: %s → %s\n", srcFull, dstFull)

	cmd := exec.Command("docker", "tag", srcFull, dstFull)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("标记镜像失败: %s, %w", string(output), err)
	}
	return nil
}

func (c *baseClient) ImageExists(image string) (bool, error) {
	if c == nil {
		return false, fmt.Errorf("客户端未初始化，无法检查镜像")
	}
	fullImage := c.buildFullImageName(image)
	cmd := exec.Command("docker", "inspect", fullImage)
	err := cmd.Run()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (c *baseClient) buildFullImageName(image string) string {
	if c == nil || c.endpoint == "" {
		return image
	}
	return fmt.Sprintf("%s/%s", c.endpoint, image)
}

func LoadConfig() (*Config, error) {
	if globalConfig != nil {
		return globalConfig, nil
	}

	configPaths := []string{
		filepath.Join(os.Getenv("HOME"), ".skymcube", "config.yaml"),
		filepath.Join(".", "skymcube.yaml"),
		filepath.Join(".skymcube", "config.yaml"),
		os.Getenv("SKYMCUBE_CONFIG"),
	}

	var configPath string
	for _, p := range configPaths {
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err == nil {
			configPath = p
			break
		}
	}

	if configPath == "" {
		return &Config{}, nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败 [%s]: %w", configPath, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败 [%s]: %w", configPath, err)
	}

	globalConfig = &cfg
	fmt.Printf("  ✓ 已加载配置文件: %s\n", configPath)
	return globalConfig, nil
}

func GetConfigValue(envKey, yamlValue string) string {
	if envVal := os.Getenv(envKey); envVal != "" {
		return envVal
	}
	return yamlValue
}

func printAuthGuide(registryName string, requiredEnv []string, configKey string) {
	fmt.Println()
	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Printf("║  %s 认证配置缺失                                 ║\n", registryName)
	fmt.Println("╠══════════════════════════════════════════════════════════════╣")
	fmt.Println("║  请使用以下任一方式配置认证信息：                            ║")
	fmt.Println("║                                                             ║")
	fmt.Println("║  方式一：设置环境变量                                       ║")
	for _, env := range requiredEnv {
		fmt.Printf("║    export %s=<your-value>%s║\n", env, getPadding(len(env)))
	}
	fmt.Println("║                                                             ║")
	fmt.Println("║  方式二：创建配置文件                                       ║")
	fmt.Println("║    在 ~/.skymcube/config.yaml 或当前目录 skymcube.yaml 中添加：║")
	fmt.Println("║                                                             ║")
	fmt.Printf("║    %s:                                              ║\n", configKey)
	fmt.Println("║      region: cn-hangzhou                                    ║")
	fmt.Println("║      namespace: your-namespace                              ║")

	if registryName == "腾讯云" {
		fmt.Println("║      secret_id: your-secret-id                              ║")
		fmt.Println("║      secret_key: your-secret-key                            ║")
	} else {
		fmt.Println("║      username: your-username                                ║")
		fmt.Println("║      password: your-password                                ║")
	}

	fmt.Println("║                                                             ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")
	fmt.Println()
}

func getPadding(keyLen int) string {
	paddingLen := 43 - keyLen - len("<your-value>")
	if paddingLen < 0 {
		paddingLen = 0
	}
	padding := make([]byte, paddingLen)
	for i := range padding {
		padding[i] = ' '
	}
	return string(padding)
}

func ErrAuthMissing(registryName string) error {
	return errors.New(registryName + " 认证配置缺失")
}

func NewClient(registryType string) (Client, error) {
	switch registryType {
	case "ali":
		return NewAliyunClient()
	case "tx":
		return NewTencentClient()
	case "hw":
		return NewHuaweiClient()
	default:
		return nil, fmt.Errorf("不支持的仓库类型: %s (支持: ali, tx, hw)", registryType)
	}
}
