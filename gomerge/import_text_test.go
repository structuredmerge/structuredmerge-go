package gomerge

import (
	"strings"
	"testing"

	"github.com/structuredmerge/structuredmerge-go/treehaver"
)

func TestImportStatementTextRecoversTheImportLine(t *testing.T) {
	cases := []struct {
		name, source, spec, want string
	}{
		{"single line", "import \"fmt\"\nimport \"strings\"\n", "\"strings\"", "import \"strings\""},
		{"aliased", "import str \"strings\"\n", "str \"strings\"", "import str \"strings\""},
		{"grouped spec", "import (\n\t\"fmt\"\n\t\"os\"\n)\n", "\"os\"", "import \"os\""},
		{"no trailing newline", "import \"fmt\"", "\"fmt\"", "import \"fmt\""},
	}
	for _, tc := range cases {
		start := strings.Index(tc.source, tc.spec)
		span := treehaver.ProcessSpan{StartByte: start, EndByte: start + len(tc.spec)}
		if got := importStatementText(tc.source, span); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
