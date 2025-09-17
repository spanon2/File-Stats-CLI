package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/yourusername/file-stats-cli/internal/scanner"
	"github.com/yourusername/file-stats-cli/pkg/printer"
)

var (
	dir        string
	ext        string
	workers    int
	parallel   bool
	outputJSON bool
)

var rootCmd = &cobra.Command{
	Use:   "file-stats",
	Short: "Analyze file statistics in a directory",
	Long: `A CLI tool that scans directories and provides detailed statistics 
about files including count, sizes, and extensions.`,
	Run: func(cmd *cobra.Command, args []string) {
		if dir == "" {
			fmt.Println("Error: directory path is required")
			os.Exit(1)
		}

		// Проверяем существование директории
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			fmt.Printf("Error: directory '%s' does not exist\n", dir)
			os.Exit(1)
		}

		// Парсим расширения
		var extensions []string
		if ext != "" {
			extensions = strings.Split(ext, ",")
			for i, e := range extensions {
				extensions[i] = strings.TrimSpace(e)
				if !strings.HasPrefix(extensions[i], ".") {
					extensions[i] = "." + extensions[i]
				}
			}
		}

		config := scanner.ScanConfig{
			Dir:        dir,
			Extensions: extensions,
			MaxWorkers: workers,
		}

		var result *scanner.ScanResult
		var err error

		if parallel {
			fmt.Printf("Scanning directory '%s' in parallel with %d workers...\n", dir, workers)
			result, err = scanner.ScanDirectoryParallel(config)
		} else {
			fmt.Printf("Scanning directory '%s' linearly...\n", dir)
			result, err = scanner.ScanDirectoryLinear(config)
		}

		if err != nil {
			fmt.Printf("Error scanning directory: %v\n", err)
			os.Exit(1)
		}

		printer.PrintResults(result)
	},
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&dir, "dir", "d", ".", "Directory to scan")
	rootCmd.PersistentFlags().StringVarP(&ext, "ext", "e", "", "Comma-separated file extensions to include (e.g., .go,.txt)")
	rootCmd.PersistentFlags().IntVarP(&workers, "workers", "w", 4, "Number of worker goroutines for parallel scanning")
	rootCmd.PersistentFlags().BoolVarP(&parallel, "parallel", "p", true, "Use parallel scanning")
	rootCmd.PersistentFlags().BoolVarP(&outputJSON, "json", "j", false, "Output results in JSON format")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
