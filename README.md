# LC-3 Emulator

A working LC-3 (Little Computer 3) emulator written in Go.

## Building

```bash
go build -o lc3 .
```

## Running

```bash
./lc3 <program.obj>
```

## File Format

The emulator loads text-based object files:

```
ORIG ADDR  INST1 INST2 ...
```

- `ORIG ADDR`: origin address in hex
- `INST*`: machine code words in hex

Example (`testdata/hello.obj`):
```
3000 E002 F022 F025
3003 0048 0065 006C 006C 006F 0000
```

## Test Programs

```bash
./lc3 testdata/hello.obj   # prints: Hello, LC-3!
```

## Project Structure

```
emu/
├── cpu.go      # CPU state, registers (R0-R7), PC, condition codes
├── memory.go   # 65536 x 16-bit memory array
├── instr.go    # Fetch-decode-execute loop + all 15 opcode handlers
├── traps.go    # Trap handlers (I/O system calls)
├── sign.go     # Sign/zero extension helpers
├── loader.go   # Text and binary .obj file loader
└── emu_test.go # Unit tests
main.go        # CLI entry point
```

## Architecture

- **Registers**: R0-R7 (16-bit GPRs), PC, N/Z/P condition codes
- **Memory**: 65536 x 16-bit words (addressable by uint16)
- **ISA**: 15 opcodes (ADD, AND, NOT, BR, LD, ST, LDI, STI, LDR, STR, LEA, JSR, JSRR, JMP, RET, TRAP, RTI)

## Opcode Summary

| Opcode | Instruction | Description |
|--------|-------------|-------------|
| 0001 | ADD | Register or immediate add |
| 0101 | AND | Register or immediate AND |
| 1001 | NOT | Bitwise complement |
| 0000 | BR | Conditional branch |
| 0010 | LD | Load (PC-relative) |
| 1010 | LDI | Load indirect |
| 0110 | LDR | Load base+offset |
| 1110 | LEA | Load effective address |
| 0011 | ST | Store (PC-relative) |
| 1011 | STI | Store indirect |
| 0111 | STR | Store base+offset |
| 0100 | JSR/JSRR | Jump to subroutine |
| 1100 | JMP/RET | Jump / Return |
| 1111 | TRAP | System call |
| 1000 | RTI | Return from interrupt |

## Trap Vectors

| Vector | Name | Description |
|--------|------|-------------|
| 0x20 | GETC | Read single character |
| 0x21 | OUT | Print character in R0 |
| 0x22 | PUTS | Print null-terminated string |
| 0x23 | IN | Print prompt, read char |
| 0x24 | PUTSP | Print packed string |
| 0x25 | HALT | Halt execution |

## Writing LC-3 Programs

Each line is `<addr> <hex words...>`:

```
3000 E007 F022 F025   ; LEA R0, STR / TRAP PUTS / TRAP HALT
3002 0000             ; padding (not reached)
3003 0048 0065 0000  ; STR: "He\0"
```

### Instruction Encoding Reference

```
ADD/AND:  [opcode:4] DR:3 SR1:3 mode:1 [SR2:3 or imm5:5]
BR:       [0000:4] n:1 z:1 p:1 PCOffset9:9
LD/ST:    [opcode:4] DR/SR:3 PCOffset9:9
LDI/STI:  [opcode:4] DR/SR:3 PCOffset9:9
LDR/STR:  [opcode:4] DR/SR:3 BaseR:3 offset6:6
LEA:      [1110:4] DR:3 PCOffset9:9
JSR:      [0100:4] 1:1 PCOffset11:11
JSRR:     [0100:4] 0:1 00:2 BaseR:3 000000
JMP:      [1100:4] 000:3 BaseR:3 000000
RET:      [1100:4] 000:3 111:3 000000
NOT:      [1001:4] DR:3 SR:3 111111
TRAP:     [1111:4] 0000:4 trapvect8:8
RTI:      [1000:4] 000000000000
```

