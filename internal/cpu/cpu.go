package cpu

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/cpu"
)

func CPUUsage() {

	info, err := cpu.Info()
	if err != nil {
		panic(err)
	}
	modelName := info[0].ModelName
	physicalCoreCount, err := cpu.Counts(false)
	if err != nil {
		panic(err)
	}
	logicalCoreCount, err := cpu.Counts(true)
	if err != nil {
		panic(err)
	}
	baseClockSpeed := info[0].Mhz
	cacheSizes := info[0].CacheSize
	flags := info[0].Flags

	//Static Data
	fmt.Println("\nProcessor:")
	fmt.Println("--------------------------------------------------------------------")
	fmt.Println("CPU Model Name:", modelName)
	fmt.Println("Physical Core Count:", physicalCoreCount)
	fmt.Println("Logical Core Count:", logicalCoreCount)
	fmt.Println("Base Clock Speed:", baseClockSpeed)
	fmt.Println("Cache Sizes:", cacheSizes)
	fmt.Println("Virtualization & Flags:", flags)

	//Continuous data
	totalCPUUsage, err := cpu.Percent(0, false)
	if err != nil {
		panic(err)
	}

	perCoreUsage, err := cpu.Percent(0, true)
	if err != nil {
		panic(err)
	}

	timeBreakdown, err := cpu.Times(false)
	if err != nil {
		panic(err)
	}

	timeBreakdownForEachCore, err := cpu.Times(true)
	if err != nil {
		panic(err)
	}

	fmt.Println("Total CPU Usage: ", totalCPUUsage)
	fmt.Println("CPU Usage Per Core: ", perCoreUsage)

	fmt.Println("CPU Time Breakdown For The Entire System:")
	fmt.Println("User:", timeBreakdown[0].User)
	fmt.Println("System:", timeBreakdown[0].System)
	fmt.Println("Idle:", timeBreakdown[0].Idle)

	fmt.Println("CPU Time Breakdown For Each CPU Core In The System:")
	fmt.Println("User:", timeBreakdownForEachCore[0].User)
	fmt.Println("System:", timeBreakdownForEachCore[0].System)
	fmt.Println("Idle:", timeBreakdownForEachCore[0].Idle)

}
