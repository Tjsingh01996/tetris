// TerminalScreen: the Screen implementation backed by tcell. This is the
// only file that knows about tcell.

package main

import "github.com/gdamore/tcell/v2"

type TerminalScreen struct {
	screen tcell.Screen
}

func NewTerminalScreen() (*TerminalScreen, error) {
	screen, err := tcell.NewScreen()
	if err != nil {
		return nil, err
	}
	return &TerminalScreen{screen: screen}, nil
}

func (t *TerminalScreen) Init() error      { return t.screen.Init() }
func (t *TerminalScreen) Fini()            { t.screen.Fini() }
func (t *TerminalScreen) Size() (int, int) { return t.screen.Size() }
func (t *TerminalScreen) Clear()           { t.screen.Clear() }
func (t *TerminalScreen) Show()            { t.screen.Show() }
func (t *TerminalScreen) Sync()            { t.screen.Sync() }
func (t *TerminalScreen) SetContent(x, y int, r rune) {
	t.screen.SetContent(x, y, r, nil, tcell.StyleDefault)
}

func (t *TerminalScreen) PollEvent() Event {
	for {
		switch ev := t.screen.PollEvent().(type) {
		case nil: // tcell returns nil once the screen is finalized
			return Event{Kind: EventClosed}
		case *tcell.EventResize:
			return Event{Kind: EventResize}
		case *tcell.EventKey:
			return Event{Kind: EventKey, Action: keyAction(ev)}
		}
		// mouse, paste, focus...: not used by the game, wait for the next one
	}
}

// keyAction maps terminal keys to game actions.
func keyAction(ev *tcell.EventKey) Action {
	switch ev.Key() {
	case tcell.KeyEscape, tcell.KeyCtrlC:
		return ActionQuit
	case tcell.KeyDown:
		return ActionDown
	case tcell.KeyRight:
		return ActionRight
	case tcell.KeyLeft:
		return ActionLeft
	case tcell.KeyCtrlSpace:
		return ActionEndGame
	}
	if ev.Rune() == 'r' || ev.Rune() == 'R' {
		return ActionRotate
	}
	return ActionNone
}
