// Letter glyphs drawn with the plot helpers, used for text like GAME OVER.

package main

import "math"

func (s *Shape) PrintA() {

	leftSide := Equation{
		Fun: func(x float32) float32 {
			return (x*2 + 1)
		},
		XStart: -1,
		XEnd:   0,
	}
	rightSide := Equation{
		Fun: func(x float32) float32 {
			return (-x*2 + 1)
		},
		XStart: 0,
		XEnd:   1,
	}
	crossbar := Equation{
		Fun: func(x float32) float32 {
			return 0
		},
		XStart: -0.5,
		XEnd:   0.5,
	}

	s.Print(leftSide)
	s.Print(rightSide)
	s.Print(crossbar)

}

// letterAspectRatio is how much taller one cell is than it is wide in the
// -1..1 space of a 9x6 letter canvas: row height 2/(6-1) over column width
// 2/(9-1) = 8/5. Dividing x by it keeps curves round in grid cells, so arcs
// don't smear into horizontal runs. Update it if the letter canvas changes.
const letterAspectRatio float32 = 1.60001

func (s *Shape) PrintOWithDerivative() {
	s.DrawParametric(
		func(t float32) (float32, float32) {
			r := float32(1)
			return r * float32(math.Cos(float64(t))) / letterAspectRatio,
				r * float32(math.Sin(float64(t)))
		},
		0,
		2*math.Pi,
		math.Pi/180,
	)
}

func (s *Shape) PrintO() {

	limit := float32(math.Sqrt(0.4))

	upper := Equation{
		Fun: func(x float32) float32 {
			return float32(math.Sqrt(float64(0.4 - x*x)))
		},
		XStart: -limit,
		XEnd:   limit,
	}

	lower := Equation{
		Fun: func(x float32) float32 {
			return -float32(math.Sqrt(float64(0.4 - x*x)))
		},
		XStart: -limit,
		XEnd:   limit,
	}

	s.Print(upper)
	s.Print(lower)
}

func (s *Shape) printG() {

	s.mapToPixel()

}

func (s *Shape) PrintG() {
	// Same shape as your Desmos equations - circle (x-cx)^2+(y-cy)^2=r^2
	// restricted to x <= cx+0.75r, solved for y = cy +- sqrt(r^2-(x-cx)^2) -
	// plus the bar and vertical drop that close the hook - just re-centered
	// at the origin and sized to fit the -1..1 space everything else here
	// uses, instead of the raw Desmos coordinates (center (-2.5,-2), r=1).
	//
	// x is squeezed by letterAspectRatio (same as the O), so the circle
	// becomes an ellipse with horizontal radius rx that looks round on the grid.
	const cx float32 = 0
	const cy float32 = 0
	const r float32 = 1
	const rx = r / letterAspectRatio
	cutoff := cx + 0.75*rx

	// y = cy +- r*sqrt(1 - ((x-cx)/rx)^2); clamp so float error at the
	// edges never asks for the root of a tiny negative number.
	halfHeight := func(x float32) float32 {
		u := (x - cx) / rx
		return r * float32(math.Sqrt(math.Max(0, float64(1-u*u))))
	}

	upper := Equation{
		Fun: func(x float32) float32 {
			return cy + halfHeight(x)
		},
		XStart: cx - rx,
		XEnd:   cutoff,
	}
	// lower := Equation{
	// 	Fun: func(x float32) float32 {
	// 		return cy - halfHeight(x)
	// 	},
	// 	XStart: cx - rx,
	// 	XEnd:   cutoff,
	// }
	// bar := Equation{
	// 	Fun: func(x float32) float32 {
	// 		return cy
	// 	},
	// 	XStart: cx,
	// 	XEnd:   cutoff,
	// }

	s.Print(upper)
	// s.Print(lower)
	// s.Print(bar)
	// s.plotLine(cutoff, cy, cutoff, cy-0.65*r)
}

func (s *Shape) PrintGameOver() {
	const letterWidth float32 = 0.18
	const letterGap float32 = 0.04

	x := float32(-0.95)
	for _, letter := range "G" {
		if letter == ' ' {
			x += letterGap
			continue
		}

		s.PrintLetter(letter, x, letterWidth)
		x += letterWidth + letterGap
	}
}

func (s *Shape) PrintM() {
	s.DrawParametric(
		func(t float32) (float32, float32) {
			x := float32(-1)

			return x, t
		},
		-1,
		1,
		0.001,
	)
	s.DrawParametric(
		func(t float32) (float32, float32) {
			return -t, t
		},
		0,
		1,
		0.001,
	)
	s.DrawParametric(
		func(t float32) (float32, float32) {
			return t, t
		},
		0,
		1,
		0.001,
	)
	s.DrawParametric(
		func(t float32) (float32, float32) {
			x := float32(1)

			return x, t
		},
		-1,
		1,
		0.001,
	)
	s.mapToPixel()
}

