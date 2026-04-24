package emu

func SEXT(val uint16, bits uint8) uint16 {
	if bits == 0 {
		return 0
	}
	bit := (bits - 1) % 16
	if val&(1<<bit) != 0 {
		mask := uint16(^((1 << bits) - 1))
		return val | mask
	}
	return val & ((1 << bits) - 1)
}

func ZEXT(val uint16, bits uint8) uint16 {
	return val & ((1 << bits) - 1)
}