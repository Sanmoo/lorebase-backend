package application

import (
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// captureStdout runs fn while redirecting os.Stdout to a pipe, and returns
// everything written to stdout during the call. Used to assert on the
// [search_series]/[get_series] log lines (fmt.Printf to stdout), which also
// keeps the mutation-testing `statement/remove` mutants for those logs killed.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	defer func() { os.Stdout = old }()

	fn()

	w.Close()
	out, _ := io.ReadAll(r)
	return string(out)
}
