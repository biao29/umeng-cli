package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/aspect-build/umeng-cli/internal/api"
	"github.com/aspect-build/umeng-cli/internal/auth"
	clierr "github.com/aspect-build/umeng-cli/internal/errors"
	"github.com/aspect-build/umeng-cli/internal/output"
	"github.com/aspect-build/umeng-cli/internal/version"
)

var (
	flagAPIKey      string
	flagAPISecurity string
	flagApp         string
	flagJSON        bool
	flagQuiet       bool
	flagAgent       bool
	flagMarkdown    bool
	flagCount       bool
	flagHuman       bool
	flagMerge       bool
	flagVerbose     bool

	apiClient *api.Client
	writer    *output.Writer
)

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "umeng",
		Short:   "友盟移动分析 CLI",
		Long:    "查询友盟 (Umeng) 移动应用统计数据：DAU、留存、时长、渠道等。",
		Version: version.Version,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			initWriter()

			// Skip auth for non-API commands
			switch cmd.Name() {
			case "version", "config", "show", "set", "edit", "skill", "install", "doctor", "help":
				return nil
			}
			// Also skip for parent-only commands (no RunE)
			if cmd.RunE == nil && cmd.Run == nil {
				return nil
			}

			return initClient()
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	// Global flags
	pf := cmd.PersistentFlags()
	pf.StringVar(&flagAPIKey, "api-key", "", "API Key (或设置 UMENG_API_KEY)")
	pf.StringVar(&flagAPISecurity, "api-security", "", "API Security (或设置 UMENG_API_SECURITY)")
	pf.StringVar(&flagApp, "app", "", "按名称查找应用 (替代 appkey)")
	pf.BoolVarP(&flagJSON, "json", "j", false, "JSON 格式输出")
	pf.BoolVarP(&flagQuiet, "quiet", "q", false, "仅输出数据 (无 envelope)")
	pf.BoolVar(&flagAgent, "agent", false, "Agent 模式 (等同 --quiet)")
	pf.BoolVar(&flagMarkdown, "md", false, "Markdown 表格输出")
	pf.BoolVar(&flagCount, "count", false, "仅输出数量")
	pf.BoolVarP(&flagHuman, "human", "H", false, "人类友好输出 (强制彩色表格，类似 df -h)")
	pf.BoolVar(&flagMerge, "merge", false, "按产品名合并多平台数据")
	pf.BoolVarP(&flagVerbose, "verbose", "V", false, "详细输出")

	// Register commands
	cmd.AddCommand(
		newAppsCmd(),
		newOverviewCmd(),
		newDailyCmd(),
		newActiveCmd(),
		newNewUsersCmd(),
		newLaunchesCmd(),
		newRetentionCmd(),
		newDurationCmd(),
		newChannelsCmd(),
		newVersionsCmd(),
		newReportCmd(),
		newConfigCmd(),
		newSkillCmd(),
		newDoctorCmd(),
	)

	return cmd
}

func initWriter() {
	format := output.FormatAuto

	// Explicit format flags (highest priority first)
	if flagHuman {
		format = output.FormatStyled
	} else if flagAgent || os.Getenv("CLAUDE_CODE") == "1" || os.Getenv("AGENT_MODE") == "1" {
		format = output.FormatQuiet
	} else if flagJSON {
		format = output.FormatJSON
	} else if flagQuiet {
		format = output.FormatQuiet
	} else if flagMarkdown {
		format = output.FormatMarkdown
	} else if flagCount {
		format = output.FormatCount
	}

	writer = output.NewWriter(format)
}

func initClient() error {
	creds, err := auth.Resolve(flagAPIKey, flagAPISecurity)
	if err != nil {
		return err
	}
	apiClient = api.NewClient(creds.APIKey, creds.APISecurity)
	apiClient.Verbose = flagVerbose
	return nil
}

// Execute is the CLI entry point.
func Execute() {
	cmd := newRootCmd()
	if err := cmd.Execute(); err != nil {
		exitCode := 1
		if cliErr, ok := err.(*clierr.CLIError); ok {
			exitCode = cliErr.Code
			if writer != nil {
				writer.Error(cliErr.CodeName, cliErr.Message, cliErr.Hint)
			} else {
				fmt.Fprintf(os.Stderr, "错误: %s\n", cliErr.Message)
			}
		} else {
			if writer != nil {
				writer.Error("unknown", err.Error(), "")
			} else {
				fmt.Fprintf(os.Stderr, "错误: %s\n", err.Error())
			}
		}
		os.Exit(exitCode)
	}
}
