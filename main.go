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

func main() {
	var m MachineState
	m.init()

	m.memory[0x200] = 0x60
	m.memory[0x201] = 0x0A

	fmt.Printf("%#x \n", m.getInstruction())
}
