package cmd

import (
	"fmt"
	"time"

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

		physicalCore, err := cpu.Counts(false)
		if err != nil {
			panic(err)
		}

		logicalCore, err := cpu.Counts(true)
		if err != nil {
			panic(err)
		}

		totalCPUUsage, err := cpu.Percent(time.Second, false)
		if err != nil {
			panic(err)
		}

		fmt.Println(info[0].ModelName)
		fmt.Println("Total cores: ", physicalCore)
		fmt.Println("Total thereds: ", logicalCore)
		fmt.Printf("Total CPU Usage: %.2f%%\n", totalCPUUsage[0])

		return nil
	},
}

func init() {
	rootCmd.AddCommand(cpuCmd)
}
