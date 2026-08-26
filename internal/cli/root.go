package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/chun/mem/internal/memory"
)

var (
	cfgFile string
	dbPath  string
	store   *memory.Store
)

// NewRootCmd creates the root cobra command.
func NewRootCmd(s *memory.Store) *cobra.Command {
	store = s

	root := &cobra.Command{
		Use:   "mem",
		Short: "mem - Local AI Memory Engine",
		Long: `mem is a local AI memory engine that converts user files into
structured facts and serves them to AI agents via CLI and MCP.`,
		SilenceUsage: true,
	}

	root.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default ~/.mem/config.yaml)")
	root.PersistentFlags().StringVar(&dbPath, "db", "", "database path (default ~/.mem/memory.db)")

	root.AddCommand(newInitCmd())
	root.AddCommand(newImportCmd())
	root.AddCommand(newShowCmd())
	root.AddCommand(newFindCmd())
	root.AddCommand(newQueryCmd())
	root.AddCommand(newSourceCmd())
	root.AddCommand(newListCmd())
	root.AddCommand(newServeCmd())

	return root
}

// getStore returns the shared store or opens one from the default path.
func getStore() (*memory.Store, error) {
	if store != nil {
		return store, nil
	}
	return openDefaultStore()
}

func openDefaultStore() (*memory.Store, error) {
	home, err := getHomeDir()
	if err != nil {
		return nil, err
	}
	path := dbPath
	if path == "" {
		path = fmt.Sprintf("%s/.mem/memory.db", home)
	}
	return memory.Open(path)
}

func getHomeDir() (string, error) {
	if h := viper.GetString("home"); h != "" {
		return h, nil
	}
	// Use viper or fallback
	home := viper.GetString("HOME")
	if home == "" {
		return "", fmt.Errorf("cannot determine home directory")
	}
	return home, nil
}
