# tatrix

A falling-block puzzle game that runs in your terminal, written in Go.

Pieces drop onto the board one at a time. Move and rotate them to fill
whole rows: a full row is cleared and adds a point to your score. The game
ends when the blocks stack up to the top of the board.

```
+----------------------------------------+
|                SCORE: 3                |
+----------------------------------------+
|                                        |
|                  **                    |
|                  **                    |
|                  ****                  |
|                  ****                  |
|                                        |
|      **                        **      |
|      **                        **      |
|******************    ******************|
|******************    ******************|
```

## Requirements

- Go 1.27 or newer
- A terminal (macOS, Linux, or Windows)

## Run it

```sh
git clone https://github.com/Tjsingh01996/tetris.git
cd tetris
go run .
```

Or install it and run `tetris` from anywhere:

```sh
go install github.com/Tjsingh01996/tetris@latest
```

The board is sized to fit the terminal window when the game starts, so make
the window the size you want before you run it.

## Controls

| Key | Action |
|---|---|
| ← / → | Move the piece left / right |
| ↓ | Drop the piece faster |
| `R` | Rotate the piece |
| `Esc` or `Ctrl+C` | Quit |
| `Ctrl+Space` | End the round right away |

After the game is over, press any key to exit.

## Tests

```sh
go test ./...
```

The tests run complete games on an in-memory screen, so no terminal is needed.

## How it's built

The game never talks to the terminal directly. It draws and reads input
through the `Screen` interface in [writer.go](writer.go):

```go
type Screen interface {
	Init() error
	Fini()
	Size() (width, height int)
	SetContent(x, y int, r rune)
	Clear()
	Show()
	Sync()
	PollEvent() Event
}
```

Input arrives as game actions (`ActionLeft`, `ActionRotate`, `ActionQuit`, ...)
rather than key codes. Each screen decides which of its keys map to which
action.

The terminal version is in [terminal_screen.go](terminal_screen.go) and uses
[tcell](https://github.com/gdamore/tcell). It is the only file that imports
tcell. To run the game somewhere else, such as a GUI window or a web page,
write a type with these eight methods and pass it to `Game.Run`. The
`fakeScreen` in [screen_test.go](screen_test.go) is a short, complete example.

### Files

| File | What's in it |
|---|---|
| [main.go](main.go) | Entry point: creates the terminal screen and starts a game |
| [game.go](game.go) | Game loop, input handling, scoring, drawing the board and score card |
| [writer.go](writer.go) | The `Screen` interface and event types |
| [terminal_screen.go](terminal_screen.go) | `Screen` implemented with tcell |
| [shape.go](shape.go) | A piece on the board: movement, collisions, rotation |
| [tetromino.go](tetromino.go) | The seven piece shapes and random selection |
| [plot.go](plot.go) | Drawing equations, curves and lines onto a grid |
| [letters.go](letters.go) | Block letters drawn with the plot helpers |
| [text.go](text.go) | Laying out block-letter text, such as the GAME OVER screen |
| [bitmap.go](bitmap.go) | Scaling up and printing small 0/1 bitmaps |
