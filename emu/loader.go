package emu

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
)

func LoadObj(path string, mem Memory) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if len(line) == 0 || line[0] == ';' || line[0] == '#' {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}

		var orig uint16
		if _, err := fmt.Sscanf(parts[0], "%x", &orig); err != nil {
			continue
		}

		for i := 1; i < len(parts); i++ {
			var val uint16
			if _, err := fmt.Sscanf(parts[i], "%x", &val); err != nil {
				continue
			}
			mem.Write(orig, val)
			orig++
		}
	}
	return scanner.Err()
}

func LoadObjBinary(path string, mem Memory) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return err
	}

	size := stat.Size()
	if size%2 != 0 {
		return fmt.Errorf("file size %d not even", size)
	}

	data := make([]uint16, size/2)
	if err := binary.Read(f, binary.BigEndian, data); err != nil {
		return fmt.Errorf("binary read: %w", err)
	}

	orig := data[0]
	for i := 1; i < len(data); i++ {
		mem.Write(orig, data[i])
		orig++
	}

	return nil
}