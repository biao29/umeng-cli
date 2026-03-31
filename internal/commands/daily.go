package commands

import (
	"github.com/spf13/cobra"

	"github.com/aspect-build/umeng-cli/internal/output"
)

func newDailyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "daily [appkey]",
		Short: "查看应用日统计数据",
		RunE: func(cmd *cobra.Command, args []string) error {
			appkey, err := resolveAppkey(cmd, args)
			if err != nil {
				return err
			}
			date, err := getDate(cmd)
			if err != nil {
				return err
			}

			data, err := apiClient.GetDailyData(appkey, date)
			if err != nil {
				return err
			}

			if writer.IsJSON() {
				writer.OK(data, date+" 日统计", nil)
				return nil
			}

			writer.Detail([][2]string{
				{"日期", data.Date},
				{"活跃用户", output.FormatNumber(data.ActivityUsers)},
				{"新增用户", output.FormatNumber(data.NewUsers)},
				{"启动次数", output.FormatNumber(data.Launches)},
				{"总用户", output.FormatNumber(data.TotalUsers)},
				{"付费用户", output.FormatNumber(data.PayUsers)},
			}, []output.Breadcrumb{
				bc("active", "umeng active "+appkey, "活跃趋势"),
				bc("retention", "umeng retention "+appkey, "留存率"),
				bc("report", "umeng report "+appkey, "综合报告"),
			})
			return nil
		},
	}
	addDateFlag(cmd)
	return cmd
}
