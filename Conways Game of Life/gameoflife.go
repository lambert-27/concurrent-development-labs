//gameoflife.go
//Copyright (C) 2026 Mark Lambert

// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://gnu.org>.

// --------------------------------------------
// Author: Mark Lambert (c00192497@setu.ie)
// Created on 18/10/2026
// -------------------------------------------

// Uses double buffering, grid holds the current generation,
// buffer is full of the next frames generation. Once all cells
// are calculated grid and buffer are swapped, preventing updates
// to one cell from affecting calculating between neighbour cells
// within the same frame
package main

import (
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	scale  = 2
	width  = 300
	height = 300
)

var (
	blue   = rl.Color{R: 69, G: 145, B: 196, A: 255}
	yellow = rl.Color{R: 255, G: 230, B: 120, A: 255}
	// grid holds the current generation of cells
	grid [width][height]uint8
	// buffer is where the next generation is calculated before it becomes grid
	buffer [width][height]uint8
)

func update() {
	// use grid when calculating, so every cell uses the same generation
	for x := 1; x < width-1; x++ {
		for y := 1; y < height-1; y++ {
			buffer[x][y] = 0
			// Count the eight cells around this cell
			n := grid[x-1][y-1] + grid[x-1][y] + grid[x-1][y+1] +
				grid[x][y-1] + grid[x][y+1] +
				grid[x+1][y-1] + grid[x+1][y] + grid[x+1][y+1]

			if grid[x][y] == 0 && n == 3 {
				buffer[x][y] = 1
			} else if n >= 2 && n <= 3 {
				buffer[x][y] = grid[x][y]
			}
		}
	}

	// buffer, the finished next generation becomes the current one
	grid, buffer = buffer, grid
}

func draw() {
	rl.BeginDrawing()
	rl.ClearBackground(blue)

	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {
			if grid[x][y] == 1 {
				rl.DrawRectangle(int32(x*scale), int32(y*scale), scale, scale, yellow)
			}
		}
	}

	rl.EndDrawing()
}

func main() {
	for x := 1; x < width-1; x++ {
		for y := 1; y < height-1; y++ {
			if rand.Float32() < 0.5 {
				grid[x][y] = 1
			}
		}
	}

	rl.InitWindow(width*scale, height*scale, "Game of Life")
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)

	frame := 0
	for !rl.WindowShouldClose() {
		frame++
		if frame == 20 {
			// Update every 20 frames while continuing to draw at 60 FPS
			update()
			frame = 0
		}
		draw()
	}
}
