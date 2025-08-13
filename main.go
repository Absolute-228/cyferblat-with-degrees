package main

import "fmt"

const (
	DegInHour = 30
	MinInDeg  = 2
	TimeFormat = "It is %d hours %d minutes."
)

func main() {
	var input int32
	fmt.Scan(&input)

	hours := input / DegInHour
	minutes := (input % DegInHour) * MinInDeg

	fmt.Printf(TimeFormat, hours, minutes)
}
