package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newSourceCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "source <key>",
		Short: "查看 Memory 的来源和置信度",
		Long: `显示一条 Memory 的完整信息，包括值、来源文件、行号、置信度和修改历史。

示例:
  mem source alpha.project.language`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := args[0]

			s, err := getStore()
			if err != nil {
				return err
			}

			m, err := s.Get(key)
			if err != nil {
				return err
			}
			if m == nil {
				fmt.Printf("未找到 key: %s\n", key)
				return nil
			}

			fmt.Printf("Key:        %s\n", m.Key)
			fmt.Printf("值:         %s\n", m.Value)
			fmt.Printf("类型:       %s\n", m.Type)
			fmt.Printf("置信度:     %.2f\n", m.Confidence)

			if m.Source != "" {
				fmt.Printf("来源:       %s", m.Source)
				if m.SourceLine > 0 {
					fmt.Printf(" (第 %d 行)", m.SourceLine)
				}
				fmt.Println()
			} else {
				fmt.Println("来源:       (手动)")
			}

			fmt.Printf("创建时间:   %s\n", m.CreatedAt.Format("2006-01-02 15:04"))
			fmt.Printf("更新时间:   %s\n", m.UpdatedAt.Format("2006-01-02 15:04"))

			// Show history.
			history, err := s.GetHistory(key)
			if err != nil {
				return err
			}
			if len(history) > 0 {
				fmt.Println()
				fmt.Println("变更历史:")
				for _, h := range history {
					fmt.Printf("  %s\n", h.ChangedAt.Format("2006-01-02 15:04"))
					fmt.Printf("    旧值: %s\n", h.OldValue)
					fmt.Printf("    新值: %s\n", h.NewValue)
				}
			}

			return nil
		},
	}
}
