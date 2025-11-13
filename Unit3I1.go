// Author: William Provost
// Version: 1.0.0
// Date: 2025-11-13
// Fileoverview: This program tells you if you should get gas or continue driving.

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	var tankStr, gaugeStr, kmStr string
	var tankCap, gaugePercent, kmPerLitre float64

	reader := bufio.NewReader(os.Stdin)

	// Tank capacity
	fmt.Print("Tank capacity: ")
	tankStr, _ = reader.ReadString('\n')
	tankStr = strings.TrimSpace(tankStr)
	tankCap, _ = strconv.ParseFloat(tankStr, 64)

	// Gauge percent
	fmt.Print("Gauge reading: ")
	gaugeStr, _ = reader.ReadString('\n')
	gaugeStr = strings.TrimSpace(gaugeStr)
	gaugePercent, _ = strconv.ParseFloat(gaugeStr, 64)

	// Km per litre
	fmt.Print("Km per litre: ")
	kmStr, _ = reader.ReadString('\n')
	kmStr = strings.TrimSpace(kmStr)
	kmPerLitre, _ = strconv.ParseFloat(kmStr, 64)

	// Calculations
	litresRemaining := tankCap * (gaugePercent / 100)
	maxDistance := litresRemaining * kmPerLitre

	// Output
	if maxDistance < 200 {
		fmt.Println("Get Gas")
	} else {
		fmt.Println("Safe to Proceed")
	}

	fmt.Println("\nDone.")
}

