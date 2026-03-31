package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/aspect-build/umeng-cli/internal/config"
)

func newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "管理配置",
	}
	cmd.AddCommand(newConfigShowCmd(), newConfigSetCmd())
	return cmd
}

func newConfigShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "显示当前配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.Load(flagAPIKey, flagAPISecurity)
			if writer == nil {
				initWriter()
			}
			if writer.IsJSON() {
				writer.OK(cfg, "配置信息", nil)
				return nil
			}

			masked := "***"
			if cfg.APISecurity == "" {
				masked = "(未设置)"
			}
			apiKeyDisplay := "***"
			if cfg.APIKey == "" {
				apiKeyDisplay = "(未设置)"
			}

			writer.Detail([][2]string{
				{"API Key", apiKeyDisplay},
				{"API Security", masked},
				{"默认应用", orDefault(cfg.DefaultApp, "(未设置)")},
				{"配置目录", config.GlobalConfigDir()},
			}, nil)
			return nil
		},
	}
}

func newConfigSetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "set <key> <value>",
		Short: "设置配置项 (api_key, api_security, default_app)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if writer == nil {
				initWriter()
			}
			if err := config.Save(args[0], args[1]); err != nil {
				return fmt.Errorf("保存配置失败: %w", err)
			}
			writer.Success(fmt.Sprintf("已设置 %s", args[0]))
			return nil
		},
	}
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
