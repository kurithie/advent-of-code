package main

import (
	"bufio"
	"fmt"
	"os"
)

type Tile struct {
	Obstacle  bool
	Parcoured bool
	ParcouredLoop int
}

type Pos struct {
	X int
	Y int
}

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		fmt.Print("No input.txt file")
		return
	}
	defer f.Close()

	grid, startX, startY := ToGrid(f)

	loopCount := 0

	Patrol(grid, startX, startY, &loopCount)

	p := RemoveDuplicate()

	fmt.Println("Result:", len(p))
	fmt.Println("Wanted:", 1972)
}

func RemoveDuplicate() []Pos {
	var unique []Pos

	sampleLoop:
		for _, v := range fake {
			for i, u := range unique {
				if v.X == u.X && v.X == u.Y {
					unique[i] = v
					continue sampleLoop
				}
			}
			unique = append(unique, v)
		}
	return unique
}

func ToGrid(f *os.File) ([][]Tile, int, int) {
	scanner := bufio.NewScanner(f)

	var grid [][]Tile

	var startX, startY int

	y := 0
	for scanner.Scan() {
		grid = append(grid, []Tile{})

		for x, value := range scanner.Text() {
			if value == '^' {
				startX = x
				startY = len(grid) - 1
			}

			grid[y] = append(grid[y], Tile{Obstacle: value == '#'})
		}
		y++
	}

	return grid, startX, startY
}

func Patrol(grid [][]Tile, x, y int, loopCount *int) int {
	// When panic patrol is finish
	defer func() {
		if err := recover(); err != nil {
			fmt.Println("Patrol finish")
		}
	}()

	direction := 'N'
	dirX, dirY := GetDirection(direction)

	i := 0

	for {
		grid[y][x].Parcoured = true

		if grid[y+dirY][x+dirX].Obstacle {
			direction = ChangeDirection(direction)
			dirX, dirY = GetDirection(direction)
		} else if TryLoop(grid, x, y, direction) {
			*loopCount++
		}
		fmt.Println(x, y, string(direction))

		i++
		fmt.Println("move", i, "/ 5870")
		

		x += dirX
		y += dirY
	}
}

func GetDirection(dir rune) (int, int) {
	switch dir {
	case 'N':
		return 0, -1
	case 'S':
		return 0, 1
	case 'E':
		return 1, 0
	case 'W':
		return -1, 0
	}
	panic("Not valid direction")
}

func ChangeDirection(dir rune) rune {
	switch dir {
	case 'N':
		return 'E'
	case 'E':
		return 'S'
	case 'S':
		return 'W'
	case 'W':
		return 'N'
	}
	panic("Not valid direction")
}

var fake []Pos = []Pos{}

func TryLoop(grid [][]Tile, x, y int, direction rune) bool {
	dirX, dirY := GetDirection(direction)
	fakeObsX := x+dirX
	fakeObsY := y+dirY

	Reset(grid)

	// When panic patrol is finish
	defer func() {
		if err := recover(); err != nil {
			fmt.Println("Patrol finish")
		}
	}()

	// baseX, baseY := x, y

	for {
		grid[y][x].ParcouredLoop++

		for grid[y+dirY][x+dirX].Obstacle || (y+dirY == fakeObsY && x+dirX == fakeObsX) {
			direction = ChangeDirection(direction)
			dirX, dirY = GetDirection(direction)
		}

		x += dirX
		y += dirY

		if grid[y][x].ParcouredLoop == 4 {
			fake = append(fake, Pos{X: x, Y: y})
			return true
		}
	}
}

func Reset(grid [][]Tile) {
	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[y]); x++ {
			grid[y][x].ParcouredLoop = 0
		}
	}
}