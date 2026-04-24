package tui

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/CorentinPinato/lc3-go/emu"
	"charm.land/lipgloss/v2"
)

type Styles struct {
	BorderColor color.Color
	Registers  lipgloss.Style
	Flags      lipgloss.Style
	Disasm     lipgloss.Style
	Memory     lipgloss.Style
	Prompt     lipgloss.Style
	Error      lipgloss.Style
	Break      lipgloss.Style
	Next       lipgloss.Style
}

func DefaultStyles() *Styles {
	s := new(Styles)
	s.BorderColor = lipgloss.Color("36")
	s.Registers = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(s.BorderColor).
		Padding(0, 1)
	s.Flags = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("226")).
		Padding(0, 1)
	s.Disasm = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("82")).
		Padding(0, 1)
	s.Memory = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("75")).
		Padding(0, 1)
	s.Prompt = lipgloss.NewStyle().
		Foreground(lipgloss.Color("240"))
	s.Error = lipgloss.NewStyle().
		Foreground(lipgloss.Color("196"))
	s.Break = lipgloss.NewStyle().
		Foreground(lipgloss.Color("226")).
		Bold(true)
	s.Next = lipgloss.NewStyle().
		Foreground(lipgloss.Color("82")).
		Bold(true)
	return s
}

var defaultStyles = DefaultStyles()

func RegView(regs string) string {
	return defaultStyles.Registers.Render(regs)
}

func FlagsView(flags string) string {
	return defaultStyles.Flags.Render(flags)
}

func DisasmView(lines []string) string {
	return defaultStyles.Disasm.Render(strings.Join(lines, "\n"))
}

func MemoryView(lines []string) string {
	return defaultStyles.Memory.Render(strings.Join(lines, "\n"))
}

func PromptView(s string) string {
	return defaultStyles.Prompt.Render(s)
}

func ErrorView(s string) string {
	return defaultStyles.Error.Render(s)
}

func BreakView(s string) string {
	return defaultStyles.Break.Render(s)
}

func NextView(s string) string {
	return defaultStyles.Next.Render(s)
}

func formatRegs(cpu *emu.CPU) string {
	var lines []string
	for r := 0; r < 8; r++ {
		val := cpu.GetReg(emu.R(r))
		lines = append(lines, fmt.Sprintf("R%d: x%04X  %6d", r, val, int16(val)))
	}
	return strings.Join(lines, "\n")
}

func formatFlags(cpu *emu.CPU) string {
	n := " "
	z := " "
	p := " "
	if cpu.CC&emu.CC_N != 0 {
		n = "N"
	}
	if cpu.CC&emu.CC_Z != 0 {
		z = "Z"
	}
	if cpu.CC&emu.CC_P != 0 {
		p = "P"
	}
	return fmt.Sprintf("N: %s  Z: %s  P: %s", n, z, p)
}

func disasm(inst uint16) string {
	op := inst >> 12
	switch op {
	case 0x0:
		n := (inst>>11)&1 != 0
		z := (inst>>10)&1 != 0
		p := (inst>>9)&1 != 0
		offset := int16(emu.SEXT(inst, 9))
		cond := ""
		if n {
			cond += "n"
		}
		if z {
			cond += "z"
		}
		if p {
			cond += "p"
		}
		return fmt.Sprintf("BR %s %d", cond, offset)
	case 0x1:
		dr := (inst >> 9) & 7
		sr := (inst >> 6) & 7
		if inst&(1<<5) != 0 {
			imm := int16(emu.SEXT(inst, 5))
			return fmt.Sprintf("ADD R%d R%d #%d", dr, sr, imm)
		}
		sr2 := inst & 7
		return fmt.Sprintf("ADD R%d R%d R%d", dr, sr, sr2)
	case 0x2:
		dr := (inst >> 9) & 7
		offset := int16(emu.SEXT(inst, 9))
		return fmt.Sprintf("LD R%d %d", dr, offset)
	case 0x3:
		sr := (inst >> 9) & 7
		offset := int16(emu.SEXT(inst, 9))
		return fmt.Sprintf("ST R%d %d", sr, offset)
	case 0x4:
		if inst&(1<<11) != 0 {
			offset := int16(emu.SEXT(inst, 11))
			return fmt.Sprintf("JSR %d", offset)
		}
		base := (inst >> 6) & 7
		return fmt.Sprintf("JSRR R%d", base)
	case 0x5:
		dr := (inst >> 9) & 7
		sr := (inst >> 6) & 7
		if inst&(1<<5) != 0 {
			imm := int16(emu.SEXT(inst, 5))
			return fmt.Sprintf("AND R%d R%d #%d", dr, sr, imm)
		}
		sr2 := inst & 7
		return fmt.Sprintf("AND R%d R%d R%d", dr, sr, sr2)
	case 0x6:
		dr := (inst >> 9) & 7
		base := (inst >> 6) & 7
		offset := int16(emu.SEXT(inst, 6))
		return fmt.Sprintf("LDR R%d R%d %d", dr, base, offset)
	case 0x7:
		sr := (inst >> 9) & 7
		base := (inst >> 6) & 7
		offset := int16(emu.SEXT(inst, 6))
		return fmt.Sprintf("STR R%d R%d %d", sr, base, offset)
	case 0x8:
		return "RTI"
	case 0x9:
		dr := (inst >> 9) & 7
		sr := (inst >> 6) & 7
		return fmt.Sprintf("NOT R%d R%d", dr, sr)
	case 0xA:
		dr := (inst >> 9) & 7
		offset := int16(emu.SEXT(inst, 9))
		return fmt.Sprintf("LDI R%d %d", dr, offset)
	case 0xB:
		sr := (inst >> 9) & 7
		offset := int16(emu.SEXT(inst, 9))
		return fmt.Sprintf("STI R%d %d", sr, offset)
	case 0xC:
		base := (inst >> 6) & 7
		if base == 7 {
			return "RET"
		}
		return fmt.Sprintf("JMP R%d", base)
	case 0xE:
		dr := (inst >> 9) & 7
		offset := int16(emu.SEXT(inst, 9))
		return fmt.Sprintf("LEA R%d %d", dr, offset)
	case 0xF:
		trap := inst & 0xFF
		return fmt.Sprintf("TRAP x%02X", trap)
	default:
		return fmt.Sprintf("UNKNOWN x%X", op)
	}
}