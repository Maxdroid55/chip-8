package main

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

	switch opcode {
	case 6:
		value := instruction & 0x00FF
		register := (instruction >> 8) & 0x000F

		m.registers[register] = uint8(value)
	}
}

func main() {
	var m MachineState
	m.init()
}
