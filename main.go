package main

import (
	"context"
	"os"
	"time"

	"github.com/jmann345/snek/opts"
	"github.com/nsf/termbox-go"
)

// IDEA: rewrite everything in lua
// TODO: Go through each TODO and delete them as you go

type GameState byte

const (
	StartScreen GameState = iota
	GameScreen
)

type Pos struct {
	i int
	j int
}

type Dir Pos

type Alive bool

type Game struct {
	state      GameState
	grid       [][]Alive
	cursor     Pos
	cfg        Cfg
	ux         UX
	startTime  time.Time
}

// TODO::Refactor to only initialize parts that require logic
// (but see if logic can be handled within pkl file)
// Also TODO : Take rgb values for all colors and use RGBToAttribute

func main() {
	// TODO: path should be var determined by user input

	err := termbox.Init()
	if err != nil {
		panic(err)
	}
	defer termbox.Close()

	// "go run . --config {filepath}"
    var cfgPath string
    if len(os.Args) == 3 && (os.Args[1] == "-c" || os.Args[1] == "--config") {
        cfgPath = os.Args[2]
    } else {
        cfgPath = "pkl/defaultOpts.pkl"
    }
	opts, err := opts.LoadFromPath(context.Background(), cfgPath)
	if err != nil {
		panic(err) // alternatively - if user does not have pkl, just set default opts. require pkl for configuration tho
	}
	ux, cfg := initConfig(opts)

    game := restartGame(true, ux, cfg)
	game.render()
	go game.handleInput()

	game.gameLoop()
}

func restartGame(start bool, ux UX, cfg Cfg) Game {
	grid := make([][]Alive, cfg.rows)
	for i := range grid {
		grid[i] = make([]Alive, cfg.cols)
	}
    var gs GameState
    if start {
        gs = StartScreen
    } else {
        gs = GameScreen
    }

	return Game{
		state:      gs,
		grid:       grid,
		cursor:     Pos{cfg.rows / 2, cfg.cols / 2},
		cfg:        cfg,
		ux:         ux,
	}
}

func (g *Game) gameLoop() {
	for {
		g.render()

		if g.state == GameScreen {
			time.Sleep(250 * time.Millisecond)
			g.updateGameState()
		}
	}
}

func (g *Game) setBorder(offset int) {
	for x := 0; x <= g.cfg.cols*2+2; x++ {
		termbox.SetCell(x+offset, 0, ' ', termbox.ColorDarkGray, termbox.ColorDarkGray)
		termbox.SetCell(x+offset, g.cfg.rows+1, ' ', termbox.ColorDarkGray, termbox.ColorDarkGray)
	}
	for y := 0; y <= g.cfg.rows+1; y++ {
		termbox.SetCell(offset, y, ' ', termbox.ColorDarkGray, termbox.ColorDarkGray)
		termbox.SetCell(1+offset, y, ' ', termbox.ColorDarkGray, termbox.ColorDarkGray)

		termbox.SetCell(2*g.cfg.cols+2+offset, y, ' ', termbox.ColorDarkGray, termbox.ColorDarkGray)
		termbox.SetCell(2*g.cfg.cols+3+offset, y, ' ', termbox.ColorDarkGray, termbox.ColorDarkGray)
	}
}

func (g *Game) render() {
	defer termbox.Flush()

	err := termbox.Clear(termbox.ColorDarkGray, termbox.ColorDarkGray)
	if err != nil {
		panic(err)
	}

	g.setBorder(0)
	switch g.state {
	case StartScreen:
		for i := range g.cfg.rows {
			for j := range g.cfg.cols {
				alive := g.grid[i][j]
				x, y := j+1, i+1

				if alive {
					if g.cursor.i == i && g.cursor.j == j {
						termbox.SetCell(x*2, y, ' ',
							termbox.ColorWhite | termbox.AttrReverse,
							termbox.ColorWhite | termbox.ColorYellow)
					} else {
						termbox.SetCell(x*2, y, ' ', termbox.ColorWhite, termbox.ColorWhite)
						termbox.SetCell(x*2+1, y, ' ', termbox.ColorWhite, termbox.ColorWhite)
					}
				} else {
					if g.cursor.i == i && g.cursor.j == j {
						termbox.SetCell(x*2, y, ' ',
							termbox.ColorBlack | termbox.AttrReverse,
							termbox.ColorBlack | termbox.ColorYellow)
					} else {
						termbox.SetCell(x*2, y, ' ', termbox.ColorBlack, termbox.ColorBlack)
						termbox.SetCell(x*2+1, y, ' ', termbox.ColorBlack, termbox.ColorBlack)
					}
				} 
			}
		}
	case GameScreen:
		for i := range g.cfg.rows {
			for j := range g.cfg.cols {
				alive := g.grid[i][j]
				x, y := j+1, i+1

				if alive {
					termbox.SetCell(x*2, y, ' ', termbox.ColorWhite, termbox.ColorWhite)
					termbox.SetCell(x*2+1, y, ' ', termbox.ColorWhite, termbox.ColorWhite)
				} else {
					termbox.SetCell(x*2, y, ' ', termbox.ColorBlack, termbox.ColorBlack)
					termbox.SetCell(x*2+1, y, ' ', termbox.ColorBlack, termbox.ColorBlack)
				} 
			}
		}
	}
}

