// The game: setup, the main loop, scoring and drawing the board.

package main

import (
	"strconv"
	"strings"
	"time"
)

type Pixel [][]int

type GameStatus uint8

const (
	gameOver GameStatus = 1 << iota
)

type Game struct {
	Width      int
	Height     int
	S          []*Shape
	pixel      *Pixel
	screen     Screen
	score      int
	pixelSize  int
	gameEvents chan GameStatus
	over       bool
}

// endGame signals game over once; later calls do nothing so the
// buffered gameEvents channel never blocks the game loop.
func (g *Game) endGame() {
	if g.over {
		return
	}
	g.over = true
	g.gameEvents <- gameOver
}

// listenEvents forwards screen events until the screen is closed, then
// closes events.
func (g *Game) listenEvents(events chan<- Event) {
	defer close(events)
	for {
		ev := g.screen.PollEvent()
		if ev.Kind == EventClosed {
			return
		}
		events <- ev
	}
}

func (g *Game) updateScore() {

	var rowComplete int
	var columnLen = len((*g.pixel)[0])
	for y := 0; y < len(*g.pixel); y++ {
		rowComplete = 1
		for x := 0; x < columnLen; x++ {
			if (*g.pixel)[y][x] == 0 {
				rowComplete = 0
			}
		}
		if rowComplete == 1 {
			(*g.pixel) = append((*g.pixel)[:y], (*g.pixel)[y+1:]...)
			(*g.pixel) = append([][]int{make([]int, g.Width)}, (*g.pixel)...)
			g.score++
		}

	}
	// game over when anything is left in the top row
	for col := 0; col < columnLen; col++ {
		if (*g.pixel)[0][col] == 1 {
			g.endGame()
			return
		}
	}

}

// scoreCardHeight is how many rows the score card above the board takes.
const scoreCardHeight = 3

func (g *Game) createContainer(startFrom int) {
	// vertical lines, below the score card
	for j := scoreCardHeight; j < scoreCardHeight+g.Height*2; j++ {
		g.setContent(startFrom-1, j, "|")
		g.setContent(startFrom+(g.Width*2), j, "|")
	}
	g.drawScore(startFrom)
}

// drawScore draws the score card on top of the board, as wide as the board
// and its walls:
//
//	+--------------+
//	|   SCORE: 3   |
//	+--------------+
func (g *Game) drawScore(startFrom int) {
	inner := g.Width * 2 // columns between the walls
	border := "+" + strings.Repeat("-", inner) + "+"

	text := "🦊 SCORE: " + strconv.Itoa(g.score)
	if len(text) > inner {
		text = strconv.Itoa(g.score) // board too narrow for the label
	}
	pad := Max(inner-len(text), 0)
	line := "|" + strings.Repeat(" ", pad/2) + text + strings.Repeat(" ", (pad-pad/2)+3) + "|"

	g.setContent(startFrom-1, 0, border)
	g.setContent(startFrom-1, 1, line)
	g.setContent(startFrom-1, 2, border)

	g.screen.Show()
}

// func (g *Game) reachOnTop() {

