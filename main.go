package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/liking008/gi-launcher-tui/internal/config"
	"github.com/liking008/gi-launcher-tui/internal/edition"
	"github.com/liking008/gi-launcher-tui/internal/tui"
)

// version is overridden at build time via -X main.version=...
var version = "dev"

func main() {
	var (
		cfgPath  = flag.String("config", "", "配置文件路径（默认 ~/.config/gi-launcher/config.json，也可用 GIH_LANCHER_CONFIG）")
		gameDir  = flag.String("game-dir", "", "覆盖游戏安装目录（仅本次运行）")
		editionK = flag.String("edition", "", "覆盖服务器：official_cn | bilibili | oversea（仅本次运行）")
		autoSave = flag.Bool("auto-save", true, "游戏退出时自动保存登录记录（--auto-save=false 关闭）")
		showVer  = flag.Bool("version", false, "显示版本号并退出")
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "用法: %s [选项]\n\n选项:\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVer {
		fmt.Println("gi-launcher-tui " + version)
		return
	}

	if *cfgPath != "" {
		_ = os.Setenv("GIH_LANCHER_CONFIG", *cfgPath)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	if *gameDir != "" {
		cfg.GameDir = *gameDir
	}
	if *editionK != "" {
		if _, err := edition.Get(*editionK); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		cfg.Edition = *editionK
	}
	autoSaveSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "auto-save" {
			autoSaveSet = true
		}
	})
	if autoSaveSet {
		cfg.AutoSaveLogin = *autoSave
	}

	model, err := tui.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "初始化失败: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "启动 TUI 失败: %v\n", err)
		os.Exit(1)
	}
}
