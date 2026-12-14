package native

import "encoding/binary"

// kernel32Exit builds an import directory for ExitProcess. base is the RVA
// of the returned blob. iatOff is the IAT slot the entry point calls.
func kernel32Exit(base int) (blob []byte, iatOff, idtOff int) {
	hint := make([]byte, 16)
	copy(hint[2:], "ExitProcess")
	ilt := make([]byte, 16)
	binary.LittleEndian.PutUint64(ilt[0:], uint64(base))
	iat := make([]byte, 16)
	binary.LittleEndian.PutUint64(iat[0:], uint64(base))
	dll := make([]byte, 16)
	copy(dll, "kernel32.dll")
	idt := make([]byte, 40)
	binary.LittleEndian.PutUint32(idt[0:], uint32(base+16))
	binary.LittleEndian.PutUint32(idt[12:], uint32(base+48))
	binary.LittleEndian.PutUint32(idt[16:], uint32(base+32))
	blob = append(blob, hint...)
	blob = append(blob, ilt...)
	blob = append(blob, iat...)
	blob = append(blob, dll...)
	blob = append(blob, idt...)
	return blob, 32, 64
}

func peImage(blob []byte, entryOff, idtRVA int) []byte {
	const (
		fileAlign = 0x200
		sectAlign = 0x1000
		imageBase = 0x140000000
	)
	raw := alignUp(len(blob), fileAlign)
	headers := fileAlign
	optSize := 0xF0
	// DOS stub through e_lfanew
	img := make([]byte, headers+raw)
	img[0], img[1] = 'M', 'Z'
	binary.LittleEndian.PutUint32(img[0x3C:], 0x80)
	copy(img[0x80:], []byte{'P', 'E', 0, 0})
	coff := img[0x84:]
	binary.LittleEndian.PutUint16(coff[0:], 0x8664)
	binary.LittleEndian.PutUint16(coff[2:], 1)
	binary.LittleEndian.PutUint16(coff[16:], uint16(optSize))
	binary.LittleEndian.PutUint16(coff[18:], 0x22) // executable, large address aware
	opt := img[0x84+20:]
	binary.LittleEndian.PutUint16(opt[0:], 0x20B)
	opt[2] = 14
	binary.LittleEndian.PutUint32(opt[4:], uint32(raw))
	binary.LittleEndian.PutUint32(opt[16:], uint32(0x1000+entryOff))
	binary.LittleEndian.PutUint32(opt[20:], 0x1000)
	binary.LittleEndian.PutUint64(opt[24:], imageBase)
	binary.LittleEndian.PutUint32(opt[32:], sectAlign)
	binary.LittleEndian.PutUint32(opt[36:], fileAlign)
	binary.LittleEndian.PutUint16(opt[40:], 6)
	binary.LittleEndian.PutUint16(opt[48:], 6)
	binary.LittleEndian.PutUint32(opt[56:], uint32(0x1000+alignUp(len(blob), sectAlign)))
	binary.LittleEndian.PutUint32(opt[60:], uint32(headers))
	binary.LittleEndian.PutUint16(opt[68:], 3) // IMAGE_SUBSYSTEM_WINDOWS_CUI
	binary.LittleEndian.PutUint16(opt[70:], 0x8160)
	binary.LittleEndian.PutUint64(opt[72:], 0x100000)
	binary.LittleEndian.PutUint64(opt[80:], 0x1000)
	binary.LittleEndian.PutUint64(opt[88:], 0x100000)
	binary.LittleEndian.PutUint64(opt[96:], 0x1000)
	binary.LittleEndian.PutUint32(opt[108:], 16)
	// import directory is data directory index 1, at offset 112+8
	binary.LittleEndian.PutUint32(opt[112+8:], uint32(idtRVA))
	binary.LittleEndian.PutUint32(opt[112+12:], 40)
	sec := img[0x84+20+optSize:]
	copy(sec[0:], []byte(".text"))
	binary.LittleEndian.PutUint32(sec[8:], uint32(len(blob)))
	binary.LittleEndian.PutUint32(sec[12:], 0x1000)
	binary.LittleEndian.PutUint32(sec[16:], uint32(raw))
	binary.LittleEndian.PutUint32(sec[20:], uint32(headers))
	binary.LittleEndian.PutUint32(sec[36:], 0xE0000060) // code, read, execute, write
	copy(img[headers:], blob)
	return img
}

func alignUp(n, a int) int { return (n + a - 1) & ^(a - 1) }
