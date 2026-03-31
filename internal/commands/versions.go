package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/aspect-build/umeng-cli/internal/output"
)

func newVersionsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "versions [appkey]",
		Short: "查看版本分布",
		RunE: func(cmd *cobra.Command, args []string) error {
			appkey, err := resolveAppkey(cmd, args)
			if err != nil {
				return err
			}
			date, err := getDate(cmd)
			if err != nil {
				return err
			}

			data, err := apiClient.GetVersionData(appkey, date)
			if err != nil {
				return err
			}

			if writer.IsJSON() {
				writer.OK(data, fmt.Sprintf("版本数据 %s", date), nil)
				return nil
			}

			headers := []string{"版本", "活跃用户", "新增用户", "总用户", "占比"}
			rows := make([][]string, 0, len(data.VersionInfos))
			for _, v := range data.VersionInfos {
				rows = append(rows, []string{
					v.Version,
					output.FormatNumber(v.ActiveUser),
					output.FormatNumber(v.NewUser),
					output.FormatNumber(v.TotalUser),
					v.TotalUserRate.String(),
				})
			}
			writer.Table(headers, rows, fmt.Sprintf("版本数据 %s", date), nil)
			return nil
		},
	}
	addDateFlag(cmd)
	return cmd
}
