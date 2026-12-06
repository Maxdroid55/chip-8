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
	register := (instruction >> 8) & 0x000F

	switch opcode {
	case 1:
		// 1NNN
		m.programCounter = instruction & 0x0FFF
	case 2:
		// 2NNN
		m.stack[m.stackPointer] = m.programCounter
		m.programCounter = instruction & 0x0FFF
		m.stackPointer += 1
	case 6:
		// 6XKK
		m.registers[register] = uint8(value)
	case 7:
		// 7XKK
		m.registers[register] += uint8(value)
	}
}

func main() {
	var m MachineState
	m.init()

	m.memory[0x200] = 0x23
	m.memory[0x201] = 0x00

	m.executeInstruction()

	fmt.Printf("program counter: %#x\n", m.programCounter)
	fmt.Printf("stack: %#x\n", m.stack)
	fmt.Printf("stack pointer: %#x\n", m.stackPointer)

}
