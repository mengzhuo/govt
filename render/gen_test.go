package render

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func TestCaptureRowGenChanges(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 2})
	term.WriteString("ab")
	first := Capture(term)
	term.WriteString("cd")
	second := Capture(term)
	if first.Rows[0].Gen == 0 || second.Rows[0].Gen == 0 {
		t.Fatal("row Gen not set")
	}
	if first.Rows[0].Gen == second.Rows[0].Gen {
		t.Fatalf("row Gen did not change: %d", first.Rows[0].Gen)
	}
}
