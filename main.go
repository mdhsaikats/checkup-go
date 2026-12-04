package main

import (
	"checkup/internal/cpu"
	"checkup/internal/gpu"
	"fmt"
)

func main() {
	cpu.CPUUsage()
	fmt.Print("------------------------------------")
	gpu.VRAMStatus()
}
