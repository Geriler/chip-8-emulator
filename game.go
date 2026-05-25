package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Game struct {
	width  int
	height int

	cpu *CPU
}

func NewGame(width, height int) *Game {
	return &Game{
		width:  width,
		height: height,
		cpu:    NewCPU(),
	}
}

func (g *Game) Update() error {
	for i := 0; i < 10; i++ {
		g.cpu.Cycle()
	}

	g.cpu.UpdateTimers()

	keyMap := map[ebiten.Key]byte{
		ebiten.Key1: 0x1, ebiten.Key2: 0x2, ebiten.Key3: 0x3, ebiten.Key4: 0xC,
		ebiten.KeyQ: 0x4, ebiten.KeyW: 0x5, ebiten.KeyE: 0x6, ebiten.KeyR: 0xD,
		ebiten.KeyA: 0x7, ebiten.KeyS: 0x8, ebiten.KeyD: 0x9, ebiten.KeyF: 0xE,
		ebiten.KeyZ: 0xA, ebiten.KeyX: 0x0, ebiten.KeyC: 0xB, ebiten.KeyV: 0xF,
	}

	for key, chipKey := range keyMap {
		g.cpu.keys[chipKey] = ebiten.IsKeyPressed(key)
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	scale := 10
	for x := range g.cpu.display {
		for y := range g.cpu.display[x] {
			if g.cpu.display[x][y] {
				vector.FillRect(screen, float32(x*scale), float32(y*scale), float32(scale), float32(scale), color.White, false)
			}
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.width, g.height
}
