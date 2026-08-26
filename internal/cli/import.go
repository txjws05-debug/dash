package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/chun/mem/internal/extractor"
	"github.com/chun/mem/internal/parser"
)

func newImportCmd() *cobra.Command {
	var (
		autoYes   bool
		namespace string
		model     string
	)

	cmd := &cobra.Command{
		Use:   "import <file>",
		Short: "Import a file, extract facts with AI, and save as memories",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			filePath := args[0]

			// Read file.
			data, err := os.ReadFile(filePath)
			if err != nil {
				return fmt.Errorf("read file: %w", err)
			}

			// Parse.
			fileExt := strings.TrimPrefix(filepath.Ext(filePath), ".")
			result, err := parser.ParseFile(data, fileExt)
			if err != nil {
				return fmt.Errorf("parse file: %w", err)
			}

			fmt.Printf("解析: %s (%s, %.1fKB, %d行)\n",
				filePath, result.FileType, float64(len(data))/1024.0, result.Lines)
			fmt.Println("抽取中...")

			if namespace == "" {
				namespace = inferNamespace(filePath)
			}

			// Extract facts via Claude API.
			ext := extractor.NewOpenAIExtractor("", "", model)
			text := result.Text

			// Prepend namespace hint to help Claude pick the right namespace.
			if namespace != "" {
				text = fmt.Sprintf("【文件名: %s，命名空间: %s】\n\n%s", filepath.Base(filePath), namespace, text)
			}

			memories, err := ext.Extract(context.Background(), text, filePath)
			if err != nil {
				return fmt.Errorf("extract facts: %w", err)
			}

			if len(memories) == 0 {
				fmt.Println("未发现可提取的事实。")
				return nil
			}

			// Override source on each memory.
			for i := range memories {
				memories[i].Source = filePath
				if memories[i].Key == "" {
					continue
				}
				// Ensure namespace prefix is present.
				if namespace != "" && !strings.HasPrefix(memories[i].Key, namespace+".") {
					memories[i].Key = namespace + "." + memories[i].Key
				}
			}

			// Display results.
			fmt.Println()
			fmt.Println("识别到的事实:")
			fmt.Println()

			var currentNs string
			for _, m := range memories {
				ns := namespaceOf(m.Key)
				if ns != currentNs {
					if currentNs != "" {
						fmt.Println()
					}
					fmt.Printf("  [%s]\n", ns)
					currentNs = ns
				}
				fmt.Printf("    %-35s = %-20s  [置信度: %.2f]\n",
					keyWithoutNs(m.Key), truncateValue(m.Value, 20), m.Confidence)
			}

			// Confirm save.
			if !autoYes {
				fmt.Println()
				fmt.Print("保存所有事实? [Y/n] ")
				var response string
				fmt.Scanln(&response)
				if response != "" && response != "y" && response != "Y" && response != "yes" {
					fmt.Println("已取消。")
					return nil
				}
			}

			// Save.
			s, err := getStore()
			if err != nil {
				return err
			}

			saved, updated := 0, 0
			for _, m := range memories {
				changed, err := s.Set(m)
				if err != nil {
					fmt.Fprintf(os.Stderr, "保存失败 %s: %v\n", m.Key, err)
					continue
				}
				if changed {
					saved++
				} else {
					updated++
				}
			}

			fmt.Println()
			fmt.Printf("✓ 保存 %d 条, 跳过 %d 条 (未变化)\n", saved, updated)
			return nil
		},
	}

	cmd.Flags().BoolVarP(&autoYes, "yes", "y", false, "跳过确认，自动保存")
	cmd.Flags().StringVar(&namespace, "ns", "", "命名空间 (默认从文件名推断)")
	cmd.Flags().StringVarP(&model, "model", "m", "", "LLM 模型 (默认走 OPENAI_MODEL 环境变量)")

	return cmd
}

func inferNamespace(filePath string) string {
	base := filepath.Base(filePath)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)

	// Clean up: lowercase, replace spaces/hyphens with underscores.
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "_")
	name = strings.ReplaceAll(name, "-", "_")

	return name
}

func truncateValue(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
