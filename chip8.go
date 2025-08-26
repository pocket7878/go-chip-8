package main

import (
	"log"
	"math/rand/v2"
)

const (
	PC_START   = 0x200
	FONT_START = 0x60
)

type Registers struct {
	General  [16]uint8
	I        uint16
	Delay    uint8
	SndTimer uint8
	PC       uint16
	SP       uint8
}

type Chip8 struct {
	registers         Registers
	stack             [16]uint16
	memory            [4096]uint8
	display           [32][64]uint8
	keys              [16]bool
	waitKey      bool
	waitKeyReg        uint8
	waitingKeyRelease bool
	latechedKey       int8
}

type Instruction = uint16
type Program = []Instruction

func extractRegX(inst Instruction) uint8 {
	return uint8(inst & 0x0F00 >> 8)
}

func extractRegY(inst Instruction) uint8 {
	return uint8(inst & 0x00F0 >> 4)
}

func extractKK(inst Instruction) uint8 {
	return uint8(inst & 0x00FF)
}

func extractNNN(inst Instruction) uint16 {
	return inst & 0x0FFF
}

func NewChip8() *Chip8 {
	c := &Chip8{}
	c.Reset()
	return c
}

func (m *Chip8) Reset() {
	for i := range m.memory {
		m.memory[i] = 0
	}
	m.registers.PC = PC_START
	m.registers.I = 0
	m.registers.SP = 0
	m.registers.Delay = 0
	m.registers.SndTimer = 0

	m.waitKey = false
	m.waitingKeyRelease = false
	m.latechedKey = -1
	m.waitKeyReg = 0

	var fontset = [80]uint8{
		0xF0, 0x90, 0x90, 0x90, 0xF0, // 0
		0x20, 0x60, 0x20, 0x20, 0x70, // 1
		0xF0, 0x10, 0xF0, 0x80, 0xF0, // 2
		0xF0, 0x10, 0xF0, 0x10, 0xF0, // 3
		0x90, 0x90, 0xF0, 0x10, 0x10, // 4
		0xF0, 0x80, 0xF0, 0x10, 0xF0, // 5
		0xF0, 0x80, 0xF0, 0x90, 0xF0, // 6
		0xF0, 0x10, 0x20, 0x40, 0x40, // 7
		0xF0, 0x90, 0xF0, 0x90, 0xF0, // 8
		0xF0, 0x90, 0xF0, 0x10, 0xF0, // 9
		0xF0, 0x90, 0xF0, 0x90, 0x90, // A
		0xE0, 0x90, 0xE0, 0x90, 0xE0, // B
		0xF0, 0x80, 0x80, 0x80, 0xF0, // C
		0xE0, 0x90, 0x90, 0x90, 0xE0, // D
		0xF0, 0x80, 0xF0, 0x80, 0xF0, // E
		0xF0, 0x80, 0xF0, 0x80, 0x80, // F
	}
	copy(m.memory[FONT_START:], fontset[:])
}

func (m *Chip8) LoadROM(rom []byte) {
	copy(m.memory[0x200:], rom)
}

func (m *Chip8) fetch() Instruction {
	// メモリは8bit単位だが命令は16bitなので、PCは2ずつインクリメントされることに注意
	inst := uint16(m.memory[m.registers.PC])<<8 | uint16(m.memory[m.registers.PC+1])
	// ほぼ全ての命令でPCは2ずつ進めるので良いのでこの時点で進めておく
	// スキップ系の命令については、+2さらに進めることでスキップを実現する
	m.registers.PC += 2
	return inst
}

