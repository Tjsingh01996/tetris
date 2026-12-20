// The screen the game draws on and reads input from. The game only talks to
// the Screen interface, so any backend (terminal, GUI, a fake in tests) can
// be plugged in by implementing it.

package main

// Screen is everything the game needs from a display.
// Coordinates are in cells: x is the column, y is the row, (0, 0) is top left.
type Screen interface {
	Init() error
	Fini()
	// Size is the drawable area in cells.
	Size() (width, height int)
	// SetContent puts r at (x, y). Nothing is visible until Show.
	SetContent(x, y int, r rune)
	Clear()
	Show()
	// Sync redraws everything, e.g. after the display was resized.
	Sync()
	// PollEvent blocks until the next event. Once the screen is closed it
	// returns an event of kind EventClosed.
	PollEvent() Event
}

// Action is what the player asked for. Each screen decides which of its
// keys (or buttons, gestures...) map to which action.
type Action int

const (
	ActionNone    Action = iota // a key with no game meaning
	ActionLeft                  // move the piece one column left
	ActionRight                 // move the piece one column right
	ActionDown                  // drop the piece faster
	ActionRotate                // rotate the piece clockwise
	ActionQuit                  // leave the game
	ActionEndGame               // end the round now (debug)
)

type EventKind int

const (
	EventKey    EventKind = iota // the player pressed something; see Action
	EventResize                  // the display changed size
	EventClosed                  // the screen is gone; no more events will come
)

type Event struct {
	Kind   EventKind
	Action Action // only for EventKey
}
