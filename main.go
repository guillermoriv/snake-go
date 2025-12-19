package main

import (
	"math/rand"
	"slices"
	"time"

	"github.com/gdamore/tcell/v2"
)

type Point struct{ X, Y int }

const (
	boardW = 40
	boardH = 20
	tick   = 130 * time.Millisecond
)

func main() {
	screen, err := tcell.NewScreen()
	if err != nil {
		panic(err)
	}

	if err := screen.Init(); err != nil {
		panic(err)
	}

	defer screen.Fini()

	// this is kind the gameState of the whole board and snake
	// so the first point where the snake is gonna spawn is in the middle of the board
	snake := []Point{{boardW / 2, boardH / 2}, {boardW/2 - 1, boardH / 2}, {boardW/2 - 2, boardH / 2}}
	dir := Point{1, 0}
	nextDir := dir
	food := randomFreeCell(snake)
	alive := true

	events := make(chan tcell.Event, 16)

	go func() {
		for {
			events <- screen.PollEvent()
		}
	}()

	ticker := time.NewTicker(tick)
	defer ticker.Stop()

	for {
		select {
		case ev := <-events:
			switch e := ev.(type) {
			case *tcell.EventKey:
				switch e.Key() {
				case tcell.KeyEscape, tcell.KeyCtrlC:
					return
				case tcell.KeyUp:
					nextDir = Point{X: 0, Y: -1}
				case tcell.KeyDown:
					nextDir = Point{X: 0, Y: 1}
				case tcell.KeyLeft:
					nextDir = Point{X: -1, Y: 0}
				case tcell.KeyRight:
					nextDir = Point{X: 1, Y: 0}
				default:
					switch e.Rune() {
					case 'w', 'W':
						nextDir = Point{X: 0, Y: -1}
					case 's', 'S':
						nextDir = Point{X: 0, Y: 1}
					case 'a', 'A':
						nextDir = Point{X: -1, Y: 0}
					case 'd', 'D':
						nextDir = Point{X: 1, Y: 0}
					}
				}
			case *tcell.EventResize:
				screen.Sync()
			}
		case <-ticker.C:
			if !alive {
				draw(screen, snake, food, alive)
				screen.Show()
				continue
			}

			// we shouldn't allow the snake to reverse
			if dir.X == -nextDir.X && dir.Y == -nextDir.Y {
				// ignore this situation
			} else {
				dir = nextDir
			}

			nx := snake[0].X + dir.X
			ny := snake[0].Y + dir.Y

			// wall collision (board coords are 0..boardW-1 and 0..boardH-1)
			if nx < 0 || nx >= boardW || ny < 0 || ny >= boardH {
				alive = false
				continue
			}

			newHead := Point{nx, ny}

			eating := newHead == food

			// self collision
			if isCollisioning(newHead, snake) {
				alive = false
				continue
			}

			snake = append([]Point{newHead}, snake...)

			if eating {
				food = randomFreeCell(snake)
			} else {
				snake = snake[:len(snake)-1]
			}

			draw(screen, snake, food, alive)
			screen.Show()
		}
	}
}

func draw(s tcell.Screen, snake []Point, food Point, alive bool) {
	s.Clear()

	styleBorder := tcell.StyleDefault.Foreground(tcell.ColorGray)

	for x := range boardW + 2 {
		put(s, x, 0, '─', styleBorder)
		put(s, x, boardH+1, '─', styleBorder)
	}

	for y := range boardH + 2 {
		put(s, 0, y, '│', styleBorder)
		put(s, boardW+1, y, '│', styleBorder)
	}

	put(s, 0, 0, '┌', styleBorder)
	put(s, boardW+1, 0, '┐', styleBorder)
	put(s, 0, boardH+1, '└', styleBorder)
	put(s, boardW+1, boardH+1, '┘', styleBorder)

	put(s, food.X+1, food.Y+1, '●', tcell.StyleDefault.Foreground(tcell.ColorRed))

	for i, p := range snake {
		ch := '■'
		st := tcell.StyleDefault.Foreground(tcell.ColorGreen)
		if i == 0 {
			ch = '◆'
			st = tcell.StyleDefault.Foreground(tcell.ColorLime)
		}
		put(s, p.X+1, p.Y+1, ch, st)
	}

	// HUD
	msg := "Arrows/WASD to move • Esc/Ctrl+C to quit"
	if !alive {
		msg = "Game Over • Press Esc/Ctrl+C to quit"
	}
	write(s, 0, boardH+2, msg, tcell.StyleDefault.Foreground(tcell.ColorWhite))
}

func randomFreeCell(snake []Point) Point {
	for {
		p := Point{rand.Intn(boardW), rand.Intn(boardH)}
		if !isCollisioning(p, snake) {
			return p
		}
	}
}

func isCollisioning(p Point, snake []Point) bool {
	return slices.Contains(snake, p)
}

func put(s tcell.Screen, x, y int, r rune, st tcell.Style) {
	s.SetContent(x, y, r, nil, st)
}

func write(s tcell.Screen, x, y int, text string, st tcell.Style) {
	for i, r := range text {
		s.SetContent(x+i, y, r, nil, st)
	}
}
