package main

import "math/rand"

var fontSet = [80]byte{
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

type CPU struct {
	memory [4096]byte // 4KB памяти
	v      [16]byte   // регистры V0-VF
	i      uint16     // индексный регистр
	pc     uint16     // программный счётчик
	stack  [16]uint16 // стек
	sp     byte       // указатель стека

	dt byte // delay timer
	st byte // sound timer

	display [64][32]bool // экран 64x32
	keys    [16]bool     // состояние клавиш
}

type Instruction struct {
	opcode uint16
	nnn    uint16 // адрес (12 бит)
	n      byte   // nibble (4 бита)
	x      byte   // индекс регистра VX
	y      byte   // индекс регистра VY
	kk     byte   // константа (8 бит)
}

func NewCPU() *CPU {
	cpu := &CPU{
		pc: 0x200,
	}

	for i, b := range fontSet {
		cpu.memory[i] = b
	}

	return cpu
}

// LoadROM загружаем ROM в память
func (cpu *CPU) LoadROM(data []byte) {
	for i := 0; i < len(data); i++ {
		cpu.memory[cpu.pc+uint16(i)] = data[i]
	}
}

// Cycle выполняет fetch, decode, execute
func (cpu *CPU) Cycle() {
	opcode := cpu.fetch()
	instr := cpu.decode(opcode)
	cpu.execute(instr)
}

// UpdateTimers уменьшает dt и st на 1
func (cpu *CPU) UpdateTimers() {
	if cpu.dt > 0 {
		cpu.dt -= 1
	}
	if cpu.st > 0 {
		cpu.st -= 1
	}
}

// fetch получаем первые 2 байта и собираем opcode
func (cpu *CPU) fetch() uint16 {
	opcode := uint16(cpu.memory[cpu.pc])<<8 | uint16(cpu.memory[cpu.pc+1])
	cpu.pc += 2

	return opcode
}

// decode декодируем opcode в Instruction
func (cpu *CPU) decode(opcode uint16) Instruction {
	return Instruction{
		opcode: opcode,
		nnn:    opcode & 0x0FFF,
		n:      byte(opcode & 0x000F),
		x:      byte((opcode & 0x0F00) >> 8),
		y:      byte((opcode & 0x00F0) >> 4),
		kk:     byte(opcode & 0x00FF),
	}
}

// execute выполняем полученную инструкцию
func (cpu *CPU) execute(instr Instruction) {
	switch instr.opcode & 0xF000 {
	case 0x0000:
		switch instr.opcode {
		case 0x00E0: // CLS — очистить экран
			for row := range cpu.display {
				for col := range cpu.display[row] {
					cpu.display[row][col] = false
				}
			}
		case 0x00EE: // RET — вернуться из подпрограммы
			cpu.sp--
			cpu.pc = cpu.stack[cpu.sp]
		}
	case 0x1000: // JP NNN — перейти на адрес
		cpu.pc = instr.nnn
	case 0x2000: // CALL NNN — вызвать подпрограмму
		cpu.stack[cpu.sp] = cpu.pc
		cpu.sp++
		cpu.pc = instr.nnn
	case 0x3000: // SE VX, KK — пропустить если VX == KK
		if cpu.v[instr.x] == instr.kk {
			cpu.pc += 2
		}
	case 0x4000: // SNE VX, KK — пропустить если VX != KK
		if cpu.v[instr.x] != instr.kk {
			cpu.pc += 2
		}
	case 0x5000: // SE VX, VY — пропустить если VX == VY
		if cpu.v[instr.x] == cpu.v[instr.y] {
			cpu.pc += 2
		}
	case 0x6000: // LD VX, KK — загрузить KK в VX
		cpu.v[instr.x] = instr.kk
	case 0x7000: // ADD VX, KK — VX += KK
		cpu.v[instr.x] += instr.kk
	case 0x8000: // арифметика
		switch instr.n {
		case 0x0: // VX = VY
			cpu.v[instr.x] = cpu.v[instr.y]
		case 0x1: // VX |= VY
			cpu.v[instr.x] |= cpu.v[instr.y]
		case 0x2: // VX &= VY
			cpu.v[instr.x] &= cpu.v[instr.y]
		case 0x3: // VX ^= VY
			cpu.v[instr.x] ^= cpu.v[instr.y]
		case 0x4: // VX += VY, VF = перенос
			result := uint16(cpu.v[instr.x]) + uint16(cpu.v[instr.y])
			cpu.v[0xF] = byte(result >> 8) // перенос если > 255
			cpu.v[instr.x] = byte(result)
		case 0x5: // VX -= VY, VF = не заём
			if cpu.v[instr.x] > cpu.v[instr.y] {
				cpu.v[0xF] = 1 // нет заёма
			} else {
				cpu.v[0xF] = 0
			}
			cpu.v[instr.x] -= cpu.v[instr.y]
		case 0x6: // VX >>= 1, VF = сдвинутый бит
			cpu.v[0xF] = cpu.v[instr.x] & 0x1 // сохраняем младший бит
			cpu.v[instr.x] >>= 1
		case 0x7: // VX = VY - VX, VF = не заём
			if cpu.v[instr.y] > cpu.v[instr.x] {
				cpu.v[0xF] = 1 // нет заёма
			} else {
				cpu.v[0xF] = 0
			}
			cpu.v[instr.x] = cpu.v[instr.y] - cpu.v[instr.x]
		case 0xE: // VX <<= 1, VF = сдвинутый бит
			cpu.v[0xF] = (cpu.v[instr.x] >> 7) & 0x1 // сохраняем старший бит
			cpu.v[instr.x] <<= 1
		}
	case 0x9000: // SNE VX, VY — пропустить если  VX != VY
		if cpu.v[instr.x] != cpu.v[instr.y] {
			cpu.pc += 2
		}
	case 0xA000: // LD I, NNN
		cpu.i = instr.nnn
	case 0xB000: // JP V0, NNN
		cpu.pc = uint16(cpu.v[0x0]) + instr.nnn
	case 0xC000: // RND VX, KK
		cpu.v[instr.x] = byte(rand.Intn(256)) & instr.kk
	case 0xD000: // DRW — рисовать спрайт
		x := int(cpu.v[instr.x])
		y := int(cpu.v[instr.y])
		cpu.v[0xF] = 0
		for i := 0; i < int(instr.n); i++ {
			sprite := cpu.memory[cpu.i+uint16(i)]
			for j := 0; j < 8; j++ {
				cordX := (x + j) % 64
				cordY := (y + i) % 32
				oldPixel := cpu.display[cordX][cordY]
				newPixel := ((sprite >> (7 - j)) & 0x1) == 1
				if newPixel {
					if oldPixel {
						cpu.v[0xF] = 1
					}
					cpu.display[cordX][cordY] = !oldPixel
				}
			}
		}
	case 0xE000: // клавиатура
		key := cpu.keys[cpu.v[instr.x]]
		switch instr.kk {
		case 0x9E: // нажата
			if key {
				cpu.pc += 2
			}
		case 0xA1: // не нажата
			if !key {
				cpu.pc += 2
			}
		}
	case 0xF000: // разное
		switch instr.kk {
		case 0x07: // VX = dt (delay timer)
			cpu.v[instr.x] = cpu.dt
		case 0x0A: // ждать нажатия клавиши, записать в VX
			isFound := false
			for i, b := range cpu.keys {
				if b {
					cpu.v[instr.x] = byte(i)
					isFound = true
					break
				}
			}
			if !isFound {
				cpu.pc -= 2
			}
		case 0x15: // dt = VX
			cpu.dt = cpu.v[instr.x]
		case 0x18: // st = VX
			cpu.st = cpu.v[instr.x]
		case 0x1E: // I += VX
			cpu.i += uint16(cpu.v[instr.x])
		case 0x29: // I = адрес шрифта для VX
			cpu.i = uint16(cpu.v[instr.x]) * 5
		case 0x33: // BCD VX в память
			vx := cpu.v[instr.x]
			cpu.memory[cpu.i] = vx / 100
			cpu.memory[cpu.i+1] = (vx / 10) % 10
			cpu.memory[cpu.i+2] = vx % 10
		case 0x55: // сохранить V0-VX в память
			for i := 0; i <= int(instr.x); i++ {
				cpu.memory[cpu.i+uint16(i)] = cpu.v[i]
			}
		case 0x65: // загрузить V0-VX из памяти
			for i := 0; i <= int(instr.x); i++ {
				cpu.v[i] = cpu.memory[cpu.i+uint16(i)]
			}
		}
	}
}
