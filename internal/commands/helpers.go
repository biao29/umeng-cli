package commands

import (
	"github.com/spf13/cobra"

	"github.com/aspect-build/umeng-cli/internal/cache"
	"github.com/aspect-build/umeng-cli/internal/dateutil"
	clierr "github.com/aspect-build/umeng-cli/internal/errors"
	"github.com/aspect-build/umeng-cli/internal/output"
)

// resolveAppkey resolves an appkey from args, --app flag, or default_app config.
func resolveAppkey(cmd *cobra.Command, args []string) (string, error) {
	// Positional arg first
	if len(args) > 0 {
		return resolveNameOrKey(args[0])
	}

	// --app flag
	if flagApp != "" {
		return resolveNameOrKey(flagApp)
	}

	return "", clierr.NewUsageError("请提供 appkey 或使用 --app <名称>")
}

func resolveNameOrKey(nameOrKey string) (string, error) {
	// Try cache first
	apps := cache.Load()
	if apps != nil {
		if key, ok := cache.ResolveAppKey(apps, nameOrKey); ok {
			return key, nil
		}
	}

	// If it looks like an appkey, use as-is
	if len(nameOrKey) >= 20 {
		return nameOrKey, nil
	}

	// Try fetching fresh app list
	if apiClient != nil {
		freshApps, err := apiClient.GetAllApps()
		if err == nil {
			cache.Save(freshApps)
			if key, ok := cache.ResolveAppKey(freshApps, nameOrKey); ok {
				return key, nil
			}
		}
	}

	return "", clierr.NewNotFoundError("应用", nameOrKey)
}

// addDateFlag adds a --date flag with smart default.
func addDateFlag(cmd *cobra.Command) {
	cmd.Flags().String("date", "", "查询日期 (默认昨天, 支持: YYYY-MM-DD, today, yesterday, -Nd)")
}

// getDate resolves the --date flag value.
func getDate(cmd *cobra.Command) (string, error) {
	date, _ := cmd.Flags().GetString("date")
	return dateutil.Parse(date)
}

// addDateRangeFlags adds --start and --end flags.
func addDateRangeFlags(cmd *cobra.Command) {
	cmd.Flags().String("start", "", "起始日期 (默认7天前)")
	cmd.Flags().String("end", "", "截止日期 (默认昨天)")
	cmd.Flags().String("period", "daily", "查询类型 (daily, weekly, monthly)")
}

// getDateRange resolves --start, --end, --period flags.
func getDateRange(cmd *cobra.Command) (start, end, period string, err error) {
	startStr, _ := cmd.Flags().GetString("start")
	endStr, _ := cmd.Flags().GetString("end")
	period, _ = cmd.Flags().GetString("period")

	if startStr == "" && endStr == "" {
		start, end = dateutil.DefaultRange(7)
		return
	}

	start, err = dateutil.Parse(startStr)
	if err != nil {
		return
	}
	end, err = dateutil.Parse(endStr)
	return
}

// bc is a breadcrumb shorthand.
func bc(action, cmd, desc string) output.Breadcrumb {
	return output.Breadcrumb{Action: action, Cmd: cmd, Desc: desc}
}
