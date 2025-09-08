package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var logsCmd = &cobra.Command{
	Use:   "logs",
	Short: "Query recent logs from Loki",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("🔍 Fetching logs from Loki...")
		// placeholder: add real query later
	},
}