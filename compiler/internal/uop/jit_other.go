//go:build !linux || !amd64

package uop

import "fmt"

// Exec runs the assembled image in this process. This build is not linux/amd64.
func Exec(img *Image) (int64, error) {
	return 0, fmt.Errorf("uop jit runs on linux/amd64; this process is not")
}
