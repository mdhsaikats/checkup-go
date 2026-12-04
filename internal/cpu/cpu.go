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

}
