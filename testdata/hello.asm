; Simple LC-3 program: print 'Hello' then halt
; Loads string at x3100, prints via PUTS, halts
.ORIG x3000
        LEA R0, STRING
        TRAP x22
        TRAP x25
STRING  .STRINGZ "Hello, LC-3!"
        .END