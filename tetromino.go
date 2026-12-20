// The 7 Tetris pieces new shapes are picked from.

package main

import "math/rand/v2"

// shapes are the 7 tetrominoes, each 4×4 so rotateRight and spawnShape work on every piece;
// each one touches the bottom row so it shows up as soon as it spawns
var shapes = [][][]int{
	{ // I
		{0, 0, 1, 0},
		{0, 0, 1, 0},
		{0, 0, 1, 0},
		{0, 0, 1, 0},
	},
	{ // O
		{0, 0, 0, 0},
		{0, 1, 1, 0},
		{0, 1, 1, 0},
		{0, 0, 0, 0},
	},
	{ // T
		{0, 0, 0, 0},
		{0, 0, 0, 0},
		{1, 1, 1, 0},
		{0, 1, 0, 0},
	},
	{ // S
		{0, 0, 0, 0},
		{0, 0, 0, 0},
		{0, 1, 1, 0},
		{1, 1, 0, 0},
	},
	{ // Z
		{0, 0, 0, 0},
		{0, 0, 0, 0},
		{1, 1, 0, 0},
		{0, 1, 1, 0},
	},
	{ // J
		{0, 0, 0, 0},
		{0, 1, 0, 0},
		{0, 1, 0, 0},
		{1, 1, 0, 0},
	},
	{ // L
		{0, 0, 0, 0},
		{0, 1, 0, 0},
		{0, 1, 0, 0},
		{0, 1, 1, 0},
	},
}

// Shape picks a random piece; it returns a copy because rotateRight
// changes the grid in place and must not touch the shared template
func (s *Shape) Shape() [][]int {
	return Copy2DSlice(shapes[rand.IntN(len(shapes))])
}
