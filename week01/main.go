package main

import (
	"ap1-catalog/week01/loan"
	"fmt"
)

func main() {
	defer fmt.Println("done (deffered 1)")
	defer fmt.Println("closing report (deffered 2)")

	var count int
	fmt.Println("How many periods to check: ")
	fmt.Scan(&count)

	for i := 1; i <= count; i++ {
		var days int
		fmt.Println("How many days to check: ")
		fmt.Scan(&days)

		ok, msg := loan.ValidatePeriod(days)
		fmt.Printf("%d) %3d days value=%t (%s)\n", i, days, ok, msg)
	}
}