func (g *Game) handleInput() {
	inputQueue := make(chan termbox.Event)
	go func() {
		for {
			inputQueue <- termbox.PollEvent()
		}
	}()

	var (
		h = Dir{i: 0, j: -1}
		j = Dir{i: 1, j: 0}
		k = Dir{i: -1, j: 0}
		l = Dir{i: 0, j: 1}
	)

	for {
		if ev := <-inputQueue; ev.Type == termbox.EventKey {
			switch g.state {
			case StartScreen:
				switch {
				case ev.Key == termbox.KeyEsc || ev.Key == termbox.KeyCtrlC:
					termbox.Close()
					os.Exit(0)
				case ev.Ch == 'j' || ev.Key == termbox.KeyArrowDown:
					g.cursor.i += j.i
					g.cursor.j += j.j
				case ev.Ch == 'k' || ev.Key == termbox.KeyArrowUp:
					g.cursor.i += k.i
					g.cursor.j += k.j
				case ev.Ch == 'h' || ev.Key == termbox.KeyArrowLeft:
					g.cursor.i += h.i
					g.cursor.j += h.j
				case ev.Ch == 'l' || ev.Key == termbox.KeyArrowRight:
					g.cursor.i += l.i
					g.cursor.j += l.j
				case ev.Ch == 'd' || ev.Key == termbox.KeyPgdn || ev.Key == termbox.KeySpace:
					alive := g.grid[g.cursor.i][g.cursor.j]
					g.grid[g.cursor.i][g.cursor.j] = !alive
				case ev.Ch == 's':
					g.state = GameScreen
				case ev.Ch == 'q' || ev.Key == termbox.KeyCtrlC:
					os.Exit(0)
				}
				g.cursor.i = min(g.cursor.i, g.cfg.rows-1)
				g.cursor.i = max(g.cursor.i, 0)
				g.cursor.j = min(g.cursor.j, g.cfg.cols-1)
				g.cursor.j = max(g.cursor.j, 0)
				time.Sleep(25 * time.Millisecond)
			case GameScreen:
				if ev.Ch == 'e' {
					g.state = StartScreen
				} else if ev.Ch == 'q' || ev.Key == termbox.KeyCtrlC {
					os.Exit(0)
				}
			}
		}
	}
}

func getLivingNeighbors(grid [][]Alive, i, j int, cfg Cfg) []Alive {
	liveNeighbors := make([]Alive, 0)
	for di := -1; di <= 1; di++ {
		for dj := -1; dj <= 1; dj++ {
			// in J* you could say `if di == dj == 0` :D
			if di == 0 && dj == 0 {
				continue
			}
			// ni === new i, nj === new j
			ni := i + di
			nj := j + dj

			if ni < 0 || ni >= cfg.rows || nj < 0 || nj >= cfg.cols {
				continue
			}

			if grid[ni][nj] {
				liveNeighbors = append(liveNeighbors, grid[ni][nj])
			}
		}
	}

	return liveNeighbors
}
// If the cell is alive, then it stays alive if it has either 2 or 3 live neighbors
// If the cell is dead, then it springs to life only in the case that it has 3 live neighbors
func (g *Game) updateGameState() {
	// cells to update
	cellsToUpdate := make([]Pos, g.cfg.rows * g.cfg.cols)

	for i := range g.cfg.rows {
		for j := range g.cfg.cols {
			alive := g.grid[i][j]
			liveNbs := len(getLivingNeighbors(g.grid, i, j, g.cfg))

			if alive && liveNbs != 2 && liveNbs != 3 {
				cellsToUpdate = append(cellsToUpdate, Pos{i, j})
			}

			if !alive && liveNbs == 3 {
				cellsToUpdate = append(cellsToUpdate, Pos{i, j})
			}
		}
	}

	for _, c := range cellsToUpdate {
		alive := g.grid[c.i][c.j]
		g.grid[c.i][c.j] = !alive
	}
}