func (m *Chip8) Step() {
	// キー待ちなのかどうか
	if m.waitKey {
		// キーは押下済みで、リリース待ちなのかどうか
		if m.waitingKeyRelease {
			// 押下されたキーがリリースされたかどうか
			if m.latechedKey >= 0 && !m.keys[m.latechedKey] {
				// リリースされていたら、レジスタに書きこんで処理を抜ける
				m.registers.General[m.waitKeyReg] = uint8(m.latechedKey)
				m.waitKey = false
				m.waitingKeyRelease = false
				m.latechedKey = -1
			}
			return
		}
		// キーは押下されていないので、押下待ち
		for k := range(16) {
			if m.keys[k] {
				m.latechedKey = int8(k)
				m.waitingKeyRelease = true
				return
			}
		}
		return
	}

	inst := m.fetch()
	if (inst & 0xF000) == 0 {
		switch inst {
		case 0x00E0:
			// 0x00E0 CLS
			for y := 0; y < 32; y++ {
				for x := 0; x < 64; x++ {
					m.display[y][x] = 0
				}
			}
		case 0x00EE:
			// 0x00EE RET
			m.registers.PC = m.stack[m.registers.SP]
			m.registers.SP -= 1
		default:
			// 0x0nnn SYS addr
			m.registers.PC = extractNNN(inst)
		}
	} else if (inst & 0xF000) == 0x1000 {
		// 0x1nnn JP addr
		m.registers.PC = extractNNN(inst)
	} else if (inst & 0xF000) == 0x2000 {
		// 0x2nnn CALL addr
		m.registers.SP += 1
		m.stack[m.registers.SP] = m.registers.PC
		m.registers.PC = extractNNN(inst)
	} else if (inst & 0xF000) == 0x3000 {
		// 0x3xkk SE Vx, byte
		reg := extractRegX(inst)
		kk := extractKK(inst)
		if m.registers.General[reg] == kk {
			m.registers.PC += 2
		}
	} else if (inst & 0xF000) == 0x4000 {
		// 0x4xkk SNE Vx, byte
		reg := extractRegX(inst)
		kk := extractKK(inst)
		if m.registers.General[reg] != kk {
			m.registers.PC += 2
		}
	} else if (inst & 0xF00F) == 0x5000 {
		// 0x5xy0 SE Vx, Vy
		reg_x := extractRegX(inst)
		reg_y := extractRegY(inst)
		if m.registers.General[reg_x] == m.registers.General[reg_y] {
			m.registers.PC += 2
		}
	} else if (inst & 0xF000) == 0x6000 {
		// 0x6xkk LD Vx, byte
		reg := extractRegX(inst)
		kk := extractKK(inst)
		m.registers.General[reg] = kk
	} else if (inst & 0xF000) == 0x7000 {
		// 0x7xkk ADD Vx, byte
		reg := extractRegX(inst)
		kk := extractKK(inst)
		m.registers.General[reg] += kk
	} else if (inst & 0xF00F) == 0x8000 {
		// 0x8xy0 LD Vx, Vy
		reg_x := extractRegX(inst)
		reg_y := extractRegY(inst)
		m.registers.General[reg_x] = m.registers.General[reg_y]
	} else if (inst & 0xF00F) == 0x8001 {
		// 0x8xy1 OR Vx, Vy
		reg_x := extractRegX(inst)
		reg_y := extractRegY(inst)
		m.registers.General[reg_x] |= m.registers.General[reg_y]
	} else if (inst & 0xF00F) == 0x8002 {
		// 0x8xy1 AND Vx, Vy
		reg_x := extractRegX(inst)
		reg_y := extractRegY(inst)
		m.registers.General[reg_x] &= m.registers.General[reg_y]
	} else if (inst & 0xF00F) == 0x8003 {
		// 0x8xy3 XOR Vx, Vy
		reg_x := extractRegX(inst)
		reg_y := extractRegY(inst)
		m.registers.General[reg_x] ^= m.registers.General[reg_y]
	} else if (inst & 0xF00F) == 0x8004 {
		// 0x8xy4 ADD Vx, Vy
		reg_x := extractRegX(inst)
		reg_y := extractRegY(inst)
		a := uint16(m.registers.General[reg_x])
		b := uint16(m.registers.General[reg_y])
		sum := a + b
		m.registers.General[reg_x] = uint8(sum & 0x00FF)
		if sum > 0xFF {
			m.registers.General[0xF] = 1
		} else {
			m.registers.General[0xF] = 0
		}
	} else if (inst & 0xF00F) == 0x8005 {
		// 0x8xy5 SUB Vx, Vy
		reg_x := extractRegX(inst)
		reg_y := extractRegY(inst)
		vx := m.registers.General[reg_x]
		vy := m.registers.General[reg_y]

		res := vx - vy

		var flag uint8
		if vx >= vy {
			flag = 1
		} else {
			flag = 0
		}
		m.registers.General[reg_x] = res
		m.registers.General[0xF] = flag
	} else if (inst & 0xF00F) == 0x8006 {
		// 0x8xy6 SHR Vx{, Vy}
		reg_x := extractRegX(inst)
		var flag uint8
		if (m.registers.General[reg_x] & 0x01) == 1 {
			flag = 1
		} else {
			flag = 0
		}
		m.registers.General[reg_x] = m.registers.General[reg_x] >> 1
		m.registers.General[0xF] = flag
	} else if (inst & 0xF00F) == 0x8007 {
		// 0x8xy7 SUBN Vx, Vy
		reg_x := extractRegX(inst)
		reg_y := extractRegY(inst)
		vx := m.registers.General[reg_x]
		vy := m.registers.General[reg_y]

		res := vy - vx
		var flag uint8
		if vy >= vx {
			flag = 1
		} else {
			flag = 0
		}
		m.registers.General[reg_x] = res
		m.registers.General[0xF] = flag
	} else if (inst & 0xF00F) == 0x800E {
		// 0x8xyE SHL Vx{, Vy}
		reg_x := extractRegX(inst)
		var flag uint8
		if (m.registers.General[reg_x] & 0x80) == 0x80 {
			flag = 1
		} else {
			flag = 0
		}
		m.registers.General[reg_x] = m.registers.General[reg_x] << 1
		m.registers.General[0xF] = flag
	} else if (inst & 0xF00F) == 0x9000 {
		// 0x9xy0 SNE Vx, Vy
		reg_x := extractRegX(inst)
		reg_y := extractRegY(inst)
		if m.registers.General[reg_x] != m.registers.General[reg_y] {
			m.registers.PC += 2
		}
	} else if (inst & 0xF000) == 0xA000 {
		// 0xAnnn LD I, addr
		m.registers.I = extractNNN(inst)
	} else if (inst & 0xF000) == 0xB000 {
		// 0xBnnn JP V0, addr
		m.registers.PC = uint16(m.registers.General[0]) + extractNNN(inst)
	} else if (inst & 0xF000) == 0xC000 {
		// 0xCxkk RND Vx, byte
		reg := extractRegX(inst)
		kk := extractKK(inst)
		r := uint8(rand.IntN(256))
		m.registers.General[reg] = r & kk
	} else if (inst & 0xF000) == 0xD000 {
		// 0xDxyn DRW Vx, Vy, nibble
		reg_x := extractRegX(inst)
		reg_y := extractRegY(inst)
		n := inst & 0x000F
		// Display is loop on the edge
		vx := int(m.registers.General[reg_x] % 64)
		vy := int(m.registers.General[reg_y] % 32)
		m.registers.General[0xF] = 0
		for row := 0; row < int(n); row++ {
			sprite := m.memory[m.registers.I+uint16(row)]
			py := (vy + row) % 32
			// Sprite is 8-bit width
			for bit := 0; bit < 8; bit++ {
				px := (vx + bit) % 64
				// Sprite is right padded
				if (sprite & (0x80 >> bit)) != 0 {
					if m.display[py][px] == 1 {
						m.registers.General[0xF] = 1
					}
					m.display[py][px] ^= 1
				}
			}
		}
	} else if (inst & 0xF0FF) == 0xE09E {
		// 0xEx9E SKP Vx
		reg := extractRegX(inst)
		if m.keys[m.registers.General[reg]] {
			m.registers.PC += 2
		}
	} else if (inst & 0xF0FF) == 0xE0A1 {
		// 0xExA1 SKNP Vx
		reg := extractRegX(inst)
		if !m.keys[m.registers.General[reg]] {
			m.registers.PC += 2
		}
	} else if (inst & 0xF0FF) == 0xF007 {
		// 0xFx07 LD DT
		reg := extractRegX(inst)
		m.registers.General[reg] = m.registers.Delay
	} else if (inst & 0xF0FF) == 0xF00A {
		// 0xFx0A LD Vx, K
		reg := extractRegX(inst)
		m.waitKey = true
		m.waitKeyReg = reg
		m.waitingKeyRelease = false
		m.latechedKey = -1
	} else if (inst & 0xF0FF) == 0xF015 {
		// 0xFx15 LD DT, Vx
		reg := extractRegX(inst)
		m.registers.Delay = m.registers.General[reg]
	} else if (inst & 0xF0FF) == 0xF018 {
		// 0xFx18 LD ST, Vx
		reg := extractRegX(inst)
		m.registers.SndTimer = m.registers.General[reg]
	} else if (inst & 0xF0FF) == 0xF01E {
		// 0xFx1E ADD I, Vx
		reg := extractRegX(inst)
		m.registers.I += uint16(m.registers.General[reg])
	} else if (inst & 0xF0FF) == 0xF029 {
		// 0xFx29 LD F, Vx
		reg := extractRegX(inst)
		// Font is 8bit x 5row size
		m.registers.I = uint16(FONT_START + int(m.registers.General[reg]*5))
	} else if (inst & 0xF0FF) == 0xF033 {
		// 0xFx33 LD B, Vx
		reg := extractRegX(inst)
		vx := m.registers.General[reg]
		m.memory[m.registers.I] = vx / 100
		m.memory[m.registers.I+1] = (vx / 10) % 10
		m.memory[m.registers.I+2] = vx % 10
	} else if (inst & 0xF0FF) == 0xF055 {
		// 0xFx55 LD [I], Vx
		reg := extractRegX(inst)
		for i := 0; i <= int(reg); i++ {
			m.memory[m.registers.I+uint16(i)] = m.registers.General[i]
		}
	} else if (inst & 0xF0FF) == 0xF065 {
		// 0xFx65 LD Vx, [I]
		reg := extractRegX(inst)
		for i := 0; i <= int(reg); i++ {
			m.registers.General[i] = m.memory[m.registers.I+uint16(i)]
		}
	} else {
		log.Fatalf("Unsupported instruction: %x\n", inst)
	}
}

func (m *Chip8) Tick60Hz() {
	if m.registers.Delay > 0 {
		m.registers.Delay--
	}
	if m.registers.SndTimer > 0 {
		m.registers.SndTimer--
	}
}
