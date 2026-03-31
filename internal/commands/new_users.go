package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/aspect-build/umeng-cli/internal/api"
	"github.com/aspect-build/umeng-cli/internal/output"
)

func newNewUsersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "new-users [appkey]",
		Short: "查看新增用户趋势",
		RunE: func(cmd *cobra.Command, args []string) error {
			appkey, err := resolveAppkey(cmd, args)
			if err != nil {
				return err
			}
			start, end, period, err := getDateRange(cmd)
			if err != nil {
				return err
			}

			data, err := apiClient.GetNewUsers(appkey, start, end, api.WithPeriodType(period))
			if err != nil {
				return err
			}

			if writer.IsJSON() {
				writer.OK(data, fmt.Sprintf("新增用户 %s ~ %s", start, end), nil)
				return nil
			}

			headers := []string{"日期", "新增用户"}
			rows := make([][]string, 0, len(data))
			for _, d := range data {
				rows = append(rows, []string{d.Date, output.FormatNumber(d.Value)})
			}
			writer.Table(headers, rows, fmt.Sprintf("新增用户 %s ~ %s", start, end), nil)
			return nil
		},
	}
	addDateRangeFlags(cmd)
	return cmd
}
