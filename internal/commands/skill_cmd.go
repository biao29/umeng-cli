package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/aspect-build/umeng-cli/internal/harness"
)

//go:generate ln -sf ../../skills/umeng/SKILL.md ../skills/SKILL.md

const embeddedSkillContent = `---
name: umeng
description: 友盟移动分析 CLI - 查询 DAU、留存、时长、渠道等统计数据
version: 0.2.0
---

# umeng-cli Skill

友盟 (Umeng) 移动应用统计分析 CLI 工具。

## 命令参考

### 应用管理
- ` + "`umeng apps`" + ` — 列出所有应用
- ` + "`umeng apps --merge`" + ` — 按产品名合并应用列表
- ` + "`umeng overview`" + ` — 所有应用昨日汇总
- ` + "`umeng overview --merge`" + ` — 按产品合并汇总 (DAU + 加权留存)

### 数据查询
- ` + "`umeng daily <appkey> [date]`" + ` — 日统计 (DAU, 新增, 启动, 付费)
- ` + "`umeng active <appkey> --start --end`" + ` — 活跃用户趋势
- ` + "`umeng new-users <appkey> --start --end`" + ` — 新增用户趋势
- ` + "`umeng launches <appkey> --start --end`" + ` — 启动次数趋势
- ` + "`umeng retention <appkey> --start --end`" + ` — 留存率 (次日~7日)
- ` + "`umeng duration <appkey> [date]`" + ` — 使用时长分布
- ` + "`umeng channels <appkey> [date]`" + ` — 渠道分布
- ` + "`umeng versions <appkey> [date]`" + ` — 版本分布

### 综合
- ` + "`umeng report <appkey>`" + ` — 单应用综合报告 (DAU + 留存 + 时长)
- ` + "`umeng report --merge`" + ` — 所有产品综合报告

### 管理
- ` + "`umeng config show`" + ` — 显示配置
- ` + "`umeng config set <key> <value>`" + ` — 设置配置
- ` + "`umeng skill install`" + ` — 安装 Skill 到 AI Agent
- ` + "`umeng doctor`" + ` — 健康检查 (凭证 + Agent 集成)

## 全局选项
- ` + "`-j`" + ` / ` + "`--json`" + ` — JSON envelope 输出
- ` + "`-q`" + ` / ` + "`--quiet`" + ` — 纯数据 JSON
- ` + "`--agent`" + ` — Agent 模式 (等同 --quiet，自动检测 CLAUDE_CODE=1)
- ` + "`-H`" + ` / ` + "`--human`" + ` — 强制彩色表格输出 (即使在管道中)
- ` + "`--md`" + ` — Markdown 表格
- ` + "`--merge`" + ` — 按产品名合并多平台数据
- ` + "`--count`" + ` — 仅输出数量
- ` + "`--app <name>`" + ` — 按名称查找应用 (替代 appkey)
- ` + "`--api-key`" + ` / ` + "`--api-security`" + ` — 凭证覆盖
- ` + "`-V`" + ` / ` + "`--verbose`" + ` — 详细输出

## 日期格式
支持: ` + "`YYYY-MM-DD`" + `, ` + "`today`" + `, ` + "`yesterday`" + `, ` + "`-7d`" + `, ` + "`-30d`" + `

## 配置

首次使用需配置凭证（从友盟开放平台获取 apiKey 和 apiSecurity）:
` + "```bash" + `
umeng config set api_key <your-api-key>
umeng config set api_security <your-api-security>
umeng doctor  # 验证配置
` + "```" + `

环境变量: ` + "`UMENG_API_KEY`" + `, ` + "`UMENG_API_SECURITY`" + `
配置文件: ` + "`~/.config/umeng/config.yaml`" + `

## 常见场景

查看所有产品合并报告:
` + "```bash" + `
umeng report --merge
` + "```" + `

查看某应用留存:
` + "```bash" + `
umeng retention --app "句读_Android"
` + "```" + `

Agent 模式获取 JSON:
` + "```bash" + `
umeng overview --merge --agent
` + "```" + `
`

func newSkillCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skill",
		Short: "查看或安装 Skill",
		RunE: func(cmd *cobra.Command, args []string) error {
			if writer == nil {
				initWriter()
			}
			fmt.Fprint(writer.Out, embeddedSkillContent)
			return nil
		},
	}

	installCmd := &cobra.Command{
		Use:   "install",
		Short: "安装 Skill 到 AI Agent",
		RunE: func(cmd *cobra.Command, args []string) error {
			if writer == nil {
				initWriter()
			}

			locations := harness.AllSkillLocations()

			fmt.Fprintln(writer.Out, "可安装位置:")
			for i, loc := range locations {
				status := "  "
				if _, err := os.Stat(loc.Path); err == nil {
					status = "✓ "
				}
				fmt.Fprintf(writer.Out, "  %s[%d] %s → %s\n", status, i+1, loc.Label, loc.Path)
			}
			fmt.Fprintln(writer.Out)

			// Install to all locations by default
			for _, loc := range locations {
				if err := installSkill(loc.Path); err != nil {
					fmt.Fprintf(writer.ErrOut, "安装到 %s 失败: %v\n", loc.Label, err)
					continue
				}
				writer.Success(fmt.Sprintf("已安装到 %s", loc.Label))
			}
			return nil
		},
	}

	cmd.AddCommand(installCmd)
	return cmd
}

func installSkill(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(embeddedSkillContent), 0o644)
}
