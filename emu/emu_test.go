package emu

import "testing"

func TestSEXT(t *testing.T) {
	tests := []struct {
		val  uint16
		bits uint8
		want uint16
	}{
		{0x00, 5, 0x00},
		{0x0F, 5, 0x0F},
		{0x10, 5, 0xFFF0},
		{0x1F, 5, 0xFFFF},
		{0x000, 9, 0x000},
		{0x100, 9, 0xFF00}, // bit 8 = 1, sign-extend to 0xFF00
		{0x1FF, 9, 0xFFFF}, // 9-bit -1
		{0x00, 0, 0x00},
		{0xA0, 8, 0xFFA0},  // bit 7 = 1, sign-extend to 0xFFA0,
	}
	for _, tc := range tests {
		got := SEXT(tc.val, tc.bits)
		if got != tc.want {
			t.Errorf("SEXT(%04x, %d) = %04x, want %04x", tc.val, tc.bits, got, tc.want)
		}
	}
}

func TestZEXT(t *testing.T) {
	tests := []struct {
		val  uint16
		bits uint8
		want uint16
	}{
		{0xFFFF, 8, 0x00FF},
		{0xFFFF, 4, 0x000F},
		{0x1234, 8, 0x0034},
	}
	for _, tc := range tests {
		got := ZEXT(tc.val, tc.bits)
		if got != tc.want {
			t.Errorf("ZEXT(%04x, %d) = %04x, want %04x", tc.val, tc.bits, got, tc.want)
		}
	}
}

func TestMemory(t *testing.T) {
	mem := NewMemory()
	mem.Write(0, 0x1234)
	if got := mem.Read(0); got != 0x1234 {
		t.Errorf("mem.Read(0) = %04x, want 1234", got)
	}
	mem.Write(65535, 0xABCD)
	if got := mem.Read(65535); got != 0xABCD {
		t.Errorf("mem.Read(65535) = %04x, want ABCD", got)
	}
}

func TestCPUregs(t *testing.T) {
	cpu := NewCPU()
	cpu.SetReg(R0, 42)
	if got := cpu.GetReg(R0); got != 42 {
		t.Errorf("GetReg(R0) = %d, want 42", got)
	}
	cpu.SetReg(R7, 100)
	if got := cpu.GetReg(R7); got != 100 {
		t.Errorf("GetReg(R7) = %d, want 100", got)
	}
}

func TestCPUcc(t *testing.T) {
	cpu := NewCPU()
	cpu.SetCC(0)
	if cpu.CC != CC_Z {
		t.Errorf("SetCC(0): got CC=%d, want CC_Z", cpu.CC)
	}
	cpu.SetCC(1)
	if cpu.CC != CC_P {
		t.Errorf("SetCC(1): got CC=%d, want CC_P", cpu.CC)
	}
	cpu.SetCC(0x8000)
	if cpu.CC != CC_N {
		t.Errorf("SetCC(0x8000): got CC=%d, want CC_N", cpu.CC)
	}
}

func TestCPUfetch(t *testing.T) {
	cpu := NewCPU()
	cpu.SetPC(0x3000)
	cpu.WriteMem(0x3000, 0x1234)
	cpu.WriteMem(0x3001, 0x5678)
	inst := cpu.Fetch()
	if inst != 0x1234 {
		t.Errorf("Fetch() = %04x, want 1234", inst)
	}
	if cpu.GetPC() != 0x3001 {
		t.Errorf("PC = %04x, want 3001", cpu.GetPC())
	}
	inst = cpu.Fetch()
	if inst != 0x5678 {
		t.Errorf("Fetch() = %04x, want 5678", inst)
	}
}

func TestADDregister(t *testing.T) {
	cpu := NewCPU()
	cpu.SetReg(R1, 10)
	cpu.SetReg(R2, 20)
	inst := uint16(0x1200 | uint16(R1)<<9 | uint16(R1)<<6 | uint16(R2))
	if err := execADD(cpu, inst); err != nil {
		t.Fatalf("execADD: %v", err)
	}
	if cpu.GetReg(R1) != 30 {
		t.Errorf("R1 = %d, want 30", cpu.GetReg(R1))
	}
}

