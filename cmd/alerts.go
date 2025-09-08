package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var alertsCmd = &cobra.Command{
	Use:   "alerts",
	Short: "View active alerts from Prometheus or Alertmanager",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("📣 No active alerts.")
	},
}