// PrintLetter draws a capital letter between left and left+width.
func (s *Shape) PrintLetter(letter rune, left float32, width float32) {
	right := left + width
	middle := left + width/2
	const top float32 = 0.75
	const center float32 = 0
	const bottom float32 = -0.75

	switch letter {
	case 'E':
		s.plotLine(left, top, left, bottom)
		s.plotLine(left, top, right, top)
		s.plotLine(left, center, right, center)
		s.plotLine(left, bottom, right, bottom)
	case 'R':
		s.plotLine(left, top, left, bottom)
		s.plotLine(left, top, right, top)
		s.plotLine(left, center, right, center)
		s.plotLine(right, top, right, center)
		s.plotLine(left, center, right, bottom)
	case 'V':
		s.plotLine(left, top, middle, bottom)
		s.plotLine(middle, bottom, right, top)
	}
	s.mapToPixel()
}

// inkBounds returns the first and last columns of the shape that contain a stroke.
func (s *Shape) inkBounds() (first, last int, ok bool) {
	first, last = len(s.shape[0]), -1
	for _, row := range s.shape {
		for c, v := range row {
			if v == 1 {
				first = Min(first, c)
				last = Max(last, c)
			}
		}
	}
	return first, last, last >= 0
}

// drawLetter draws letter on a blank width×height canvas without touching the board.
// The Print* helpers call mapToPixel as they go, so the canvas is backed by
// a throwaway grid until the caller points it at the real one.
func drawLetter(letter rune, width int, height int) *Shape {
	scratch := make(Pixel, height)
	for i := range scratch {
		scratch[i] = make([]int, width)
	}
	var shape = NewNullShape(0, 0, &scratch, width, height)

	// The letter canvas spans the full -1..1 space, same as PrintA/PrintG/PrintM.
	const left float32 = -1
	const right float32 = 1
	const middle float32 = 0
	const top float32 = 1
	const center float32 = 0
	const bottom float32 = -1

	switch letter {
	case 'A':
		var A = []string{
			"001111100",
			"011000110",
			"110000011",
			"110000011",
			"111111111",
			"110000011",
			"110000011",
			"110000011",
			"110000011",
		}
		var scaled = scaleBitMap(A, 2)
		shape.shape = stringToArrayBitMap(scaled)
		shape.mapToPixel()
		// shape.PrintA()
	case 'E':
		var bitmap = []string{
			"1111111111",
			"1100000000",
			"1100000000",
			"1100000000",
			"1111111110",
			"1100000000",
			"1100000000",
			"1100000000",
			"1111111111",
			"0000000000",
		}
		var scaled = scaleBitMap(bitmap, 2)
		shape.shape = stringToArrayBitMap(scaled)
		shape.mapToPixel()
		// shape.plotLine(left, top, left, bottom)
		// shape.plotLine(left, top, right, top)
		// shape.plotLine(left, center, right, center)
		// shape.plotLine(left, bottom, right, bottom)
	case 'G':
		var G = []string{
			"001111110",
			"011000011",
			"110000000",
			"110000000",
			"110011111",
			"110000011",
			"110000011",
			"011000011",
			"001111110",
		}
		var scaled = scaleBitMap(G, 2)
		shape.shape = stringToArrayBitMap(scaled)
		shape.mapToPixel()
		return shape
	case 'M':
		var M = []string{
			"110000011",
			"111000111",
			"111101111",
			"110111011",
			"110010011",
			"110000011",
			"110000011",
			"110000011",
			"110000011",
		}
		var scaled = scaleBitMap(M, 2)
		shape.shape = stringToArrayBitMap(scaled)
		shape.mapToPixel()
		return shape
		// shape.PrintM()
	case 'O':
		var O = []string{
			"001111100",
			"011000110",
			"110000011",
			"110000011",
			"110000011",
			"110000011",
			"110000011",
			"011000110",
			"001111100",
		}
		var scaled = scaleBitMap(O, 2)
		shape.shape = stringToArrayBitMap(scaled)
		shape.mapToPixel()
		// shape.PrintOWithDerivative()
	case 'R':
		var R = []string{
			"111111110",
			"110000011",
			"110000011",
			"110000011",
			"111111110",
			"110011000",
			"110001100",
			"110000110",
			"110000011",
		}
		var scaled = scaleBitMap(R, 2)
		shape.shape = stringToArrayBitMap(scaled)
		shape.mapToPixel()
		// shape.plotLine(left, top, left, bottom)
		// shape.plotLine(left, top, right, top)
		// shape.plotLine(left, center, right, center)
		// shape.plotLine(right, top, right, center)
		// shape.plotLine(left, center, right, bottom)
	case 'V':
		var V = []string{
			"110000011",
			"110000011",
			"110000011",
			"011000110",
			"011000110",
			"001101100",
			"001101100",
			"000111000",
			"000010000",
		}
		var scaled = scaleBitMap(V, 2)
		shape.shape = stringToArrayBitMap(scaled)
		shape.mapToPixel()
		// shape.plotLine(left, top, middle, bottom)
		// shape.plotLine(middle, bottom, right, top)
	}

	return shape
}