func TestADDimmediate(t *testing.T) {
	cpu := NewCPU()
	cpu.SetReg(R1, 10)
	inst := uint16(0x1200 | uint16(R1)<<9 | uint16(R1)<<6 | 1<<5 | 5)
	if err := execADD(cpu, inst); err != nil {
		t.Fatalf("execADD: %v", err)
	}
	if cpu.GetReg(R1) != 15 {
		t.Errorf("R1 = %d, want 15", cpu.GetReg(R1))
	}
}

func TestNOT(t *testing.T) {
	cpu := NewCPU()
	cpu.SetReg(R1, 0xF0F0)
	inst := uint16(0x9000 | uint16(R2)<<9 | uint16(R1)<<6 | 0x3F)
	if err := execNOT(cpu, inst); err != nil {
		t.Fatalf("execNOT: %v", err)
	}
	if cpu.GetReg(R2) != 0x0F0F {
		t.Errorf("R2 = %04x, want 0F0F", cpu.GetReg(R2))
	}
}

func TestLD(t *testing.T) {
	cpu := NewCPU()
	cpu.SetPC(0x3000)
	cpu.WriteMem(0x3005, 0xBEEF)
	inst := uint16(0x2000 | uint16(R0)<<9 | 5)
	if err := execLD(cpu, inst); err != nil {
		t.Fatalf("execLD: err=%v", err)
	}
	if cpu.GetReg(R0) != 0xBEEF {
		t.Errorf("R0 = %04x, want BEEF", cpu.GetReg(R0))
	}
}

func TestST(t *testing.T) {
	cpu := NewCPU()
	cpu.SetReg(R0, 0xCAFE)
	cpu.SetPC(0x3000)
	inst := uint16(0x3000 | uint16(R0)<<9 | 5)
	if err := execST(cpu, inst); err != nil {
		t.Fatalf("execST: %v", err)
	}
	if cpu.ReadMem(0x3005) != 0xCAFE {
		t.Errorf("mem[3005] = %04x, want CAFE", cpu.ReadMem(0x3005))
	}
}

func TestBR(t *testing.T) {
	cpu := NewCPU()
	cpu.SetPC(0x3000)
	cpu.SetCC(uint16(CC_N))
	inst := uint16(0x0A20)
	if err := execBR(cpu, inst); err != nil {
		t.Fatalf("execBR: %v", err)
	}
	if cpu.GetPC() != 0x3020 {
		t.Errorf("PC = %04x, want 3020", cpu.GetPC())
	}
}

func TestJSR(t *testing.T) {
	cpu := NewCPU()
	cpu.SetPC(0x3000)
	inst := uint16(0x4820)
	if err := execJSR(cpu, inst); err != nil {
		t.Fatalf("execJSR: %v", err)
	}
	if cpu.GetReg(R7) != 0x3000 {
		t.Errorf("R7 = %04x, want 3000", cpu.GetReg(R7))
	}
	if cpu.GetPC() != 0x3020 {
		t.Errorf("PC = %04x, want 3020", cpu.GetPC())
	}
}

func TestJMP(t *testing.T) {
	cpu := NewCPU()
	cpu.SetReg(R3, 0x5000)
	inst := uint16(0xC0C0)
	if err := execJMP(cpu, inst); err != nil {
		t.Fatalf("execJMP: %v", err)
	}
	if cpu.GetPC() != 0x5000 {
		t.Errorf("PC = %04x, want 5000", cpu.GetPC())
	}
}

func TestTRAPhalt(t *testing.T) {
	cpu := NewCPU()
	inst := uint16(0xF025)
	if err := execTRAP(cpu, inst); err != nil {
		t.Fatalf("execTRAP: %v", err)
	}
	if !cpu.Halt {
		t.Error("cpu.Halt should be true")
	}
}