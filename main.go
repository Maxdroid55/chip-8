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

	// TODO: create func to do the extraction (ideally dynamic)
	value := instruction & 0x00FF
	register := (instruction >> 8) & 0x000F

	switch opcode {
	case 1:
		m.programCounter = instruction & 0x0FFF
	case 6:
		m.registers[register] = uint8(value)
	case 7:
		m.registers[register] += uint8(value)
	}
}

func main() {
	var m MachineState
	m.init()

	m.memory[0x200] = 0x60
	m.memory[0x201] = 0x0A

	m.memory[0x202] = 0x63
	m.memory[0x203] = 0xF2

	m.memory[0x204] = 0x73
	m.memory[0x205] = 0x05

	m.memory[0x206] = 0x12
	m.memory[0x207] = 0x34

	m.executeInstruction()
	m.executeInstruction()
	m.executeInstruction()
	m.executeInstruction()

	// fmt.Printf("%#x\n%#x\n", m.registers[0], m.registers[3])
	// fmt.Printf("%#x\n", m.registers)
	// fmt.Printf("%#x\n", m.registers[3])
	fmt.Printf("program counter: %#x\n", m.programCounter)

}
