package cmd

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/spf13/cobra"
)

var cpuCmd = &cobra.Command{
	Use:   "cpu",
	Short: "Check cpu utilization",
	RunE: func(cmd *cobra.Command, args []string) error {
		info, err := cpu.Info()
		if err != nil {
			return fmt.Errorf("failed to fetch CPU info: %w", err)
		}

		if len(info) == 0 {
			fmt.Println("No CPU info available")
			return nil
		}

		fmt.Println(info[0].ModelName)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(cpuCmd)
}
