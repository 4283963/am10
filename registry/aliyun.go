package registry

import (
	"context"
	"fmt"
	"os/exec"
)

type AliyunClient struct {
	baseClient
}

func NewAliyunClient() (*AliyunClient, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, err
	}

	region := GetConfigValue("ALIYUN_REGION", cfg.Aliyun.Region)
	if region == "" {
		region = "cn-hangzhou"
	}

	namespace := GetConfigValue("ALIYUN_NAMESPACE", cfg.Aliyun.Namespace)
	endpoint := fmt.Sprintf("registry.%s.aliyuncs.com", region)
	if namespace != "" {
		endpoint = fmt.Sprintf("%s/%s", endpoint, namespace)
	}

	client := &AliyunClient{
		baseClient: baseClient{
			name:     "阿里云容器镜像服务 ACR",
			endpoint: endpoint,
		},
	}

	if err := client.ensureLogin(cfg); err != nil {
		return nil, err
	}

	return client, nil
}

func (c *AliyunClient) Name() string {
	if c == nil {
		return ""
	}
	return c.baseClient.Name()
}

func (c *AliyunClient) Endpoint() string {
	if c == nil {
		return ""
	}
	return c.baseClient.Endpoint()
}

func (c *AliyunClient) PullImage(ctx context.Context, image string, cb ProgressCallback) error {
	if c == nil {
		printAuthGuide("阿里云", []string{"ALIYUN_USERNAME", "ALIYUN_PASSWORD"}, "aliyun")
		return ErrAuthMissing("阿里云")
	}
	return c.baseClient.PullImage(ctx, image, cb)
}

func (c *AliyunClient) PushImage(ctx context.Context, image string, cb ProgressCallback) error {
	if c == nil {
		printAuthGuide("阿里云", []string{"ALIYUN_USERNAME", "ALIYUN_PASSWORD"}, "aliyun")
		return ErrAuthMissing("阿里云")
	}
	return c.baseClient.PushImage(ctx, image, cb)
}

func (c *AliyunClient) TagImage(sourceImage, targetImage string) error {
	if c == nil {
		printAuthGuide("阿里云", []string{"ALIYUN_USERNAME", "ALIYUN_PASSWORD"}, "aliyun")
		return ErrAuthMissing("阿里云")
	}
	return c.baseClient.TagImage(sourceImage, targetImage)
}

func (c *AliyunClient) ImageExists(image string) (bool, error) {
	if c == nil {
		return false, ErrAuthMissing("阿里云")
	}
	return c.baseClient.ImageExists(image)
}

func (c *AliyunClient) EnsureLoginTest() error {
	if c == nil {
		printAuthGuide("阿里云", []string{"ALIYUN_USERNAME", "ALIYUN_PASSWORD"}, "aliyun")
		return ErrAuthMissing("阿里云")
	}
	return nil
}

func (c *AliyunClient) ensureLogin(cfg *Config) error {
	if c == nil {
		printAuthGuide("阿里云", []string{"ALIYUN_USERNAME", "ALIYUN_PASSWORD"}, "aliyun")
		return ErrAuthMissing("阿里云")
	}

	if cfg == nil {
		cfg = &Config{}
	}

	username := GetConfigValue("ALIYUN_USERNAME", cfg.Aliyun.Username)
	password := GetConfigValue("ALIYUN_PASSWORD", cfg.Aliyun.Password)

	if username == "" || password == "" {
		fmt.Println("  ⚠  未检测到阿里云认证配置，将使用 Docker 本地已登录的凭据")
		fmt.Println("     如需显式配置，请设置环境变量或创建配置文件")
		return nil
	}

	region := GetConfigValue("ALIYUN_REGION", cfg.Aliyun.Region)
	if region == "" {
		region = "cn-hangzhou"
	}
	loginEndpoint := fmt.Sprintf("registry.%s.aliyuncs.com", region)

	cmd := exec.Command("docker", "login",
		"--username", username,
		"--password", password,
		loginEndpoint)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("阿里云 docker login 失败: %s", string(output))
	}

	fmt.Println("  ✓ 阿里云镜像仓库登录成功")
	return nil
}
