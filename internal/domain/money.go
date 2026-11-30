package domain

import "fmt"

type Money int64

func (m Money) String() string {

	var negative = false
	var abs = m

	if m < 0 {
		abs = -m
		negative = true
	}

	rubles := abs / 100
	kopecks := abs % 100

	result := fmt.Sprintf("%d.%02d", rubles, kopecks)
	if negative {
		result = "-" + result
	}

	return result

}
