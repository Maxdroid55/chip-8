package main

import "fmt"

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
		// return instruction
		if instruction == 0x00EE {
			m.stackPointer--
			m.programCounter = m.stack[m.stackPointer]
			m.stack[m.stackPointer] = 0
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
		// 5XYO - skip next instruction if register VX == VY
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

	case 9:
		// 5XYO - skip next instruction if register VX != VY
		registerY := (instruction >> 4) & 0x000F
		if m.registers[registerX] != m.registers[registerY] {
			m.programCounter += 2
		}
	}
}

func main() {
	var m MachineState
	m.init()

	m.memory[0x200] = 0x60
	m.memory[0x201] = 0x0a

	m.executeInstruction()

	m.memory[0x202] = 0x63
	m.memory[0x203] = 0x0b

	m.executeInstruction()
	fmt.Printf("program counter: %#x\n", m.programCounter)

	m.memory[0x204] = 0x90
	m.memory[0x205] = 0x30

	m.executeInstruction()
	fmt.Printf("program counter: %#x\n", m.programCounter)

	// fmt.Printf("program counter: %#x\n", m.programCounter)

	// m.memory[0x300] = 0x00
	// m.memory[0x301] = 0xee

	// m.executeInstruction()

	// fmt.Printf("program counter: %#x\n", m.programCounter)
	// fmt.Printf("stack: %#x\n", m.stack)
	// fmt.Printf("stack pointer: %#x\n", m.stackPointer)
}
