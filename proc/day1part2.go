package proc

import (
	"strconv"
)

func Day1Part2() string {
	keys, _ := ParseAndSort()
	sum := keys[len(keys)-1] * keys[len(keys)-2] * keys[len(keys)-3]

	return strconv.Itoa(sum)
}
