//go:build linux && amd64

package uop

import (
	"fmt"
	"syscall"
	"unsafe"
)

func call0(pc uintptr) int64

// Exec copies img.Code into a fresh page, marks it executable, and calls fn main.
// It does not call _start, so the process is not exited.
func Exec(img *Image) (int64, error) {
	if img.MainOff < 0 || img.MainOff >= len(img.Code) {
		return 0, fmt.Errorf("jit: bad main offset")
	}
	size := (len(img.Code) + 4095) &^ 4095
	mem, err := syscall.Mmap(-1, 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		return 0, err
	}
	defer syscall.Munmap(mem)
	copy(mem, img.Code)
	if err := syscall.Mprotect(mem, syscall.PROT_READ|syscall.PROT_EXEC); err != nil {
		return 0, err
	}
	pc := uintptr(unsafe.Pointer(&mem[0])) + uintptr(img.MainOff)
	return call0(pc), nil
}
