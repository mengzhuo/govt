package govt

import "testing"

func TestGhosttyScreenRecycledRowMetadata(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4MNOP\r\n5QRST")
	scr := term.Screen()
	scr.lines[0].Wrapped = true
	scr.lines[0].Prompt = SemanticPromptStartKind
	scr.setCursor(0, 1)
	scr.CursorScrollRegionUp(2)
	if got := ghosttyScreenText(term, true); got != "2EFGH\n3IJKL\n\n4MNOP\n5QRST" {
		t.Fatalf("text = %q", got)
	}
	row := scr.lines[2]
	if row.Wrapped || row.Prompt != SemanticPromptNone {
		t.Fatalf("metadata = %+v", row)
	}
}
