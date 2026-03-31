package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/aspect-build/umeng-cli/internal/output"
)

func newChannelsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "channels [appkey]",
		Short: "查看渠道分布",
		RunE: func(cmd *cobra.Command, args []string) error {
			appkey, err := resolveAppkey(cmd, args)
			if err != nil {
				return err
			}
			date, err := getDate(cmd)
			if err != nil {
				return err
			}
			page, _ := cmd.Flags().GetInt("page")
			perPage, _ := cmd.Flags().GetInt("per-page")

			data, err := apiClient.GetChannelData(appkey, date, page, perPage)
			if err != nil {
				return err
			}

			if writer.IsJSON() {
				writer.OK(data, fmt.Sprintf("渠道数据 %s", date), nil)
				return nil
			}

			headers := []string{"渠道", "活跃用户", "新增用户", "总用户", "启动次数"}
			rows := make([][]string, 0, len(data.ChannelInfos))
			for _, ch := range data.ChannelInfos {
				rows = append(rows, []string{
					ch.Channel,
					output.FormatNumber(ch.ActiveUser),
					output.FormatNumber(ch.NewUser),
					output.FormatNumber(ch.TotalUser),
					output.FormatNumber(ch.Launch),
				})
			}

			summary := fmt.Sprintf("渠道数据 %s (第 %d/%d 页)", date, data.Page, data.TotalPage)
			writer.Table(headers, rows, summary, nil)
			return nil
		},
	}
	addDateFlag(cmd)
	cmd.Flags().Int("page", 1, "页码")
	cmd.Flags().Int("per-page", 20, "每页数量")
	return cmd
}
