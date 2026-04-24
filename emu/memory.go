package emu

const (
	MemSize       = 65536
	NumRegisters  = 8
	OpBits        = 4
	PCReg         = NumRegisters
	CCReg         = NumRegisters + 1
	TotalRegs     = NumRegisters + 2
)

const (
	R0 R = iota
	R1
	R2
	R3
	R4
	R5
	R6
	R7
)

type R uint8

type Memory []uint16

func NewMemory() Memory {
	return make(Memory, MemSize)
}

func (m Memory) Read(addr uint16) uint16 {
	return m[addr]
}

func (m Memory) Write(addr, val uint16) {
	m[addr] = val
}