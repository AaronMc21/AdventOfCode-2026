package proc

import (
	"regexp"
	"strings"
)

func CountEach(barcode string) (int, int, int, int, int, int, int) {
	rCount := strings.Count(barcode, "r")
	oCount := strings.Count(barcode, "o")
	yCount := strings.Count(barcode, "y")
	gCount := strings.Count(barcode, "g")
	bCount := strings.Count(barcode, "b")
	vCount := strings.Count(barcode, "v")
	ilCount := strings.Count(barcode, "?")

	return rCount, oCount, yCount, gCount, bCount, vCount, ilCount
}

func MakeOptimalPattern(barcode string) int {
	// find the shortest pattern which can cover the barcode optimally, the pattern will repeat to cover the entire barcode
	// if ? then any character can be placed there, valid colours are roygbv
	// if a char exists in the barcode it must be part of the repeating pattern
	// start with the smallest possible pattern length and increase until a valid pattern is found
	n := len(barcode)
	colours := []byte("roygbv")

	// Build a regex that represents the barcode requirements.
	var barcodeRegex strings.Builder
	barcodeRegex.WriteString("^")
	for i := 0; i < n; i++ {
		if barcode[i] == '?' {
			barcodeRegex.WriteString("[roygbv]")
		} else {
			barcodeRegex.WriteString(regexp.QuoteMeta(string(barcode[i])))
		}
	}
	barcodeRegex.WriteString("$")
	re := regexp.MustCompile(barcodeRegex.String())

	for length := 1; length <= n; length++ {
		required := make([]byte, length)
		validLength := true

		// Map fixed barcode chars to pattern positions via modulo.
		for i := 0; i < n; i++ {
			c := barcode[i]
			if c == '?' {
				continue
			}

			index := i % length
			if required[index] == 0 {
				required[index] = c
				continue
			}

			if required[index] != c {
				validLength = false
				break
			}
		}

		if !validLength {
			continue
		}

		pattern := make([]byte, length)
		copy(pattern, required)

		var try func(pos int) bool
		try = func(pos int) bool {
			if pos == length {
				repeated := strings.Repeat(string(pattern), n/length+1)
				candidate := repeated[:n]
				return re.MatchString(candidate)
			}

			if pattern[pos] != 0 {
				return try(pos + 1)
			}

			for _, colour := range colours {
				pattern[pos] = colour
				if try(pos + 1) {
					return true
				}
			}

			pattern[pos] = 0
			return false
		}

		if try(0) {
			return length
		}
	}

	return n
}
