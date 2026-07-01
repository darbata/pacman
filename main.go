package main

import (
	"fmt"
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

	// Clears screen on Linux.
	// Different codes exist for different OS.
	fmt.Print("\033[H\033[2J")

	fmt.Println()
	board := *g.Board

	board[g.Player.X()][g.Player.Y()] = empty
	board[g.Player.X()][g.Player.Y()] = g.Player.symbol

	for i := range len(board) {
		for j := range len(board[0]) {
			fmt.Printf("%v ", board[i][j])
		}
		fmt.Println()
	}
}

func main() {

	board := [size][size]int{}
	player := Player{0, 0, pacman}

	game := Game{
		&board,
		player,
	}

	for true {
		render(&game)
	}
}
