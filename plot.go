// Drawing on a shape's grid with math: equations, parametric curves and
// lines in a -1..1 space that is scaled to the grid's size.

package main

import (
	"math"
)

// this function to find the position on the screen by taking normalized point between -1 to 1 of the x and y axis
func (s *Shape) findPositionInXY(x, y float32) (int, int) {

	stepx := (2.00 / float32(s.Width-1))
	colIndex := int(math.Round(float64((x + 1.00) / stepx)))

	stepy := (2.00 / float32(s.Height-1))
	rowIndex := int(math.Round(float64((1.00 - y) / stepy)))

	return rowIndex, colIndex
}

func (s *Shape) Print(equation Equation) {
	stepx := (2.00 / float32(s.Width)) / 10

	for x := equation.XStart; x <= equation.XEnd; x += float32(stepx) {

		y := equation.Fun(x)
		row, column := s.findPositionInXY(x, y)

		if row >= 0 && row < s.Height && column >= 0 && column < s.Width {
			(s.shape)[row][column] = 1
		}
	}
	s.mapToPixel()

}

type ParametricEquation func(t float32) (x, y float32)

func (s *Shape) DrawParametric(
	f ParametricEquation,
	tMin, tMax, dt float32,
) {
	var (
		prevX, prevY float32
		first        = true
	)

	for t := tMin; t <= tMax; t += dt {
		x, y := f(t)

		if !first {
			r1, c1 := s.findPositionInXY(prevX, prevY)
			r2, c2 := s.findPositionInXY(x, y)

			s.drawLine(r1, c1, r2, c2)
		}

		prevX = x
		prevY = y
		first = false
	}
}

type Equation struct {
	Fun          func(x float32) float32
	XStart, XEnd float32
	Label        string
}

// plotLine converts a line segment into an Equation. It supports vertical lines too.
func (s *Shape) plotLine(x1, y1, x2, y2 float32) {
	if x1 == x2 {
		stepy := float32(2) / float32(s.Height)
		if y1 > y2 {
			y1, y2 = y2, y1
		}
		for y := y1; y <= y2; y += stepy {
			row, column := s.findPositionInXY(x1, y)
			if row >= 0 && row < s.Height && column >= 0 && column < s.Width {
				(s.shape)[row][column] = 1
			}
		}
		return
	}

	if x1 > x2 {
		x1, x2 = x2, x1
		y1, y2 = y2, y1
	}

	slope := (y2 - y1) / (x2 - x1)
	s.Print(Equation{
		Fun: func(x float32) float32 {
			return slope*(x-x1) + y1
		},
		XStart: x1,
		XEnd:   x2,
	})
}

func (s *Shape) drawLine(r1, c1, r2, c2 int) {

	dr := r2 - r1
	dc := c2 - c1

	steps := abs(dr)

	if abs(dc) > steps {
		steps = abs(dc)
	}

	if steps == 0 {
		return
	}

	for i := 0; i <= steps; i++ {

		t := float32(i) / float32(steps)

		row := int(float32(r1) + float32(dr)*t)
		col := int(float32(c1) + float32(dc)*t)

		if row >= 0 && row < s.Height &&
			col >= 0 && col < s.Width {

			(s.shape)[row][col] = 1
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
