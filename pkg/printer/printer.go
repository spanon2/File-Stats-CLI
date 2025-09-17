package printer

import (
	"fmt"
	"os"

	"github.com/olekukonko/tablewriter"
	"github.com/yourusername/file-stats-cli/internal/scanner"
)

func PrintResults(result *scanner.ScanResult) {
	if len(result.StatsByExt) == 0 {
		fmt.Println("No files found matching the criteria")
		return
	}

	fmt.Printf("\n📊 File Statistics for directory\n")
	fmt.Printf("📁 Total files: %d\n", result.TotalFiles)
	fmt.Printf("💾 Total size: %s\n", formatBytes(result.TotalSize))
	fmt.Printf("❌ Errors: %d\n\n", len(result.Errors))

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Extension", "Count", "Total Size", "Average Size"})
	table.SetBorder(false)
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)

	for _, stats := range result.StatsByExt {
		table.Append([]string{
			stats.Extension,
			fmt.Sprintf("%d", stats.Count),
			formatBytes(stats.TotalSize),
			formatBytes(int64(stats.AverageSize)),
		})
	}

	table.Render()

	if len(result.Errors) > 0 {
		fmt.Printf("\n⚠️  Errors encountered:\n")
		for _, err := range result.Errors {
			fmt.Printf("   • %v\n", err)
		}
	}
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
