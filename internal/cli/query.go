package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func newQueryCmd() *cobra.Command {
	var namespace string

	cmd := &cobra.Command{
		Use:   "query <关键词>",
		Short: "搜索 Memory 数据库",
		Long: `通过关键词搜索 Memory 数据库。相当于增强版的 find 命令，
会同时搜索 key 和 value，并按置信度排序。

示例:
  mem query "Go"
  mem query "上线日期" --ns alpha`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			keyword := strings.Join(args, " ")

			s, err := getStore()
			if err != nil {
				return err
			}

			// Search with limit.
			results, err := s.Find(keyword, namespace, 20)
			if err != nil {
				return err
			}

			if len(results) == 0 {
				fmt.Printf("未找到与 '%s' 相关的 Memory。\n", keyword)
				return nil
			}

			fmt.Printf("查询: %s\n\n", keyword)
			printMemories(results)

			return nil
		},
	}

	cmd.Flags().StringVar(&namespace, "ns", "", "限定命名空间")

	return cmd
}
