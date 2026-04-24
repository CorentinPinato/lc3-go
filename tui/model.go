package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/CorentinPinato/lc3-go/emu"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type execState int

const (
	stateStopped execState = iota
	stateRunning
	stateHalted
)

type model struct {
	cpu       *emu.CPU
	execState execState
	memView   uint16
	breakpts  map[uint16]bool
	cmdInput  textinput.Model
	cmdHist   []string
	histIdx   int
	width     int
	height    int
	errMsg    string
	pastCmds  []string
	styles    *Styles
}

func New(programPath string) (*model, error) {
	cpu := emu.NewCPU()
	if err := emu.LoadObj(programPath, cpu.Mem); err != nil {
		return nil, fmt.Errorf("load: %w", err)
	}
	ti := textinput.New()
	ti.Prompt = "lc3> "
	ti.Focus()
	return &model{
		cpu:      cpu,
		memView:  0x3000,
		breakpts: make(map[uint16]bool),
		cmdInput: ti,
		styles:   DefaultStyles(),
	}, nil
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m *model) execStep() {
	if err := m.cpu.Step(); err != nil {
		m.errMsg = fmt.Sprintf("exec error: %v", err)
	}
}

func (m *model) execRun() {
	for !m.cpu.Halt {
		pc := m.cpu.GetPC()
		if m.breakpts[pc] {
			break
		}
		m.execStep()
	}
	if m.cpu.Halt {
		m.execState = stateHalted
	}
}

func (m *model) handleCmd(cmd string) {
	cmd = strings.TrimSpace(cmd)
	if cmd == "" {
		return
	}
	m.pastCmds = append(m.pastCmds, cmd)
	parts := strings.Fields(cmd)
	switch parts[0] {
	case "c", "run":
		if m.execState != stateHalted {
			m.execState = stateRunning
			m.execRun()
		}
	case "s", "step":
		if m.execState != stateHalted {
			m.execStep()
			if m.cpu.Halt {
				m.execState = stateHalted
			}
		}
	case "n", "next":
		if m.execState != stateHalted {
			inst := m.cpu.ReadMem(m.cpu.GetPC())
			op := inst >> 12
			m.execStep()
			if op == 0x4 && !m.cpu.Halt {
				retAddr := m.cpu.GetReg(emu.R7)
				for m.cpu.GetPC() != retAddr && !m.cpu.Halt {
					m.execStep()
				}
			}
			if m.cpu.Halt {
				m.execState = stateHalted
			}
		}
	case "b":
		if len(parts) >= 2 {
			addr, err := parseAddr(parts[1])
			if err != nil {
				m.errMsg = fmt.Sprintf("bad addr: %v", err)
			} else {
				m.breakpts[addr] = true
				m.errMsg = fmt.Sprintf("breakpoint set at x%04X", addr)
			}
		} else {
			m.listBreakpts()
		}
	case "d":
		if len(parts) >= 2 {
			addr, err := parseAddr(parts[1])
			if err != nil {
				m.errMsg = fmt.Sprintf("bad addr: %v", err)
			} else {
				delete(m.breakpts, addr)
				m.errMsg = fmt.Sprintf("breakpoint cleared at x%04X", addr)
			}
		} else {
			m.listBreakpts()
		}
	case "p":
		if len(parts) >= 2 {
			addr, err := parseAddr(parts[1])
			if err != nil {
				m.errMsg = fmt.Sprintf("bad addr: %v", err)
			} else {
				m.memView = addr
			}
		}
	case "r":
		m.memView = 0x3000
	case "q", "quit":
		m.execState = stateHalted
	default:
		m.errMsg = fmt.Sprintf("unknown cmd: %s", parts[0])
	}
}

func (m *model) listBreakpts() {
	if len(m.breakpts) == 0 {
		m.errMsg = "no breakpoints"
		return
	}
	var addrs []string
	for a := range m.breakpts {
		addrs = append(addrs, fmt.Sprintf("x%04X", a))
	}
	m.errMsg = "breakpoints: " + strings.Join(addrs, " ")
}

func parseAddr(s string) (uint16, error) {
	s = strings.TrimPrefix(s, "x")
	n, err := strconv.ParseUint(s, 16, 16)
	return uint16(n), err
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.cmdInput, cmd = m.cmdInput.Update(msg)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case "enter":
			cmd := m.cmdInput.Value()
			m.handleCmd(cmd)
			m.cmdInput.Reset()
			m.histIdx = len(m.pastCmds)
		}

		if m.histIdx > 0 && msg.String() == "up" {
			m.histIdx--
			m.cmdInput.SetValue(m.pastCmds[m.histIdx])
		}
	}
	return m, cmd
}

func (m *model) View() tea.View {
	if m.width == 0 {
		return tea.NewView("Loading...")
	}
	regs := RegView(formatRegs(m.cpu))
	flags := FlagsView(formatFlags(m.cpu))
	disasm := DisasmView(m.disasmLines())
	mem := MemoryView(m.memoryLines())
	help := PromptView("--- Commands ---\n  c       continue/run\n  s       step instr\n  n       next (step over)\n  b <addr> set breakpoint\n  d <addr> del breakpoint\n  p <addr> set mem view\n  r       reset mem view\n  q       quit")

	cmdLine := PromptView("lc3> ") + m.cmdInput.Value()
	if m.errMsg != "" {
		cmdLine += "\n" + ErrorView(m.errMsg)
	}

	left := lipgloss.JoinVertical(lipgloss.Top, regs, "", flags)
	center := lipgloss.JoinVertical(lipgloss.Top, disasm, "", mem)
	right := help
	layout := lipgloss.JoinHorizontal(lipgloss.Top, left, center, right)

	return tea.NewView(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, lipgloss.JoinVertical(lipgloss.Top, layout, cmdLine)))
}

func (m *model) disasmLines() []string {
	pc := m.cpu.GetPC()
	var lines []string
	for i := -2; i <= 10; i++ {
		addr := uint16(int(pc) + i)
		if int(addr) < 0 || addr == 0 {
			continue
		}
		inst := m.cpu.ReadMem(addr)
		s := fmt.Sprintf("x%04X: x%04X  %s", addr, inst, disasm(inst))
		if i == 0 {
			lines = append(lines, NextView(s))
		} else if m.breakpts[addr] {
			lines = append(lines, BreakView(s))
		} else {
			lines = append(lines, s)
		}
	}
	return lines
}

func (m *model) memoryLines() []string {
	base := m.memView
	var lines []string
	for i := 0; i < 16; i++ {
		addr := base + uint16(i)
		lines = append(lines, fmt.Sprintf("x%04X: x%04X", addr, m.cpu.ReadMem(addr)))
	}
	return lines
}

func Run(programPath string) error {
	m, err := New(programPath)
	if err != nil {
		return err
	}
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
}