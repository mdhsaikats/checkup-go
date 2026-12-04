package cpu

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
)

func CPUUsage() {
	percents, err := cpu.Percent(time.Second, false)
	if err != nil {
		panic(err)
	}

	model, err := cpu.Info()
	if err != nil {
		panic(err)
	}

	fmt.Printf("Total CPU Usage: %.2f%%\n", percents[0])
	fmt.Print("------------------------------------")
	fmt.Print(model)
}
