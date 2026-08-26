package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list [namespace]",
		Short: "List all namespaces or all keys in a namespace",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := getStore()
			if err != nil {
				return err
			}

			if len(args) == 0 {
				// List all namespaces.
				namespaces, err := s.ListNamespaces()
				if err != nil {
					return err
				}
				if len(namespaces) == 0 {
					fmt.Println("No memories yet. Use 'mem import <file>' to add some.")
					return nil
				}
				fmt.Println("Namespaces:")
				for _, ns := range namespaces {
					fmt.Printf("  %s\n", ns)
				}
				return nil
			}

			// List keys in a namespace.
			ns := args[0]
			memories, err := s.List(ns)
			if err != nil {
				return err
			}

			if len(memories) == 0 {
				fmt.Printf("No memories in namespace '%s'\n", ns)
				return nil
			}

			fmt.Printf("%s:\n", ns)
			for _, m := range memories {
				rest := keyWithoutNs(m.Key)
				fmt.Printf("  %-30s = %s\n", rest, m.Value)
			}
			return nil
		},
	}
}
