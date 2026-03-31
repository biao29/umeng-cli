package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/aspect-build/umeng-cli/internal/config"
	"github.com/aspect-build/umeng-cli/internal/harness"
)

func newDoctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "检查配置和 Agent 集成状态",
		RunE: func(cmd *cobra.Command, args []string) error {
			if writer == nil {
				initWriter()
			}

			fmt.Fprintln(writer.Out, "umeng-cli 健康检查")
			fmt.Fprintln(writer.Out)

			// Check credentials
			fmt.Fprintln(writer.Out, "▸ 凭证")
			cfg := config.Load(flagAPIKey, flagAPISecurity)
			checkItem(cfg.APIKey != "", "API Key", "已配置", "未配置 → umeng config set api_key <key>")
			checkItem(cfg.APISecurity != "", "API Security", "已配置", "未配置 → umeng config set api_security <secret>")

			// Check config
			fmt.Fprintln(writer.Out)
			fmt.Fprintln(writer.Out, "▸ 配置")
			configDir := config.GlobalConfigDir()
			checkItem(configDir != "", "配置目录", configDir, "无法确定")

			// Check agents
			fmt.Fprintln(writer.Out)
			fmt.Fprintln(writer.Out, "▸ AI Agent 集成")
			agents := harness.DetectAll()
			if len(agents) == 0 {
				fmt.Fprintln(writer.Out, "  未检测到已安装的 AI Agent")
			}
			for _, agent := range agents {
				checkItem(agent.Installed, agent.Name, "已安装", "未安装")
				if agent.Installed {
					checkItem(agent.SkillLinked, "  Skill", "已安装 ("+agent.SkillPath+")", "未安装 → umeng skill install")
				}
			}

			fmt.Fprintln(writer.Out)
			return nil
		},
	}
}

func checkItem(ok bool, label, good, bad string) {
	if ok {
		fmt.Fprintf(writer.Out, "  ✓ %s: %s\n", label, good)
	} else {
		fmt.Fprintf(writer.Out, "  ✗ %s: %s\n", label, bad)
	}
}
