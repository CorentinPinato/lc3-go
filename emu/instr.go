package emu

import (
	"fmt"
)

type InstrHandler func(c *CPU, inst uint16) error

var handlers [16]InstrHandler

func init() {
	handlers[0b0000] = execBR
	handlers[0b0001] = execADD
	handlers[0b0010] = execLD
	handlers[0b0011] = execST
	handlers[0b0100] = execJSR
	handlers[0b0101] = execAND
	handlers[0b0110] = execLDR
	handlers[0b0111] = execSTR
	handlers[0b1000] = execRTI
	handlers[0b1001] = execNOT
	handlers[0b1010] = execLDI
	handlers[0b1011] = execSTI
	handlers[0b1100] = execJMP
	handlers[0b1110] = execLEA
	handlers[0b1111] = execTRAP
}

func (c *CPU) Run() error {
	for !c.Halt {
		if err := c.Step(); err != nil {
			return err
		}
	}
	return nil
}

func (c *CPU) Step() error {
	inst := c.Fetch()
	op := inst >> 12
	if handlers[op] == nil {
		return nil
	}
	if err := handlers[op](c, inst); err != nil {
		return fmt.Errorf("at PC %04x: %w", c.GetPC()-1, err)
	}
	return nil
}

func execADD(c *CPU, inst uint16) error {
	dr := R((inst >> 9) & 0x7)
	sr1 := R((inst >> 6) & 0x7)
	if inst&(1<<5) != 0 {
		imm5 := SEXT(inst, 5)
		c.SetReg(dr, c.GetReg(sr1)+imm5)
	} else {
		sr2 := R(inst & 0x7)
		c.SetReg(dr, c.GetReg(sr1)+c.GetReg(sr2))
	}
	c.SetCC(c.GetReg(dr))
	return nil
}

func execAND(c *CPU, inst uint16) error {
	dr := R((inst >> 9) & 0x7)
	sr1 := R((inst >> 6) & 0x7)
	if inst&(1<<5) != 0 {
		imm5 := SEXT(inst, 5)
		c.SetReg(dr, c.GetReg(sr1)&imm5)
	} else {
		sr2 := R(inst & 0x7)
		c.SetReg(dr, c.GetReg(sr1)&c.GetReg(sr2))
	}
	c.SetCC(c.GetReg(dr))
	return nil
}

func execNOT(c *CPU, inst uint16) error {
	dr := R((inst >> 9) & 0x7)
	sr := R((inst >> 6) & 0x7)
	c.SetReg(dr, ^c.GetReg(sr))
	c.SetCC(c.GetReg(dr))
	return nil
}

func execBR(c *CPU, inst uint16) error {
	n := (inst>>11)&1 != 0
	z := (inst>>10)&1 != 0
	p := (inst>>9)&1 != 0
	if (n && c.CC&CC_N != 0) || (z && c.CC&CC_Z != 0) || (p && c.CC&CC_P != 0) {
		offset := SEXT(inst, 9)
		c.SetPC(c.GetPC() + offset)
	}
	return nil
}

func execLD(c *CPU, inst uint16) error {
	dr := R((inst >> 9) & 0x7)
	offset := SEXT(inst, 9)
	addr := c.GetPC() + offset
	c.SetReg(dr, c.ReadMem(addr))
	c.SetCC(c.GetReg(dr))
	return nil
}

func execLDI(c *CPU, inst uint16) error {
	dr := R((inst >> 9) & 0x7)
	offset := SEXT(inst, 9)
	addr := c.GetPC() + offset
	c.SetReg(dr, c.ReadMem(c.ReadMem(addr)))
	c.SetCC(c.GetReg(dr))
	return nil
}

func execLDR(c *CPU, inst uint16) error {
	dr := R((inst >> 9) & 0x7)
	baseR := R((inst >> 6) & 0x7)
	offset := SEXT(inst, 6)
	c.SetReg(dr, c.ReadMem(c.GetReg(baseR)+offset))
	c.SetCC(c.GetReg(dr))
	return nil
}

func execLEA(c *CPU, inst uint16) error {
	dr := R((inst >> 9) & 0x7)
	offset := SEXT(inst, 9)
	c.SetReg(dr, c.GetPC()+offset)
	return nil
}

func execST(c *CPU, inst uint16) error {
	sr := R((inst >> 9) & 0x7)
	offset := SEXT(inst, 9)
	c.WriteMem(c.GetPC()+offset, c.GetReg(sr))
	return nil
}

func execSTI(c *CPU, inst uint16) error {
	sr := R((inst >> 9) & 0x7)
	offset := SEXT(inst, 9)
	addr := c.GetPC() + offset
	c.WriteMem(c.ReadMem(addr), c.GetReg(sr))
	return nil
}

func execSTR(c *CPU, inst uint16) error {
	sr := R((inst >> 9) & 0x7)
	baseR := R((inst >> 6) & 0x7)
	offset := SEXT(inst, 6)
	c.WriteMem(c.GetReg(baseR)+offset, c.GetReg(sr))
	return nil
}

func execJSR(c *CPU, inst uint16) error {
	c.SetReg(R7, c.GetPC())
	if inst&(1<<11) != 0 {
		offset := SEXT(inst, 11)
		c.SetPC(c.GetPC() + offset)
	} else {
		baseR := R((inst >> 6) & 0x7)
		c.SetPC(c.GetReg(baseR))
	}
	return nil
}

func execJMP(c *CPU, inst uint16) error {
	baseR := R((inst >> 6) & 0x7)
	c.SetPC(c.GetReg(baseR))
	return nil
}

func execRTI(c *CPU, inst uint16) error {
	return fmt.Errorf("RTI: privilege violation")
}

func execTRAP(c *CPU, inst uint16) error {
	c.SetReg(R7, c.GetPC())
	trapnum := uint8(inst & 0xFF)
	return c.handleTrap(trapnum)
}