package main

import (
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/pocket7878/go-chip-8/beep"
)

const (
	W   = 64
	H   = 32
	SCL = 12 // 画面拡大倍率
)


func main() {
	if len(os.Args) != 2 {
		os.Exit(1)
	}

	g := NewGame()
	rom, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatalf("Failed to read from: %v", err)
	}
	g.c.LoadROM(rom)

	ebiten.SetWindowSize(W*SCL, H*SCL)
	ebiten.SetWindowTitle("Chip-8")
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}

type Game struct{
	c *Chip8
	screen *ebiten.Image
	pixels []byte
	white [4]byte
	black [4]byte
	beep *beep.Beeper
}

func NewGame() *Game {
	c := NewChip8()
	g := &Game{
		c: c,
		screen: ebiten.NewImage(W, H),
		pixels: make([]byte, W*H*4),
		white: [4]byte{123, 130, 16, 255},
		black: [4]byte{41, 65, 57, 255},
		beep: beep.NewBeeper(440),
	}

	return g
}

func (g *Game) Update() error {
	keyMap := map[uint8]ebiten.Key {
		0x1: ebiten.Key1,
		0x2: ebiten.Key2,
		0x3: ebiten.Key3,
		0xc: ebiten.Key4,

		0x4: ebiten.KeyQ,
		0x5: ebiten.KeyW,
		0x6: ebiten.KeyE,
		0xD: ebiten.KeyR,

		0x7: ebiten.KeyA,
		0x8: ebiten.KeyS,
		0x9: ebiten.KeyD,
		0xE: ebiten.KeyF,

		0xA: ebiten.KeyZ,
		0x0: ebiten.KeyX,
		0xB: ebiten.KeyC,
		0xF: ebiten.KeyV,
    }

	for chord, key := range(keyMap) {
		g.c.keys[chord] = ebiten.IsKeyPressed(key)
	}
	
	// Expect CPU is 600Hz
	for range(10) {
		g.c.Step()
	}

	g.c.Tick60Hz()
	g.beep.Beep(g.c.registers.SndTimer > 0)

	g.beep.UpdateFade()
	g.flushDisplay()

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(SCL), float64(SCL))
	screen.DrawImage(g.screen, op)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return W * SCL, H * SCL
}

func (g *Game) flushDisplay() {
	i := 0
	for y := range(H) {
		row := g.c.display[y]
		for x := range(W) {
			var c [4]byte
			if row[x] != 0 {
				c = g.white
			} else {
				c = g.black
			}
			g.pixels[i+0] = c[0]
			g.pixels[i+1] = c[1]
			g.pixels[i+2] = c[2]
			g.pixels[i+3] = c[3]
			i += 4
		}
	}
	g.screen.ReplacePixels(g.pixels)
}
