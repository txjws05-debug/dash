package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newFindCmd() *cobra.Command {
	var namespace string
	var limit int

	cmd := &cobra.Command{
		Use:   "find <keyword>",
		Short: "Search memories by keyword in key or value",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := getStore()
			if err != nil {
				return err
			}

			keyword := args[0]
			memories, err := s.Find(keyword, namespace, limit)
			if err != nil {
				return err
			}

			if len(memories) == 0 {
				fmt.Printf("No memories found for '%s'\n", keyword)
				return nil
			}

			for _, m := range memories {
				fmt.Printf("%-40s = %s\n", m.Key, m.Value)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&namespace, "ns", "", "limit search to namespace")
	cmd.Flags().IntVarP(&limit, "limit", "n", 20, "max results")

	return cmd
}
