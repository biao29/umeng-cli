package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/aspect-build/umeng-cli/internal/dateutil"
	"github.com/aspect-build/umeng-cli/internal/output"
)

func newReportCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "report [appkey]",
		Short: "综合报告 (DAU + 留存 + 时长)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if flagMerge {
				return runMergedReport()
			}

			appkey, err := resolveAppkey(cmd, args)
			if err != nil {
				return err
			}
			return runSingleReport(appkey)
		},
	}
}

func runSingleReport(appkey string) error {
	yesterday := dateutil.Yesterday()
	retentionDate := dateutil.RetentionDate()

	daily, dailyErr := apiClient.GetDailyData(appkey, yesterday)
	retentions, retErr := apiClient.GetRetentions(appkey, retentionDate, retentionDate)
	durations, durErr := apiClient.GetDurations(appkey, yesterday)

	if writer.IsJSON() {
		result := map[string]any{
			"appkey":     appkey,
			"daily":      daily,
			"retention":  retentions,
			"duration":   durations,
			"daily_date": yesterday,
			"ret_date":   retentionDate,
		}
		writer.OK(result, "综合报告", nil)
		return nil
	}

	fmt.Fprintln(writer.Out)
	fmt.Fprintln(writer.Out, "▸ 日统计 ("+yesterday+")")
	if dailyErr != nil {
		fmt.Fprintf(writer.Out, "  获取失败: %s\n", dailyErr)
	} else {
		fmt.Fprintf(writer.Out, "  活跃用户: %-12s 新增用户: %s\n",
			output.FormatNumber(daily.ActivityUsers), output.FormatNumber(daily.NewUsers))
		fmt.Fprintf(writer.Out, "  启动次数: %-12s 付费用户: %s\n",
			output.FormatNumber(daily.Launches), output.FormatNumber(daily.PayUsers))
	}

	fmt.Fprintln(writer.Out)
	fmt.Fprintln(writer.Out, "▸ 留存率 ("+retentionDate+")")
	if retErr != nil {
		fmt.Fprintf(writer.Out, "  获取失败: %s\n", retErr)
	} else if len(retentions) > 0 {
		rates := output.FormatRetentionRates(retentions[0].RetentionRate, 7)
		fmt.Fprintf(writer.Out, "  新增: %s  次日: %s  3日: %s  7日: %s\n",
			output.FormatNumber(retentions[0].TotalInstallUser),
			rates[0], safeIndex(rates, 2), safeIndex(rates, 6))
	} else {
		fmt.Fprintln(writer.Out, "  暂无数据")
	}

	fmt.Fprintln(writer.Out)
	fmt.Fprintln(writer.Out, "▸ 使用时长 ("+yesterday+")")
	if durErr != nil {
		fmt.Fprintf(writer.Out, "  获取失败: %s\n", durErr)
	} else {
		fmt.Fprintf(writer.Out, "  平均: %.1f秒\n", durations.Average)
		for _, d := range durations.DurationInfos {
			fmt.Fprintf(writer.Out, "  %s秒: %s (%s)\n", d.Name, output.FormatNumber(d.Value), d.Percent)
		}
	}
	fmt.Fprintln(writer.Out)
	return nil
}

func runMergedReport() error {
	apps, err := apiClient.GetAllApps()
	if err != nil {
		return err
	}

	yesterday := dateutil.Yesterday()
	retDate := dateutil.RetentionDate()
	groups, order := groupByProduct(apps, yesterday, retDate)

	if writer.IsJSON() {
		type jsonProduct struct {
			Name       string `json:"name"`
			DAU        int    `json:"dau"`
			NewUsers   int    `json:"new_users"`
			Launches   int    `json:"launches"`
			TotalUsers int    `json:"total_users"`
			RetDay1    string `json:"retention_day1"`
			RetDay7    string `json:"retention_day7"`
		}
		var result []jsonProduct
		for _, name := range order {
			g := groups[name]
			dau, newU, launches, total, d1, d7 := aggregateGroup(g)
			result = append(result, jsonProduct{
				Name: name, DAU: dau, NewUsers: newU, Launches: launches,
				TotalUsers: total, RetDay1: d1, RetDay7: d7,
			})
		}
		writer.OK(result, fmt.Sprintf("综合报告 DAU: %s | 留存: %s", yesterday, retDate), nil)
		return nil
	}

	fmt.Fprintf(writer.Out, "\n综合报告  DAU: %s | 留存: %s\n\n", yesterday, retDate)

	for _, name := range order {
		g := groups[name]
		dau, newU, launches, total, d1, d7 := aggregateGroup(g)

		fmt.Fprintf(writer.Out, "▸ %s", name)
		if len(g.platforms) > 1 {
			plats := make([]string, 0, len(g.platforms))
			for _, p := range g.platforms {
				plats = append(plats, output.PlatformLabel(p.platform))
			}
			fmt.Fprintf(writer.Out, " (%s)", joinPlatforms(plats))
		}
		fmt.Fprintln(writer.Out)
		fmt.Fprintf(writer.Out, "  DAU: %-10s  新增: %-10s  启动: %-10s  总用户: %s\n",
			output.FormatNumber(dau), output.FormatNumber(newU),
			output.FormatNumber(launches), output.FormatNumber(total))
		fmt.Fprintf(writer.Out, "  次日留存: %-10s  七日留存: %s\n", d1, d7)

		// Per-platform detail if multiple
		if len(g.platforms) > 1 {
			for _, p := range g.platforms {
				fmt.Fprintf(writer.Out, "    %s: DAU %s  新增 %s  次日 %s  七日 %s\n",
					output.PadRight(output.PlatformLabel(p.platform), 8),
					output.PadRight(output.FormatNumber(p.dau), 8),
					output.PadRight(output.FormatNumber(p.newUsers), 8),
					output.PadRight(fmtRetention(p.retDay1, p.hasRet), 8),
					fmtRetention(p.retDay7, p.hasRet))
			}
		}
		fmt.Fprintln(writer.Out)
	}
	return nil
}

func safeIndex(s []string, i int) string {
	if i < len(s) {
		return s[i]
	}
	return "-"
}