// }
// Run plays one game on screen until the player quits or presses a key on
// the game-over screen.
func (g *Game) Run(screen Screen) error {
	g.screen = screen
	g.gameEvents = make(chan GameStatus, 1)

	if err := g.screen.Init(); err != nil {
		return err
	}
	width, Height := g.screen.Size()
	g.Height = (Height - scoreCardHeight) / 2
	g.Width = int(float64(width) * 0.20)
	startFrom := int((width - g.Width*2) / 2)
	g.createContainer(startFrom)
	defer g.screen.Fini()

	data := make(Pixel, g.Height)
	event := make(chan Event)

	for i := 0; i < len(data); i++ {
		data[i] = make([]int, g.Width)
	}
	for i := 0; i < len(data); i++ {
		for j := 0; j < len(data[0]); j++ {
			data[i][j] = 0
		}
	}
	g.pixel = &data
	g.S = []*Shape{g.spawnShape()}
	// g.PrintWord("GAME OVER", (g.Height-6)/2, 0)

	// ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	timer := time.NewTicker(time.Second)
	levelUp := time.NewTicker(time.Minute / 3)

	go g.listenEvents(event)
	var speed = 1

gameLoop:
	for {
		select {
		case ev, ok := <-event:
			if !ok {
				return nil // screen closed
			}
			switch ev.Kind {
			case EventKey:
				switch ev.Action {
				case ActionQuit:
					return nil
				case ActionDown:
					g.Cycle(2)
				case ActionRight:
					g.S[0].MoveHorizontal(1)
					g.Cycle(0)
				case ActionLeft:
					g.S[0].MoveHorizontal(-1)
					g.Cycle(0)
				case ActionRotate:
					g.S[0].RotateRight()
					g.Cycle(0)
				case ActionEndGame:
					g.endGame()
				}

			case EventResize:
				g.screen.Sync()
			}

		case <-timer.C:
			g.Cycle(speed)
		case <-levelUp.C:
			timer.Reset(time.Second / 2)
		case event := <-g.gameEvents:
			switch event {
			case gameOver:
				g.clearScreen()
				g.Cycle(0)
				break gameLoop
			}
		}
		// if (g.S[0]).MoveAble() {

	}
	g.screen.Clear()
	g.PrintCentered("GAME OVER")
	for ev := range event {
		switch ev.Kind {
		case EventKey: // any key leaves
			return nil
		case EventResize:
			// re-center for the new size
			g.screen.Clear()
			g.PrintCentered("GAME OVER")
			g.screen.Sync()
		}
	}
	return nil
}

func (g *Game) clearScreen() {
	data := (*g.pixel)
	g.S = []*Shape{}
	for i := 0; i < len(data); i++ {
		for j := 0; j < len(data[0]); j++ {
			data[i][j] = 0
		}
	}

}

// setContent writes text on one row starting at (x, y).
func (g *Game) setContent(x, y int, text string) {
	for i, r := range []rune(text) {
		g.screen.SetContent(x+i, y, r)
	}
}

// spawnShape starts a new piece centered, with only its bottom row on the board
func (g *Game) spawnShape() *Shape {
	s := NewShape((g.Width-4)/2, 0, g.pixel)
	s.RowOffset = 1 - len(s.shape)
	return s
}

func (g *Game) Cycle(speed int, param ...any) {
	var singlePixel bool
	if len(param) > 0 {
		singlePixel = param[0].(bool)
	}

	// pixelSize :=
	width, _ := g.screen.Size()
	startFrom := int((width - g.Width*2) / 2)
	// once the game is over only redraw, don't move or spawn pieces
	if speed > 0 && !g.over {
		moved := g.S[0].MoveDown(speed)
		if !moved {
			g.updateScore()
			g.drawScore(startFrom)
			if !g.over {
				g.S = []*Shape{g.spawnShape()}
			}
		}
	}

	for y := 0; y < len(*g.pixel); y++ {
		for x := 0; x < len((*g.pixel)[0]); x++ {
			var hit = false
			for _, s := range g.S {
				if s.Hit(y, x) {
					hit = true
					break
				}
			}
			var multiplier = 2
			if singlePixel {
				multiplier = 1
			}
			var pixelx = (multiplier * x)
			var pixely = (multiplier * y) + scoreCardHeight

			if hit || (*g.pixel)[y][x] == 1 {

				// for scaling
				for i := 0; i < multiplier; i++ {
					for j := 0; j < multiplier; j++ {
						g.setContent(pixelx+startFrom+i, pixely+j, "*")
					}
				}

			} else {
				// for scaling
				for i := 0; i < multiplier; i++ {
					for j := 0; j < multiplier; j++ {
						g.setContent(pixelx+startFrom+i, pixely+j, " ")
					}
				}

			}

		}
		g.screen.Show()
	}
}
