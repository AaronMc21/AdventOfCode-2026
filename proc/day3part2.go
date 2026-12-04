package proc

import (
	"aoc26/utility"
	"strconv"
)

func Day3Part2() string {
	file := utility.NewInputFile("day3.input.txt")
	lines := file.Lines()

	points := make(map[point]struct{})
	for y, line := range lines {
		for x, r := range line {
			if r == '#' {
				points[point{x: x, y: y}] = struct{}{}
			}
		}
	}

	var total int
	pointList := make([]point, 0, len(points))
	for p := range points {
		pointList = append(pointList, p)
	}

	for _, a := range pointList {
		for _, b := range pointList {
			if a == b {
				continue
			}

			dx := b.x - a.x
			dy := b.y - a.y

			c := point{x: a.x - dy, y: a.y + dx}
			d := point{x: b.x - dy, y: b.y + dx}

			if _, ok := points[c]; !ok {
				continue
			}

			if _, ok := points[d]; !ok {
				continue
			}

			total++
		}
	}

	return strconv.Itoa(total / 4)
}

type point struct {
	x int
	y int
}
