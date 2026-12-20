// Printing words: on the board (PrintWord) or anywhere on the terminal
// (PrintOnFullScreen, PrintCentered).

package main

import (
	"fmt"
	"strings"
)

// PrintOnFullScreen draws shape on the terminal, one character per cell.
// The shape's RowOffset/ColumnOffset are added to (x, y), so pass 0, 0
// to place it by its offsets alone.
func (g *Game) PrintOnFullScreen(shape *Shape, x int, y int) {
	for row := range shape.shape {
		for col, v := range shape.shape[row] {
			if v == 1 {
				g.screen.SetContent(x+shape.ColumnOffset+col, y+shape.RowOffset+row, '*')
			}
		}
	}
}

// Size of the letters PrintCentered draws, in terminal characters.
const (
	screenLetterWidth  = 20
	screenLetterHeight = 20
	screenLetterGap    = 2
)

// screenLetter is one drawn letter plus where its strokes start and how
// wide they are, so letters are packed by their ink, not their canvas.
type screenLetter struct {
	shape *Shape
	first int // column of the first stroke inside the canvas
	width int // width of the strokes
}

// newScreenLetter draws letter and measures its strokes.
func newScreenLetter(letter rune) screenLetter {
	shape := drawLetter(letter, screenLetterWidth, screenLetterHeight)
	first, last, ok := shape.inkBounds()
	if !ok {
		first, last = 0, screenLetterWidth-1 // can't draw it: keep a blank slot
	}
	return screenLetter{shape: shape, first: first, width: last - first + 1}
}

// lineWidth is how many columns the letters take side by side.
func lineWidth(letters []screenLetter) int {
	width := -screenLetterGap // no gap after the last letter
	for _, l := range letters {
		width += l.width + screenLetterGap
	}
	return width
}

// PrintCentered draws text in the middle of the terminal (without clearing
// it), one word per line, each line centered on its own.
func (g *Game) PrintCentered(text string) {
	words := strings.Fields(text)
	termWidth, termHeight := g.screen.Size()

	lineHeight := screenLetterHeight + screenLetterGap
	blockHeight := len(words)*lineHeight - screenLetterGap
	top := (termHeight - blockHeight) / 2

	for i, word := range words {
		var letters []screenLetter
		for _, r := range word {
			letters = append(letters, newScreenLetter(r))
		}

		row := top + i*lineHeight
		column := (termWidth - lineWidth(letters)) / 2
		for _, l := range letters {
			l.shape.RowOffset = row
			l.shape.ColumnOffset = column - l.first // first stroke lands on column
			g.PrintOnFullScreen(l.shape, 0, 0)
			column += l.width + screenLetterGap
		}
	}
	g.screen.Show()
}

// PrintWord draws s left to right starting at (RowOffset, ColumnOffset).
// Letters are spaced by the width of their strokes, so narrow ones like G
// and O get the same 1-column gap as the rest. When the next word does not
// fit in the remaining width it moves down to a new line; a word longer
// than a whole line is broken across lines letter by letter.
// The letter size is picked by letterSize so the text fits on the board.
func (g *Game) PrintWord(s string, RowOffset int, ColumnOffset int) {
	const letterGap = 1
	const wordGap = 3
	letterWidth, letterHeight := g.letterSize(strings.Fields(s), g.Width-ColumnOffset, g.Height-RowOffset, letterGap)

	// the column a letter's first stroke is in, and how wide its strokes are
	measure := func(letter rune) (first, width int) {
		first, last, ok := drawLetter(letter, letterWidth, letterHeight).inkBounds()
		if !ok {
			return 0, letterWidth // can't draw it: keep a blank slot
		}
		return first, last - first + 1
	}
	wordWidth := func(word string) int {
		width := -letterGap
		for _, letter := range word {
			_, w := measure(letter)
			width += w + letterGap
		}
		return width
	}

	row, column := RowOffset, ColumnOffset
	newLine := func() {
		row += letterHeight + letterGap
		column = ColumnOffset
	}

	for i, word := range strings.Fields(s) {
		if i > 0 {
			column += wordGap - letterGap // letterGap is already after the last letter
			if column+wordWidth(word) > g.Width {
				newLine()
			}
		}
		for _, letter := range word {
			first, width := measure(letter)
			if column+width > g.Width && column != ColumnOffset {
				newLine()
			}
			g.PrintLetter(letter, row, column-first, letterWidth, letterHeight) // shift so the first stroke lands on column
			column += width + letterGap
		}
	}
}

// letterSize picks the biggest letters that fit in an areaWidth×areaHeight
// space, with each word on its own line (the worst case for wrapping).
// Letters keep the 3:2 width:height look of the original 9x6 ones.
func (g *Game) letterSize(words []string, areaWidth int, areaHeight int, letterGap int) (width, height int) {
	const minWidth, minHeight = 3, 3
	if len(words) == 0 {
		return minWidth, minHeight
	}
	fmt.Println(words)
	longest := 0
	for _, word := range words {
		longest = Max(longest, len([]rune(word)))
	}

	// widest letters that keep the longest word on one line
	width = (areaWidth - (longest-1)*letterGap) / longest
	// tallest letters that keep every line in the area
	lines := len(words)
	height = (areaHeight - (lines-1)*letterGap) / lines

	// shrink whichever side is too big for the 3:2 ratio
	width = Min(width, height*3/2)
	height = Min(height, width*2/3)
	return Max(width, minWidth), Max(height, minHeight)
}

// PrintLetter draws a capital letter on its own width×height canvas placed
// at (RowOffset, ColumnOffset) on the game's pixel grid.
func (g *Game) PrintLetter(letter rune, RowOffset int, ColumnOffset int, width int, height int) {
	shape := drawLetter(letter, width, height)
	shape.pixel = g.pixel
	shape.RowOffset = RowOffset
	shape.ColumnOffset = ColumnOffset
	shape.mapToPixel()
}
