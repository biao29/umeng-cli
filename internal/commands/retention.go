package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/aspect-build/umeng-cli/internal/api"
	"github.com/aspect-build/umeng-cli/internal/output"
)

func newRetentionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "retention [appkey]",
		Short: "查看留存率",
		RunE: func(cmd *cobra.Command, args []string) error {
			appkey, err := resolveAppkey(cmd, args)
			if err != nil {
				return err
			}
			start, end, period, err := getDateRange(cmd)
			if err != nil {
				return err
			}
			retType, _ := cmd.Flags().GetString("type")

			var opts []api.Option
			opts = append(opts, api.WithPeriodType(period))
			if retType != "" {
				opts = append(opts, api.WithRetentionType(retType))
			}

			data, err := apiClient.GetRetentions(appkey, start, end, opts...)
			if err != nil {
				return err
			}

			if writer.IsJSON() {
				writer.OK(data, fmt.Sprintf("留存率 %s ~ %s", start, end), nil)
				return nil
			}

			headers := []string{"日期", "新增用户", "次日", "2日", "3日", "4日", "5日", "6日", "7日"}
			rows := make([][]string, 0, len(data))
			for _, d := range data {
				rates := output.FormatRetentionRates(d.RetentionRate, 7)
				row := []string{
					d.Date,
					output.FormatNumber(d.TotalInstallUser),
				}
				row = append(row, rates...)
				rows = append(rows, row)
			}
			writer.Table(headers, rows, fmt.Sprintf("留存率 %s ~ %s", start, end), []output.Breadcrumb{
				bc("duration", "umeng duration "+appkey, "使用时长"),
				bc("report", "umeng report "+appkey, "综合报告"),
			})
			return nil
		},
	}
	addDateRangeFlags(cmd)
	cmd.Flags().String("type", "", "留存类型 (newUser=新增用户, activeUser=活跃用户)")
	return cmd
}
