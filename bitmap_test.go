package main

import (
	"testing"
)

func TestBitMapPrinting(t *testing.T) {
	var bitmap = []string{
		"0111110",
		"1000001",
		"1000000",
		"1001111",
		"1000001",
		"1000001",
		"0111110",
	}

	var scaled = scaleBitMap(bitmap, 2)

	printBitmapArray(stringToArrayBitMap(scaled))

}
