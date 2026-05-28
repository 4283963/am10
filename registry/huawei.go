package registry

import (
	"context"
	"fmt"
	"os/exec"
)

type HuaweiClient struct {
	baseClient
}

func NewHuaweiClient() (*HuaweiClient, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, err
	}

	region := GetConfigValue("HUAWEI_REGION", cfg.Huawei.Region)
	if region == "" {
		region = "cn-south-1"
	}

	namespace := GetConfigValue("HUAWEI_NAMESPACE", cfg.Huawei.Namespace)
	endpoint := fmt.Sprintf("swr.%s.myhuaweicloud.com", region)
	if namespace != "" {
		endpoint = fmt.Sprintf("%s/%s", endpoint, namespace)
	}

	client := &HuaweiClient{
		baseClient: baseClient{
			name:     "华为云容器镜像服务 SWR",
			endpoint: endpoint,
		},
	}

	if err := client.ensureLogin(cfg); err != nil {
		return nil, err
	}

	return client, nil
}

func (c *HuaweiClient) Name() string {
	if c == nil {
		return ""
	}
	return c.baseClient.Name()
}

func (c *HuaweiClient) Endpoint() string {
	if c == nil {
		return ""
	}
	return c.baseClient.Endpoint()
}

func (c *HuaweiClient) PullImage(ctx context.Context, image string, cb ProgressCallback) error {
	if c == nil {
		printAuthGuide("华为云", []string{"HUAWEI_USERNAME", "HUAWEI_PASSWORD"}, "huawei")
		return ErrAuthMissing("华为云")
	}
	return c.baseClient.PullImage(ctx, image, cb)
}

func (c *HuaweiClient) PushImage(ctx context.Context, image string, cb ProgressCallback) error {
	if c == nil {
		printAuthGuide("华为云", []string{"HUAWEI_USERNAME", "HUAWEI_PASSWORD"}, "huawei")
		return ErrAuthMissing("华为云")
	}
	return c.baseClient.PushImage(ctx, image, cb)
}

func (c *HuaweiClient) TagImage(sourceImage, targetImage string) error {
	if c == nil {
		printAuthGuide("华为云", []string{"HUAWEI_USERNAME", "HUAWEI_PASSWORD"}, "huawei")
		return ErrAuthMissing("华为云")
	}
	return c.baseClient.TagImage(sourceImage, targetImage)
}

func (c *HuaweiClient) ImageExists(image string) (bool, error) {
	if c == nil {
		return false, ErrAuthMissing("华为云")
	}
	return c.baseClient.ImageExists(image)
}

func (c *HuaweiClient) ensureLogin(cfg *Config) error {
	if c == nil {
		printAuthGuide("华为云", []string{"HUAWEI_USERNAME", "HUAWEI_PASSWORD"}, "huawei")
		return ErrAuthMissing("华为云")
	}

	if cfg == nil {
		cfg = &Config{}
	}

	username := GetConfigValue("HUAWEI_USERNAME", cfg.Huawei.Username)
	password := GetConfigValue("HUAWEI_PASSWORD", cfg.Huawei.Password)
	region := GetConfigValue("HUAWEI_REGION", cfg.Huawei.Region)
	if region == "" {
		region = "cn-south-1"
	}

	if username == "" || password == "" {
		fmt.Println("  ⚠  未检测到华为云认证配置，将使用 Docker 本地已登录的凭据")
		fmt.Println("     如需显式配置，请设置环境变量或创建配置文件")
		return nil
	}

	loginEndpoint := fmt.Sprintf("swr.%s.myhuaweicloud.com", region)
	cmd := exec.Command("docker", "login",
		"--username", username,
		"--password", password,
		loginEndpoint)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("华为云 docker login 失败: %s", string(output))
	}

	fmt.Println("  ✓ 华为云镜像仓库登录成功")
	return nil
}
