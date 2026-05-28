package sync

import (
	"context"
	"fmt"
	"os"
	"skymcube/registry"
	"skymcube/scanner"

	"github.com/schollz/progressbar/v3"
)

type Options struct {
	Source      registry.Client
	Destination registry.Client
	Image       string
	SkipScan    bool
	ForcePush   bool
}

func Run(ctx context.Context, opts Options, s scanner.Scanner) error {
	fmt.Println("╔══════════════════════════════════════════════════════════╗")
	fmt.Println("║            skymcube - 跨云镜像安全同步工具              ║")
	fmt.Println("╠══════════════════════════════════════════════════════════╣")
	fmt.Printf("║  源仓库:     %-40s ║\n", opts.Source.Name())
	fmt.Printf("║  目标仓库:   %-40s ║\n", opts.Destination.Name())
	fmt.Printf("║  镜像:       %-40s ║\n", opts.Image)
	fmt.Println("╚══════════════════════════════════════════════════════════╝")

	srcImage := opts.Image
	dstImage := opts.Image

	if err := pullImage(ctx, opts.Source, srcImage); err != nil {
		return fmt.Errorf("拉取镜像失败: %w", err)
	}

	fmt.Println("\n✓ 镜像拉取完成")

	if !opts.SkipScan {
		fullSrcImage := fmt.Sprintf("%s/%s", opts.Source.Endpoint(), srcImage)
		summary, err := s.Scan(ctx, fullSrcImage)
		if err != nil {
			return fmt.Errorf("漏洞扫描失败: %w", err)
		}

		summary.Print()

		if summary.ExceedsSecurityThreshold() {
			summary.PrintBlockedVulns()
			fmt.Println("\033[1;31m✗ 安全阈值阻断：高危漏洞数量超过限制，同步已终止。此阻断无法通过 --force 绕过。\033[0m")
			os.Exit(2)
		}

		if summary.HasCriticalOrHigh() {
			if !opts.ForcePush {
				fmt.Println("\n✗ 发现严重或高危漏洞，同步终止。使用 --force 可强制推送（不推荐）")
				os.Exit(1)
			}
			fmt.Println("\n⚠  发现严重或高危漏洞，但使用 --force 选项，继续推送")
		} else if summary.HasVulnerabilities() {
			fmt.Println("\n⚠  发现低/中危漏洞，建议修复后再推送")
		} else {
			fmt.Println("\n✓ 未发现漏洞，镜像安全")
		}
	} else {
		fmt.Println("\n⚠  已跳过漏洞扫描")
	}

	if err := tagImage(opts.Source, opts.Destination, srcImage, dstImage); err != nil {
		return fmt.Errorf("标记镜像失败: %w", err)
	}

	if err := pushImage(ctx, opts.Destination, dstImage); err != nil {
		return fmt.Errorf("推送镜像失败: %w", err)
	}

	return nil
}

func pullImage(ctx context.Context, client registry.Client, image string) error {
	fmt.Println("\n[1/4] 📥 拉取镜像中...")

	bar := createProgressBar("拉取中")
	defer bar.Close()

	cb := func(current, total int64) {
		percent := int((current * 100) / total)
		if percent > 100 {
			percent = 100
		}
		bar.Set(percent)
	}

	if err := client.PullImage(ctx, image, cb); err != nil {
		return err
	}

	bar.Finish()
	return nil
}

func tagImage(src, dst registry.Client, srcImage, dstImage string) error {
	fmt.Println("\n[3/4] 🏷️  标记镜像中...")

	fullSrcImage := srcImage
	if src.Endpoint() != "" {
		fullSrcImage = fmt.Sprintf("%s/%s", src.Endpoint(), srcImage)
	}

	fullDstImage := dstImage
	if dst.Endpoint() != "" {
		fullDstImage = fmt.Sprintf("%s/%s", dst.Endpoint(), dstImage)
	}

	fmt.Printf("  → 标记: %s → %s\n", fullSrcImage, fullDstImage)

	cmd := fmt.Sprintf("docker tag %s %s", fullSrcImage, fullDstImage)
	fmt.Printf("  → 执行: %s\n", cmd)

	return src.TagImage(srcImage, dstImage)
}

func pushImage(ctx context.Context, client registry.Client, image string) error {
	fmt.Println("\n[4/4] 📤 推送镜像中...")

	bar := createProgressBar("推送中")
	defer bar.Close()

	cb := func(current, total int64) {
		percent := int((current * 100) / total)
		if percent > 100 {
			percent = 100
		}
		bar.Set(percent)
	}

	if err := client.PushImage(ctx, image, cb); err != nil {
		return err
	}

	bar.Finish()
	return nil
}

func createProgressBar(description string) *progressbar.ProgressBar {
	return progressbar.NewOptions(100,
		progressbar.OptionSetDescription(description),
		progressbar.OptionSetWidth(30),
		progressbar.OptionSetPredictTime(true),
		progressbar.OptionClearOnFinish(),
		progressbar.OptionShowCount(),
		progressbar.OptionShowIts(),
		progressbar.OptionSetTheme(progressbar.Theme{
			Saucer:        "█",
			SaucerHead:    "▌",
			SaucerPadding: "░",
			BarStart:      "╢",
			BarEnd:        "╟",
		}),
	)
}
