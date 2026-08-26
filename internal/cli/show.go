package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/chun/mem/internal/memory"
)

func newShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <pattern>",
		Short: "Show memories matching a key pattern (supports * wildcard)",
		Long: `Show memories matching a key pattern. Examples:

  mem show alpha.project.language  # exact key
  mem show alpha.*                  # all keys in namespace alpha
`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := getStore()
			if err != nil {
				return err
			}

			pattern := args[0]

			// If it's an exact key (no wildcards), do a direct lookup.
			if !strings.Contains(pattern, "*") {
				m, err := s.Get(pattern)
				if err != nil {
					return err
				}
				if m == nil {
					fmt.Printf("No memory found for '%s'\n", pattern)
					return nil
				}
				printMemories([]memory.Memory{*m})
				return nil
			}

			// Convert * wildcard to SQL LIKE: replace * with %, strip trailing .*
			likePattern := strings.ReplaceAll(pattern, "*", "%")
			likePattern = strings.TrimSuffix(likePattern, ".%")

			memories, err := s.List(likePattern)
			if err != nil {
				return err
			}

			if len(memories) == 0 {
				fmt.Printf("No memories found for '%s'\n", pattern)
				return nil
			}

			printMemories(memories)
			return nil
		},
	}
}

func printMemories(memories []memory.Memory) {
	var currentNs string
	for _, m := range memories {
		ns := namespaceOf(m.Key)
		if ns != currentNs {
			if currentNs != "" {
				fmt.Println()
			}
			fmt.Printf("%s:\n", ns)
			currentNs = ns
		}
		rest := keyWithoutNs(m.Key)
		fmt.Printf("  %-30s = %s\n", rest, m.Value)
	}
}

func namespaceOf(key string) string {
	parts := strings.SplitN(key, ".", 2)
	return parts[0]
}

func keyWithoutNs(key string) string {
	parts := strings.SplitN(key, ".", 2)
	if len(parts) > 1 {
		return parts[1]
	}
	return key
}
