package main

import (
	"fmt"
	"time"
)

const (
	size = 30
	empty = 0
	pacman = 1
	ghost = 2
	wall = 3
)

type Player struct {
	x int
	y int
	symbol int
}


type Game struct {
	Board *[size][size]int
	Player Player
} 

func (p *Player) X() int {
	return p.x
}

func (p *Player) Y() int {
	return p.y
}

func (p *Player) Symbol() int {
	return p.symbol
}

func (p *Player) Move(direction string) {
	switch direction {
	case "up":
		p.y--
	case "down":
		p.y++
	case "left":
		p.x--
	case "right":
		p.x++
	}
}

func render(g *Game) {
	// Clear screen.
	fmt.Print("\033[2J")
	moveCursorToCell(0, 0)

	board := *g.Board

	board[g.Player.Y()][g.Player.X()] = empty
	board[g.Player.Y()][g.Player.X()] = g.Player.symbol

	for i := range len(board) {
		for j := range len(board[0]) {
			fmt.Printf("%v ", board[i][j])
		}
		fmt.Println()
	}

}

func moveCursorToCell(line, column int) {
	// Cell width to height ratio is 2:1
	fmt.Printf("\033[%d;%df", line+1, column*2+1)
}

func main() {

	fmt.Print("\033[=16h")

	board := [size][size]int{}
	player := Player{0, 0, pacman}

	game := Game{
		&board,
		player,
	}

	gameLoop := time.NewTicker(time.Second)
	done := make(chan bool)


	render(&game)


	go func() {
		for {
			select {
			case <-done:
				return
			case <-gameLoop.C:
				moveCursorToCell(game.Player.Y(), game.Player.X())
				fmt.Print("0")
				game.Player.Move("right")
				moveCursorToCell(game.Player.Y(), game.Player.X())
				fmt.Print("1")
			}
		}
	}()

	for {
		time.Sleep(1 * time.Second)
	}

}
