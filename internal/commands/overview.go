package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/aspect-build/umeng-cli/internal/dateutil"
	"github.com/aspect-build/umeng-cli/internal/output"
)

func newOverviewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "overview",
		Short: "所有应用昨日/今日汇总",
		RunE: func(cmd *cobra.Command, args []string) error {
			if flagMerge {
				return runMergedOverview()
			}
			return runFlatOverview()
		},
	}
}

func runFlatOverview() error {
	apps, err := apiClient.GetAllApps()
	if err != nil {
		return err
	}

	yesterday := dateutil.Yesterday()

	type appRow struct {
		Name     string `json:"name"`
		Platform string `json:"platform"`
		DAU      int    `json:"dau"`
		NewUsers int    `json:"new_users"`
		Launches int    `json:"launches"`
		Total    int    `json:"total_users"`
	}

	var result []appRow
	for _, app := range apps {
		row := appRow{Name: app.Name, Platform: app.Platform}
		if app.Platform != "mini_wechat" {
			if daily, err := apiClient.GetDailyData(app.Appkey, yesterday); err == nil {
				row.DAU = daily.ActivityUsers
				row.NewUsers = daily.NewUsers
				row.Launches = daily.Launches
				row.Total = daily.TotalUsers
			}
		}
		result = append(result, row)
	}

	if writer.IsJSON() {
		writer.OK(result, fmt.Sprintf("共 %d 个应用 (%s)", len(apps), yesterday), nil)
		return nil
	}

	headers := []string{"应用", "平台", "昨日DAU", "新增用户", "启动次数", "总用户"}
	rows := make([][]string, 0, len(result))
	for _, r := range result {
		rows = append(rows, []string{
			r.Name,
			output.PlatformLabel(r.Platform),
			output.FormatNumber(r.DAU),
			output.FormatNumber(r.NewUsers),
			output.FormatNumber(r.Launches),
			output.FormatNumber(r.Total),
		})
	}
	writer.Table(headers, rows, fmt.Sprintf("共 %d 个应用 (%s)", len(apps), yesterday), nil)
	return nil
}

func runMergedOverview() error {
	apps, err := apiClient.GetAllApps()
	if err != nil {
		return err
	}

	yesterday := dateutil.Yesterday()
	retDate := dateutil.RetentionDate()

	groups, order := groupByProduct(apps, yesterday, retDate)

	if writer.IsJSON() {
		type jsonProduct struct {
			Name     string `json:"name"`
			DAU      int    `json:"dau"`
			NewUsers int    `json:"new_users"`
			Launches int    `json:"launches"`
			RetDay1  string `json:"retention_day1"`
			RetDay7  string `json:"retention_day7"`
		}
		var result []jsonProduct
		for _, name := range order {
			g := groups[name]
			dau, newU, launches, _, d1, d7 := aggregateGroup(g)
			result = append(result, jsonProduct{
				Name: name, DAU: dau, NewUsers: newU, Launches: launches,
				RetDay1: d1, RetDay7: d7,
			})
		}
		writer.OK(result, fmt.Sprintf("DAU: %s | 留存: %s", yesterday, retDate), nil)
		return nil
	}

	fmt.Fprintf(writer.Out, "DAU 日期: %s | 留存日期: %s\n\n", yesterday, retDate)

	headers := []string{"产品", "平台", "昨日DAU", "新增用户", "启动次数", "次日留存", "七日留存"}
	renderMergedTable(groups, order, headers, func(p platformStats, isAgg bool, g *productGroup) []string {
		if isAgg {
			dau, newU, launches, _, d1, d7 := aggregateGroup(g)
			return []string{"", "", output.FormatNumber(dau), output.FormatNumber(newU), output.FormatNumber(launches), d1, d7}
		}
		return []string{"", output.PlatformLabel(p.platform),
			output.FormatNumber(p.dau), output.FormatNumber(p.newUsers),
			output.FormatNumber(p.launches), fmtRetention(p.retDay1, p.hasRet), fmtRetention(p.retDay7, p.hasRet)}
	})
	return nil
}
