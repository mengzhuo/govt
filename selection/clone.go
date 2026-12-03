package selection

import "github.com/mengzhuo/govt"

// CloneWithSelection clones rows top through bottom and clips sel to the
// cloned range. It returns a nil selection when there is no overlap.
func CloneWithSelection(term *govt.Terminal, top, bottom int, sel *Selection) (*govt.Terminal, *Selection) {
	clone := term.CloneRows(top, bottom)
	if sel == nil {
		return clone, nil
	}
	r, ok := sel.Resolve(term)
	if !ok {
		return clone, nil
	}
	if r.End.Row < top || r.Start.Row > bottom {
		return clone, nil
	}
	start := r.Start
	end := r.End
	if start.Row < top {
		start.Row = top
	}
	if end.Row > bottom {
		end.Row = bottom
		if !sel.rectangle {
			cols, _ := term.Size()
			end.Col = cols - 1
		}
	}
	start.Row -= top
	end.Row -= top
	if start.Row < 0 {
		start.Row = 0
	}
	if end.Row < 0 {
		end.Row = 0
	}
	_, rows := clone.Size()
	if start.Row >= rows {
		start.Row = rows - 1
	}
	if end.Row >= rows {
		end.Row = rows - 1
	}
	ns := NewAt(clone, start)
	ns.ExtendAt(clone, end)
	ns.rectangle = sel.rectangle
	return clone, ns
}
