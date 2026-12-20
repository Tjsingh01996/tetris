package main

import (
	"fmt"
	"strconv"
)

var bitmap = []string{
	"0111110",
	"1000001",
	"1000000",
	"1001111",
	"1000001",
	"1000001",
	"0111110",
}

func scaleBitMap(bitmap []string, scale int) []string {
	rows := len(bitmap)
	columns := len(bitmap[0])
	scaled := make([]string, 0, rows*scale)

	for i := 0; i < rows; i += 1 {
		row := ""
		for j := 0; j < columns; j += 1 {
			pixel := bitmap[i][j]
			for range scale {
				row += string(pixel)
			}
		}
		for i := 0; i < scale; i++ {
			scaled = append(scaled, row)
		}

	}
	return scaled
}

func printBitmap(bitmap []string) {

	for _, row := range bitmap {

		for _, pixel := range row {

			if pixel == '1' {
				fmt.Print("# ")
			} else {
				fmt.Print("  ")
			}
		}

		fmt.Println()
	}
}

func printBitmapArray(bitmap [][]int) {

	for _, row := range bitmap {

		for _, pixel := range row {

			if pixel == 1 {
				fmt.Print("# ")
			} else {
				fmt.Print("  ")
			}
		}

		fmt.Println()
	}
}

func stringToArrayBitMap(bitMapString []string) Pixel {
	result := make([][]int, len(bitMapString))
	for i := 0; i < len(result); i++ {
		result[i] = make([]int, len(bitMapString[i]))
		for j := range bitMapString[i] {
			n, _ := strconv.Atoi(string(bitMapString[i][j]))
			result[i][j] = n
		}
	}
	return result
}
