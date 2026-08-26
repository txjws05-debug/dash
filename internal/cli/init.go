package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/chun/mem/internal/memory"
)

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Initialize ~/.mem with database and default config",
		RunE: func(cmd *cobra.Command, args []string) error {
			home, err := getHomeDir()
			if err != nil {
				return err
			}

			memDir := filepath.Join(home, ".mem")
			dbFile := filepath.Join(memDir, "memory.db")
			cfgFile := filepath.Join(memDir, "config.yaml")

			// Create directory.
			if err := os.MkdirAll(memDir, 0755); err != nil {
				return fmt.Errorf("create %s: %w", memDir, err)
			}

			// Create database.
			s, err := memory.Open(dbFile)
			if err != nil {
				return fmt.Errorf("init database: %w", err)
			}
			s.Close()

			fmt.Printf("✓ Initialized %s\n", memDir)
			fmt.Printf("  database: %s\n", dbFile)

			// Write default config if it doesn't exist.
			if _, err := os.Stat(cfgFile); os.IsNotExist(err) {
				defaultCfg := `# mem configuration
llm:
  provider: openai
  base_url: ${OPENAI_BASE_URL}   # 留空走默认 https://api.deepseek.com/v1
  model: ${OPENAI_MODEL}          # 留空走默认 deepseek-chat
  api_key: ${OPENAI_API_KEY}

import:
  default_confidence: 0.80
  auto_save: false

mcp:
  transport: stdio
`
				if err := os.WriteFile(cfgFile, []byte(defaultCfg), 0644); err != nil {
					return fmt.Errorf("write config: %w", err)
				}
				fmt.Printf("  config:   %s\n", cfgFile)
			} else {
				fmt.Printf("  config:   %s (already exists)\n", cfgFile)
			}

			return nil
		},
	}
}

func init() {
	// Ensure viper picks up HOME.
	viper.SetDefault("HOME", os.Getenv("HOME"))
}
