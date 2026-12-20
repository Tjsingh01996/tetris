package main

import (
	"fmt"
	"testing"
)

func TestFindPositionInXY(t *testing.T) {

	scratch := make(Pixel, screenLetterHeight)
	for i := range scratch {
		scratch[i] = make([]int, screenLetterWidth)
	}
	var shape = NewNullShape(0, 0, &scratch, screenLetterWidth, screenLetterHeight)

	fmt.Println(shape.findPositionInXY(-1, 0.17816897))

}

func TestPrintG(t *testing.T) {

	// Narrow the canvas by the letter aspect ratio so the G isn't stretched sideways.
	// width := int(math.Round(float64(screenLetterWidth / letterAspectRatio)))
	scratch := make(Pixel, screenLetterHeight)
	for i := range scratch {
		scratch[i] = make([]int, screenLetterWidth)
	}
	// fmt
	var shape = NewNullShape(0, 0, &scratch, screenLetterWidth, screenLetterHeight)

	shape.PrintG()
}
