package main

import (
	"flag"
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	var romPath string
	flag.StringVar(&romPath, "rom", "", "path to ROM file")
	flag.Parse()

	if romPath == "" {
		log.Fatal("rom path is required")
	}

	width, height := 640, 320

	g := NewGame(width, height)

	data, err := os.ReadFile(romPath)
	if err != nil {
		log.Fatal(err)
	}
	g.cpu.LoadROM(data)

	if err = ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
