package gen

import (
	"strings"

	"github.com/0thernes/ftl/internal/ast"
	"github.com/0thernes/ftl/internal/check"
)

// GenerateHLS returns the C backend with HLS pipeline pragmas on each for-loop.
// GCC ignores the pragmas. A synthesis tool reads them. This is not a bitstream.
func GenerateHLS(f *ast.File, info *check.Info) string {
	c := Generate(f, info)
	var b strings.Builder
	b.WriteString("/* FTL HLS C. Feed this file to a synthesis tool. No bitstream is produced here. */\n")
	for _, line := range strings.Split(c, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "for (") || strings.HasPrefix(trim, "while (") {
			pad := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
			b.WriteString(pad)
			b.WriteString("#pragma HLS PIPELINE II=1\n")
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}
