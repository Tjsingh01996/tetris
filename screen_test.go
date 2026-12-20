package main

import (
	"strings"
	"testing"
)

// fakeScreen is an in-memory Screen: it draws into a grid of runes and
// hands out events queued in advance, then reports EventClosed.
type fakeScreen struct {
	width, height int
	cells         [][]rune
	events        chan Event
	shown         int
	closed        bool
}

var _ Screen = (*fakeScreen)(nil)

func newFakeScreen(width, height int, events ...Event) *fakeScreen {
	f := &fakeScreen{width: width, height: height, events: make(chan Event, len(events))}
	for _, ev := range events {
		f.events <- ev
	}
	close(f.events)
	f.Clear()
	return f
}

func (f *fakeScreen) Init() error      { return nil }
func (f *fakeScreen) Fini()            { f.closed = true }
func (f *fakeScreen) Size() (int, int) { return f.width, f.height }
func (f *fakeScreen) Show()            { f.shown++ }
func (f *fakeScreen) Sync()            {}

func (f *fakeScreen) Clear() {
	f.cells = make([][]rune, f.height)
	for y := range f.cells {
		f.cells[y] = []rune(strings.Repeat(" ", f.width))
	}
}

func (f *fakeScreen) SetContent(x, y int, r rune) {
	if x >= 0 && x < f.width && y >= 0 && y < f.height {
		f.cells[y][x] = r
	}
}

func (f *fakeScreen) PollEvent() Event {
	if ev, ok := <-f.events; ok {
		return ev
	}
	return Event{Kind: EventClosed}
}

func (f *fakeScreen) count(r rune) int {
	n := 0
	for _, row := range f.cells {
		n += strings.Count(string(row), string(r))
	}
	return n
}

func key(a Action) Event { return Event{Kind: EventKey, Action: a} }

func TestRunQuitsOnQuitAction(t *testing.T) {
	screen := newFakeScreen(100, 40, key(ActionLeft), key(ActionRotate), key(ActionQuit))
	game := Game{}
	if err := game.Run(screen); err != nil {
		t.Fatal(err)
	}
	if !screen.closed {
		t.Error("Run did not call Fini")
	}
	if screen.count('|') == 0 {
		t.Error("container walls were not drawn")
	}
}

func TestRunShowsGameOver(t *testing.T) {
	// end the round, then any key leaves the game-over screen
	screen := newFakeScreen(200, 60, key(ActionEndGame), key(ActionNone))
	game := Game{}
	if err := game.Run(screen); err != nil {
		t.Fatal(err)
	}
	if !game.over {
		t.Fatal("game did not end")
	}
	if screen.count('*') == 0 {
		t.Error("GAME OVER text was not drawn")
	}
}

func TestRunStopsWhenScreenCloses(t *testing.T) {
	screen := newFakeScreen(100, 40) // no events: closes right away
	game := Game{}
	if err := game.Run(screen); err != nil {
		t.Fatal(err)
	}
}

func TestScoreCardOnTop(t *testing.T) {
	screen := newFakeScreen(100, 40, key(ActionQuit))
	game := Game{}
	if err := game.Run(screen); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(screen.cells[1]), "SCORE: 0") {
		t.Errorf("row 1 = %q, want the score card", string(screen.cells[1]))
	}
	for y := 0; y < scoreCardHeight; y++ {
		if strings.Contains(string(screen.cells[y]), "*") {
			t.Errorf("board drawn over the score card on row %d", y)
		}
	}
	// print the screen so the layout can be eyeballed with -v
	for _, row := range screen.cells[:6] {
		t.Log(strings.TrimRight(string(row), " "))
	}
}
