package registry

import (
	"context"
	"fmt"
	"os/exec"
)

type TencentClient struct {
	baseClient
}

func NewTencentClient() (*TencentClient, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, err
	}

	region := GetConfigValue("TENCENT_REGION", cfg.Tencent.Region)
	if region == "" {
		region = "ap-guangzhou"
	}

	namespace := GetConfigValue("TENCENT_NAMESPACE", cfg.Tencent.Namespace)
	endpoint := "ccr.ccs.tencentyun.com"
	if namespace != "" {
		endpoint = fmt.Sprintf("%s/%s", endpoint, namespace)
	}

	client := &TencentClient{
		baseClient: baseClient{
			name:     "腾讯云容器镜像服务 TCR",
			endpoint: endpoint,
		},
	}

	if err := client.ensureLogin(cfg); err != nil {
		return nil, err
	}

	return client, nil
}

func (c *TencentClient) Name() string {
	if c == nil {
		return ""
	}
	return c.baseClient.Name()
}

func (c *TencentClient) Endpoint() string {
	if c == nil {
		return ""
	}
	return c.baseClient.Endpoint()
}

func (c *TencentClient) PullImage(ctx context.Context, image string, cb ProgressCallback) error {
	if c == nil {
		printAuthGuide("腾讯云", []string{"TENCENT_SECRET_ID", "TENCENT_SECRET_KEY"}, "tencent")
		return ErrAuthMissing("腾讯云")
	}
	return c.baseClient.PullImage(ctx, image, cb)
}

func (c *TencentClient) PushImage(ctx context.Context, image string, cb ProgressCallback) error {
	if c == nil {
		printAuthGuide("腾讯云", []string{"TENCENT_SECRET_ID", "TENCENT_SECRET_KEY"}, "tencent")
		return ErrAuthMissing("腾讯云")
	}
	return c.baseClient.PushImage(ctx, image, cb)
}

func (c *TencentClient) TagImage(sourceImage, targetImage string) error {
	if c == nil {
		printAuthGuide("腾讯云", []string{"TENCENT_SECRET_ID", "TENCENT_SECRET_KEY"}, "tencent")
		return ErrAuthMissing("腾讯云")
	}
	return c.baseClient.TagImage(sourceImage, targetImage)
}

func (c *TencentClient) ImageExists(image string) (bool, error) {
	if c == nil {
		return false, ErrAuthMissing("腾讯云")
	}
	return c.baseClient.ImageExists(image)
}

func (c *TencentClient) ensureLogin(cfg *Config) error {
	if c == nil {
		printAuthGuide("腾讯云", []string{"TENCENT_SECRET_ID", "TENCENT_SECRET_KEY"}, "tencent")
		return ErrAuthMissing("腾讯云")
	}

	if cfg == nil {
		cfg = &Config{}
	}

	secretId := GetConfigValue("TENCENT_SECRET_ID", cfg.Tencent.SecretId)
	secretKey := GetConfigValue("TENCENT_SECRET_KEY", cfg.Tencent.SecretKey)

	if secretId == "" || secretKey == "" {
		fmt.Println("  ⚠  未检测到腾讯云认证配置，将使用 Docker 本地已登录的凭据")
		fmt.Println("     如需显式配置，请设置环境变量或创建配置文件")
		return nil
	}

	cmd := exec.Command("docker", "login",
		"--username", secretId,
		"--password", secretKey,
		"ccr.ccs.tencentyun.com")

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("腾讯云 docker login 失败: %s", string(output))
	}

	fmt.Println("  ✓ 腾讯云镜像仓库登录成功")
	return nil
}
