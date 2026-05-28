package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "skymcube",
	Short: "跨云平台镜像安全同步工具",
	Long: `skymcube 是一个跨云平台的 Docker 镜像安全同步工具。
支持在阿里云、腾讯云等不同云厂商的镜像仓库之间同步镜像，
同步前会进行漏洞扫描，确保镜像安全后再推送。`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
