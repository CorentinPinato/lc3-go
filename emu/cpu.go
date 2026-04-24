package emu

type CC uint8

const (
	CC_N CC = 1 << 2
	CC_Z CC = 1 << 1
	CC_P CC = 1 << 0
)

type CPU struct {
	R    [NumRegisters]uint16
	PC   uint16
	CC   CC
	Mem  Memory
	Halt bool
}

func NewCPU() *CPU {
	return &CPU{
		R:   [NumRegisters]uint16{},
		Mem: NewMemory(),
	}
}

func (c *CPU) SetCC(val uint16) {
	if val&0x8000 != 0 {
		c.CC = CC_N
	} else if val == 0 {
		c.CC = CC_Z
	} else {
		c.CC = CC_P
	}
}

func (c *CPU) GetReg(r R) uint16 {
	if r < NumRegisters {
		return c.R[r]
	}
	return 0
}

func (c *CPU) SetReg(r R, val uint16) {
	if r < NumRegisters {
		c.R[r] = val
	}
}

func (c *CPU) GetPC() uint16 {
	return c.PC
}

func (c *CPU) SetPC(val uint16) {
	c.PC = val
}

func (c *CPU) IncPC() {
	c.PC++
}

func (c *CPU) Fetch() uint16 {
	inst := c.Mem.Read(c.PC)
	c.IncPC()
	return inst
}

func (c *CPU) ReadMem(addr uint16) uint16 {
	return c.Mem.Read(addr)
}

func (c *CPU) WriteMem(addr, val uint16) {
	c.Mem.Write(addr, val)
}