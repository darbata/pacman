package main

import (
	"fmt"
	"os"
	"time"
	"github.com/eiannone/keyboard"
)

const (
	size = 30
	empty = 0
	pacman = 1
	ghost = 2
	wall = 3
)

type Direction int

const (
	right Direction = iota
	left 
	down
	up 
)

type Player struct {
	x int
	y int
	symbol int
	direction Direction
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

func (p *Player) Move(dir Direction) {
	switch dir {
	case up:
		if p.Y() <= 0 {
			break
		}
		p.y--
	case down:
		if p.Y() >= size - 1 {
			break
		}
		p.y++
	case left:
		if p.X() <= 0 {
			break
		}
		p.x--
	case right:
		if p.X() >= size - 1 {
			break
		}

		p.x++
	}
}

func render(g *Game) {
	// Clear screen.
	fmt.Print("\033[2J")
	moveCursorToCell(0, 0)

	board := *g.Board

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

func renderPlayerPosition(game *Game) {
	moveCursorToCell(game.Player.Y(), game.Player.X())
	fmt.Print(empty)
	game.Player.Move(game.Player.direction)
	moveCursorToCell(game.Player.Y(), game.Player.X())
	fmt.Print(game.Player.symbol)
}

// Go does not have easy way to listen to key presses without the use of `enter`, relying on a package here.
func listenToPlayerInput(input chan<- Direction) {
	keysEvents, err := keyboard.GetKeys(10)
	if err != nil {
		panic(err)
	}
	defer func() {
		_ = keyboard.Close()
	}()

	for {
		event := <-keysEvents

		if event.Err != nil {
			panic(event.Err)
		}

		if event.Key == keyboard.KeyEsc || event.Key == keyboard.KeyCtrlC {
			os.Exit(1)
		}

		switch event.Rune {
		case 'w':
			input <- up
		case 's':
			input <- down
		case 'a':
			input <- left
		case 'd':
			input <- right
		}	
	}
}

func updatePlayerDirection(p *Player, input <-chan Direction) {
	for {
		dir := <-input

		// Player is already moving in this direction no need to update.
		if (dir == p.direction) {
			continue
		}

		p.direction = dir
	}
}


func main() {

	fmt.Print("\033[=16h")

	board := [size][size]int{}
	player := Player{0, 0, pacman, right}

	game := Game{
		&board,
		player,
	}

	gameLoop := time.NewTicker(time.Second)
	done := make(chan bool)

	input := make(chan Direction, 1)
	render(&game)

	go updatePlayerDirection(&game.Player, input)
	go listenToPlayerInput(input)
	go func() {
		for {
			select {
			case <-done:
				return
			case <-gameLoop.C:
				renderPlayerPosition(&game)
			}
		}
	}()

	for {
		time.Sleep(1 * time.Second)
	}

}
