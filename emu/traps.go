package emu

import (
	"bufio"
	"fmt"
	"os"
)

func (c *CPU) handleTrap(trap uint8) error {
	switch trap {
	case 0x20:
		return c.trapGETC()
	case 0x21:
		return c.trapOUT()
	case 0x22:
		return c.trapPUTS()
	case 0x23:
		return c.trapIN()
	case 0x24:
		return c.trapPUTSP()
	case 0x25:
		c.Halt = true
		return nil
	default:
		return fmt.Errorf("unknown trap x%02x", trap)
	}
}

func (c *CPU) trapGETC() error {
	ch, _, err := bufio.NewReader(os.Stdin).ReadRune()
	if err != nil {
		return err
	}
	c.SetReg(R0, uint16(ch))
	c.SetCC(c.GetReg(R0))
	return nil
}

func (c *CPU) trapOUT() error {
	ch := rune(c.GetReg(R0) & 0xFF)
	fmt.Print(string(ch))
	return nil
}

func (c *CPU) trapPUTS() error {
	addr := c.GetReg(R0)
	for {
		val := c.ReadMem(addr)
		if val == 0 {
			break
		}
		fmt.Print(string(rune(val & 0xFF)))
		if val>>8 != 0 {
			fmt.Print(string(rune(val >> 8)))
		}
		addr++
	}
	return nil
}

func (c *CPU) trapIN() error {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter a character: ")
	ch, _, err := reader.ReadRune()
	if err != nil {
		return err
	}
	c.SetReg(R0, uint16(ch))
	c.SetCC(c.GetReg(R0))
	fmt.Println()
	return nil
}

func (c *CPU) trapPUTSP() error {
	addr := c.GetReg(R0)
	var chars []rune
	for {
		val := c.ReadMem(addr)
		if val == 0 {
			break
		}
		chars = append(chars, rune(val&0xFF))
		if val>>8 != 0 {
			chars = append(chars, rune(val>>8))
		}
		addr++
	}
	fmt.Print(string(chars))
	return nil
}