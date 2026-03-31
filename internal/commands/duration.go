package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/aspect-build/umeng-cli/internal/output"
)

func newDurationCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "duration [appkey]",
		Short: "查看使用时长分布",
		RunE: func(cmd *cobra.Command, args []string) error {
			appkey, err := resolveAppkey(cmd, args)
			if err != nil {
				return err
			}
			date, err := getDate(cmd)
			if err != nil {
				return err
			}

			data, err := apiClient.GetDurations(appkey, date)
			if err != nil {
				return err
			}

			if writer.IsJSON() {
				writer.OK(data, date+" 使用时长", nil)
				return nil
			}

			headers := []string{"时长区间", "用户数", "占比"}
			rows := make([][]string, 0, len(data.DurationInfos))
			for _, d := range data.DurationInfos {
				rows = append(rows, []string{
					d.Name + "秒",
					output.FormatNumber(d.Value),
					d.Percent.String(),
				})
			}

			summary := fmt.Sprintf("平均使用时长: %.1f秒 (%s)", data.Average, date)
			writer.Table(headers, rows, summary, nil)
			return nil
		},
	}
	addDateFlag(cmd)
	return cmd
}
