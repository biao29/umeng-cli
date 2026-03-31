package commands

import (
	"fmt"
	"os"
	"strings"

	"github.com/aspect-build/umeng-cli/internal/models"
	"github.com/aspect-build/umeng-cli/internal/output"
)

// platformStats holds per-platform data for merge aggregation.
type platformStats struct {
	platform   string
	appkey     string
	dau        int
	newUsers   int
	launches   int
	totalUsers int
	retDay1    float64
	retDay7    float64
	retNewUser int
	hasRet     bool
}

// productGroup holds aggregated data for a product across platforms.
type productGroup struct {
	name      string
	platforms []platformStats
}

// normalizeProductName strips _iPhone/_Android suffixes.
func normalizeProductName(name string) string {
	for _, s := range []string{"_iPhone", "_Android", "_iphone", "_android"} {
		if strings.HasSuffix(name, s) {
			return name[:len(name)-len(s)]
		}
	}
	return name
}

// groupByProduct groups apps by normalized product name and fetches daily + retention data.
func groupByProduct(apps []models.AppInfo, yesterday, retDate string) (map[string]*productGroup, []string) {
	groups := make(map[string]*productGroup)
	var order []string

	for _, app := range apps {
		product := normalizeProductName(app.Name)
		if _, ok := groups[product]; !ok {
			groups[product] = &productGroup{name: product}
			order = append(order, product)
		}

		ps := platformStats{platform: app.Platform, appkey: app.Appkey}

		if app.Platform != "mini_wechat" {
			if daily, err := apiClient.GetDailyData(app.Appkey, yesterday); err == nil {
				ps.dau = daily.ActivityUsers
				ps.newUsers = daily.NewUsers
				ps.launches = daily.Launches
				ps.totalUsers = daily.TotalUsers
			} else {
				fmt.Fprintf(os.Stderr, "警告: 获取 %s 每日数据失败: %v\n", app.Name, err)
			}
			if retDate != "" {
				if rets, err := apiClient.GetRetentions(app.Appkey, retDate, retDate); err == nil && len(rets) > 0 {
					ps.retNewUser = rets[0].TotalInstallUser
					ps.hasRet = true
					if len(rets[0].RetentionRate) > 0 {
						ps.retDay1 = rets[0].RetentionRate[0]
					}
					if len(rets[0].RetentionRate) > 6 {
						ps.retDay7 = rets[0].RetentionRate[6]
					}
				} else if err != nil {
					fmt.Fprintf(os.Stderr, "警告: 获取 %s 留存数据失败: %v\n", app.Name, err)
				}
			}
		}

		groups[product].platforms = append(groups[product].platforms, ps)
	}

	return groups, order
}

// aggregateGroup computes totals and weighted-average retention for a product.
func aggregateGroup(g *productGroup) (dau, newUsers, launches, totalUsers int, day1, day7 string) {
	var d1Sum, d7Sum float64
	var d1W, d7W int

	for _, p := range g.platforms {
		dau += p.dau
		newUsers += p.newUsers
		launches += p.launches
		totalUsers += p.totalUsers
		if p.hasRet && p.retNewUser > 0 {
			d1Sum += p.retDay1 * float64(p.retNewUser)
			d1W += p.retNewUser
			d7Sum += p.retDay7 * float64(p.retNewUser)
			d7W += p.retNewUser
		}
	}

	day1 = "-"
	day7 = "-"
	if d1W > 0 {
		day1 = output.FormatPercent(d1Sum / float64(d1W))
	}
	if d7W > 0 {
		day7 = output.FormatPercent(d7Sum / float64(d7W))
	}
	return
}

// fmtRetention formats a retention rate or returns "-" if no data.
func fmtRetention(rate float64, hasData bool) string {
	if !hasData {
		return "-"
	}
	return output.FormatPercent(rate)
}

// renderMergedTable renders the standard merged table with detail + aggregate rows.
func renderMergedTable(groups map[string]*productGroup, order []string, headers []string, rowBuilder func(p platformStats, isAggregate bool, g *productGroup) []string) {
	var rows [][]string
	for _, name := range order {
		g := groups[name]
		if len(g.platforms) == 1 {
			row := rowBuilder(g.platforms[0], false, g)
			row[0] = name
			rows = append(rows, row)
		} else {
			for _, p := range g.platforms {
				row := rowBuilder(p, false, g)
				row[0] = ""
				rows = append(rows, row)
			}
			row := rowBuilder(platformStats{}, true, g)
			row[0] = name
			row[1] = "合计"
			rows = append(rows, row)
		}
	}
	writer.Table(headers, rows, "", nil)
}
