package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/aspect-build/umeng-cli/internal/cache"
	"github.com/aspect-build/umeng-cli/internal/output"
)

func newAppsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "apps",
		Short: "列出所有应用",
		RunE: func(cmd *cobra.Command, args []string) error {
			refresh, _ := cmd.Flags().GetBool("refresh")
			if refresh {
				cache.Invalidate()
			}

			apps, err := apiClient.GetAllApps()
			if err != nil {
				return err
			}
			cache.Save(apps)

			if flagMerge {
				// Group by product name
				grouped := make(map[string][]string)
				var order []string
				for _, app := range apps {
					product := normalizeProductName(app.Name)
					if _, ok := grouped[product]; !ok {
						order = append(order, product)
					}
					grouped[product] = append(grouped[product], output.PlatformLabel(app.Platform))
				}

				if writer.IsJSON() {
					type mergedApp struct {
						Name      string   `json:"name"`
						Platforms []string `json:"platforms"`
					}
					var result []mergedApp
					for _, name := range order {
						result = append(result, mergedApp{Name: name, Platforms: grouped[name]})
					}
					writer.OK(result, fmt.Sprintf("共 %d 个产品", len(order)), nil)
					return nil
				}

				headers := []string{"产品", "平台"}
				rows := make([][]string, 0, len(order))
				for _, name := range order {
					rows = append(rows, []string{name, joinPlatforms(grouped[name])})
				}
				writer.Table(headers, rows, fmt.Sprintf("共 %d 个产品 (%d 个应用)", len(order), len(apps)), []output.Breadcrumb{
					bc("overview", "umeng overview --merge", "合并汇总"),
				})
				return nil
			}

			if writer.IsJSON() {
				writer.OK(apps, fmt.Sprintf("共 %d 个应用", len(apps)), nil)
				return nil
			}

			headers := []string{"Appkey", "名称", "平台", "创建时间"}
			rows := make([][]string, 0, len(apps))
			for _, app := range apps {
				rows = append(rows, []string{
					app.Appkey,
					app.Name,
					output.PlatformLabel(app.Platform),
					app.CreatedAt,
				})
			}
			writer.Table(headers, rows, fmt.Sprintf("共 %d 个应用", len(apps)), []output.Breadcrumb{
				bc("daily", "umeng daily <appkey>", "查看日统计"),
				bc("report", "umeng report <appkey>", "综合报告"),
			})
			return nil
		},
	}
	cmd.Flags().Bool("refresh", false, "刷新缓存")
	return cmd
}

func joinPlatforms(platforms []string) string {
	result := ""
	for i, p := range platforms {
		if i > 0 {
			result += ", "
		}
		result += p
	}
	return result
}
