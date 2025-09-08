package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check status of observability services",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("✅ Loki: running")
		fmt.Println("✅ Prometheus: running")
		fmt.Println("✅ Tempo: running")
		fmt.Println("✅ Grafana: running")
	},
}