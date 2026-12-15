package main

import (
	"fmt"
	"math/rand"
	"slices"
)

type MachineState struct {
	memory         [4096]byte // 4kb of memory
	registers      [16]byte   // values the program is currently working with
	indexRegister  uint16
	programCounter uint16 // location of the next instruction
	stack          [16]uint16
	stackPointer   uint8
	delay          uint8
	soundTimer     uint8
	display        [32][64]bool
	keyboard       [16]bool // stores which key is pressed (0-F)
}

func (m *MachineState) init() {
	// func to set the initial value for the programCounter
	// CHIP-8 programs normally start at addreass 0x200 (512)
	m.programCounter = 0x200
}

func (m *MachineState) getInstruction() uint16 {
	instruction := (uint16(m.memory[m.programCounter]) << 8) | uint16(m.memory[m.programCounter+1])
	m.programCounter += 2
	return instruction
}

func (m *MachineState) executeInstruction() {
	instruction := m.getInstruction()
	opcode := instruction >> 12

	// TODO: create func to do the extraction (ideally dynamic) and masking
	value := instruction & 0x00FF
	registerX := (instruction >> 8) & 0x000F

	switch opcode {
	case 0:
		switch instruction {
		case 0x00EE:
			// return instruction
			m.stackPointer--
			m.programCounter = m.stack[m.stackPointer]
			m.stack[m.stackPointer] = 0
		case 0x00E0:
			clear(m.display[:])
		}
	case 1:
		// 1NNN - jump to address NNN
		m.programCounter = instruction & 0x0FFF

	case 2:
		// 2NNN - calls NNN (subroutine)
		m.stack[m.stackPointer] = m.programCounter
		m.programCounter = instruction & 0x0FFF
		m.stackPointer++

	case 3:
		// 3XKK - skip next instruction if register VX == KK
		if m.registers[registerX] == byte(value) {
			m.programCounter += 2
		}

	case 4:
		// 4XKK - skip next instruction if register VX != KK
		if m.registers[registerX] != byte(value) {
			m.programCounter += 2
		}

	case 5:
		// 5XY0 - skip next instruction if register VX == VY
		registerY := (instruction >> 4) & 0x000F
		if m.registers[registerX] == m.registers[registerY] {
			m.programCounter += 2
		}

	case 6:
		// 6XKK - store value in register (set register VX to the value KK)
		m.registers[registerX] = uint8(value)

	case 7:
		// 7XKK - add the value KK to the value that's in register VX
		m.registers[registerX] += uint8(value)

	case 8:
		subOpCode := instruction & 0x000F
		registerY := (instruction >> 4) & 0x000F

		switch subOpCode {
		case 0:
			// 8XY0 - copies VY into VX
			m.registers[registerX] = m.registers[registerY]

		case 1:
			// 8XY1 - set VX to the bitwise OR of VX and VY
			m.registers[registerX] |= m.registers[registerY]

		case 2:
			// 8XY2 - set VX to the bitwise AND of VX and VY
			m.registers[registerX] &= m.registers[registerY]

		case 3:
			// 8XY3 - set VX to the bitwise XOR of VX and VY
			m.registers[registerX] ^= m.registers[registerY]

		case 4:
			// 8XY4 - addition with carry.
			// The sum is store stored in a wider temp value to detect overflow before storing the byte.
			sum := uint16(m.registers[registerX]) + uint16(m.registers[registerY])
			// The carry flag is in VF, which is register index 15 which is the last entry
			if sum > 0xFF {
				m.registers[15] = 1
			} else {
				m.registers[15] = 0
			}
			m.registers[registerX] = byte(sum)

		case 5:
			// 8XY5 - subtract VY from VX and store the result in VX.
			// Set VF to 1 when VX is >= VY, otherwise set it to 0 when a borrow occurs (VX < VY)
			m.registers[registerX] -= m.registers[registerY]
			if m.registers[registerX] >= m.registers[registerY] {
				m.registers[15] = 1
			} else {
				m.registers[15] = 0
			}

		case 6:
			// 8XY6 - a right shift.
			// It shifts VX right by one bit, stores the result in VX, and puts VX’s original least significant bit into VF.
			m.registers[15] = m.registers[registerX] & 1
			m.registers[registerX] >>= 1

		case 7:
			// 8XY7 - the reverse subtraction: set VX to VY − VX.
			// VF is 1 when VY is greater than or equal to VX, and 0 if the subtraction borrows.
			m.registers[registerX] = m.registers[registerY] - m.registers[registerX]
			if m.registers[registerY] >= m.registers[registerX] {
				m.registers[15] = 1
			} else {
				m.registers[15] = 0
			}

		case 0xE:
			// 8XYE - shifts VX left by one and stores VX’s original most significant bit in VF.
			m.registers[15] = m.registers[registerX] >> 7 & 1
			m.registers[registerX] <<= 1

		}

	case 9:
		// 9XY0 - skip next instruction if register VX != VY
		registerY := (instruction >> 4) & 0x000F
		if m.registers[registerX] != m.registers[registerY] {
			m.programCounter += 2
		}

	case 0xA:
		// ANNN - store NNN in registers
		m.indexRegister = instruction & 0x0FFF

	case 0xB:
		// BNNN - jump to address NNN + V0
		m.programCounter = (instruction & 0x0FFF) + uint16(m.registers[0])

	case 0xC:
		// CXKK - put a random byte, ANDed with KK, into VX
		randNum := rand.Intn(256)
		m.registers[registerX] = byte(randNum) & byte(instruction&0x00FF)

	case 0xD:
		// DXYN - read N bytes from memory starting at indexRegister
		registerY := (instruction >> 4) & 0x000F
		n := int(instruction & 0x000F)

		x := int(m.registers[registerX])
		y := int(m.registers[registerY])
		m.registers[15] = 0

		for row := 0; row < n; row++ {
			sprite := m.memory[m.indexRegister+uint16(row)]

			for col := 0; col < 8; col++ {
				mask := byte(1 << (7 - col))

				if sprite&mask != 0 {
					px := (x + col) % 64
					py := (y + row) % 32
					if m.display[py][px] {
						m.registers[15] = 1
					}
					m.display[py][px] = !m.display[py][px]
				}
			}
		}
	case 0xE:
		subOpCode := instruction & 0x00FF

		switch subOpCode {
		case 0x9E:
			// EX9E - skip the next instruction when the key numbered by VX is pressed
			if m.keyboard[m.registers[registerX]] {
				m.programCounter += 2
			}
		case 0xA1:
			// EXA1 - skip when the key numbered by VX is not pressed
			if !m.keyboard[m.registers[registerX]] {
				m.programCounter += 2
			}
		}

	case 0xF:
		subOpCode := instruction & 0x00FF

		switch subOpCode {
		case 0x0A:
			// FX0A - waits for a key press and stores that key’s number in VX
			index := slices.Index(m.keyboard[:], true)
			if index >= 0 {
				m.registers[registerX] = byte(index)
			} else {
				m.programCounter -= 2 // move back PC so same the instruction is tried again (check if a key is pressed)
			}
		case 0x1E:
			// FX1E - add VX to index
			m.indexRegister += uint16(m.registers[registerX])
		case 0x07:
			// FX07 - copy the delay timer into VX
			m.registers[registerX] = m.delay
		case 0x15:
			// FX15 - copy VX into the delay timer
			m.delay = m.registers[registerX]
		case 0x18:
			// FX18 - copy VX into the sound timer
			m.soundTimer = m.registers[registerX]
		case 0x29:
			// FX29 - set font character address. Each standard CHIP-8 font character uses 5 bytes
			m.indexRegister = 0x50 + (5 * uint16(m.registers[registerX]))

		case 0x55:
			// FX55 - store registers V0 through VX in memory, starting at address
			for x := 0; x <= int(registerX); x++ {
				m.memory[m.indexRegister+uint16(x)] = m.registers[x]
			}
		case 0x65:
			// FX65 - load V0 through VX from memory starting at I.
			for x := 0; x <= int(registerX); x++ {
				m.registers[x] = m.memory[m.indexRegister+uint16(x)]
			}
		case 0x33:
			// FX33 - stores VX as decimal digits in memory
			value := int(m.registers[registerX])

			m.memory[m.indexRegister] = byte(value / 100)
			m.memory[m.indexRegister+1] = byte((value / 10) % 10)
			m.memory[m.indexRegister+2] = byte(value % 10)
		}
	}
}

func main() {
	var m MachineState
	m.init()

	m.memory[0x200] = 0x60
	m.memory[0x201] = 0xA

	m.executeInstruction()

	m.memory[0x202] = 0xF0
	m.memory[0x203] = 0x29

	fmt.Printf("%#X\n", m.indexRegister)

	m.executeInstruction()
	fmt.Printf("%#X\n", m.indexRegister)
	fmt.Printf("%#X\n", m.registers)
	// fmt.Printf("% v \n % v", m.display[0], m.display[1])
}
