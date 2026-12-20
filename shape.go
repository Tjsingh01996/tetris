// Shape: a grid of cells placed on the board, with movement,
// collision checks and rotation.

package main

type Shape struct {
	RowOffset    int
	ColumnOffset int
	pixel        *Pixel
	Placed       bool
	shape        [][]int
	Width        int
	Height       int
}

func NewShape(h int, w int, pixel *Pixel) *Shape {
	s := &Shape{ColumnOffset: h, RowOffset: w, pixel: pixel}
	s.shape = s.Shape()
	return s
}

// NewNullShape returns an empty width×height canvas
func NewNullShape(h int, w int, pixel *Pixel, width int, height int) *Shape {
	s := &Shape{ColumnOffset: h, RowOffset: w, pixel: pixel, Width: width, Height: height}
	s.shape = make([][]int, height)
	for i := range s.shape {
		s.shape[i] = make([]int, width)
	}
	return s
}

func (s *Shape) mapToPixel() {
	var startX = s.RowOffset
	var endX = s.RowOffset + len(s.shape)
	var startY = s.ColumnOffset
	var endY = s.ColumnOffset + len(s.shape[0])
	var gameLenOfRows = len((*s.pixel))
	var gameLenOfColumn = len((*s.pixel)[0])
	for i := startX; i < endX; i++ {
		for j := startY; j < endY; j++ {
			if s.shape[i-startX][j-startY] == 1 {
				if (i < gameLenOfRows && -1 < i) && (j < gameLenOfColumn && -1 < j) {
					(*s.pixel)[i][j] = 1
				}
			}
		}
	}
}

func (s *Shape) Hit(x int, y int) bool {
	// check x first

	var startX = s.RowOffset
	var endX = s.RowOffset + len(s.shape)
	var startY = s.ColumnOffset
	var endY = s.ColumnOffset + len(s.shape[0])

	if (x >= startX && x < endX) && (y >= startY && y < endY) && s.shape[x-startX][y-startY] == 1 {

		return true
	}
	return false
}

func (s *Shape) lastRow() int {
	return s.RowOffset + len(s.shape) - 1
}

func (s *Shape) lastColumn() int {
	return s.ColumnOffset + len(s.shape[0]) - 1
}

func (s *Shape) checkRowValidV1(rowIndx int, colIndex int, shape [][]int) bool {
	nextRowOffest := s.RowOffset + rowIndx
	nextColmnOffset := s.ColumnOffset + colIndex

	lenOfRows := len(shape)
	lenOfColumn := len(shape)
	var gameLenOfRows = len((*s.pixel))
	var gameLenOfColumn = len((*s.pixel)[0])
	var checkPlaceAvailable func(i, j int) bool
	checkPlaceAvailable = func(i, j int) bool {
		if j > gameLenOfColumn-1 || j < 0 {
			return false
		}
		if i < 0 {
			return true // above the board: free space for a piece sliding in
		}
		if i > gameLenOfRows-1 {
			return false
		}
		return (*s.pixel)[i][j] == 0
	}

	for i := nextRowOffest; i < nextRowOffest+lenOfRows; i++ {
		for j := nextColmnOffset; j < nextColmnOffset+lenOfColumn; j++ {
			if shape[i-nextRowOffest][j-nextColmnOffset] == 1 && !checkPlaceAvailable(i, j) {
				return false
			}
		}
	}
	return true
}

func (s *Shape) checkRowValid(rowIndx int, colIndex int) bool {
	return s.checkRowValidV1(rowIndx, colIndex, s.shape)

}

func (s *Shape) MoveableRow(rowMoving int) int {

	for i := rowMoving; i > 0; i-- {
		if valid := s.checkRowValid(i, 0); valid == true {
			return i
		}
	}

	return 0

}

func (s *Shape) MovableColumn(colMoving int) int {

	if colMoving > 0 {
		for i := colMoving; i > 0; i-- {
			if valid := s.checkRowValid(0, i); valid == true {
				return i
			}
		}
	} else {
		// negative speed
		for i := colMoving; i < 0; i++ {
			if valid := s.checkRowValid(0, i); valid == true {
				return i
			}
		}
	}

	return 0

}

func (s *Shape) ReachBottom() bool {
	return len(*s.pixel) == s.lastRow()
}

func (s *Shape) MoveHorizontal(steps int) {
	numberOfColToMove := s.MovableColumn(steps)
	if numberOfColToMove != 0 {
		if steps > 0 {
			s.ColumnOffset += Min(numberOfColToMove, steps)
		} else {
			s.ColumnOffset += Max(numberOfColToMove, steps)
		}
	}

}

func (s *Shape) MoveDown(speed int) bool {
	numberOfRowsToMove := s.MoveableRow(speed)

	if numberOfRowsToMove > 0 {
		s.RowOffset += Min(numberOfRowsToMove, speed)
		return true
	} else {
		s.Placed = true
		s.mapToPixel()
		return false
	}
}

func (s *Shape) RotateRight() {
	afterR := Copy2DSlice(s.shape)
	afterR = rotateRight(afterR)

	if s.checkRowValidV1(0, 0, afterR) {

		s.shape = afterR
	}

}

func Min[T int | float32](a T, b T) T {
	if a > b {
		return b
	}
	return a
}

func Max[T int | float32](a T, b T) T {
	if a < b {
		return b
	}
	return a
}

func rotateRight(matrix [][]int) [][]int {
	demention := len(matrix)

	var startDaiglon = 0
	for (demention) > 0 {
		firstRow := startDaiglon
		firstColumn := startDaiglon
		lastRow := (startDaiglon + demention) - 1
		lastColumn := (startDaiglon + demention) - 1

		for i := 0; i < demention-1; i++ {

			matrix[firstRow][firstColumn+i], matrix[lastRow-i][firstColumn] = matrix[lastRow-i][firstColumn], matrix[firstRow][firstColumn+i]
			matrix[lastRow-i][firstColumn], matrix[lastRow][lastColumn-i] = matrix[lastRow][lastColumn-i], matrix[lastRow-i][firstColumn]
			matrix[lastRow][lastColumn-i], matrix[firstRow+i][lastColumn] = matrix[firstRow+i][lastColumn], matrix[lastRow][lastColumn-i]
		}
		demention -= 2
		startDaiglon++
	}
	return matrix

}

func Copy2DSlice(src [][]int) [][]int {
	if src == nil {
		return nil
	}

	// Allocate memory for the outer slice
	dst := make([][]int, len(src))

	for i := range src {
		if src[i] != nil {
			// Allocate memory for the inner slice
			dst[i] = make([]int, len(src[i]))
			// Copy the actual values into the new memory block
			copy(dst[i], src[i])
		}
	}

	return dst
}
