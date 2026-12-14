package govt

// decModeID is a compact index for a supported DEC private mode.
type decModeID uint8

const (
	dm1    decModeID = iota // 1
	dm2    decModeID = iota // 2
	dm3    decModeID = iota // 3
	dm4    decModeID = iota // 4
	dm5    decModeID = iota // 5
	dm6    decModeID = iota // 6
	dm7    decModeID = iota // 7
	dm8    decModeID = iota // 8
	dm9    decModeID = iota // 9
	dm12   decModeID = iota // 12
	dm25   decModeID = iota // 25
	dm40   decModeID = iota // 40
	dm45   decModeID = iota // 45
	dm47   decModeID = iota // 47
	dm66   decModeID = iota // 66
	dm69   decModeID = iota // 69
	dm1000 decModeID = iota // 1000
	dm1002 decModeID = iota // 1002
	dm1003 decModeID = iota // 1003
	dm1004 decModeID = iota // 1004
	dm1005 decModeID = iota // 1005
	dm1006 decModeID = iota // 1006
	dm1007 decModeID = iota // 1007
	dm1008 decModeID = iota // 1008
	dm1015 decModeID = iota // 1015
	dm1016 decModeID = iota // 1016
	dm1034 decModeID = iota // 1034
	dm1036 decModeID = iota // 1036
	dm1039 decModeID = iota // 1039
	dm1045 decModeID = iota // 1045
	dm1047 decModeID = iota // 1047
	dm1048 decModeID = iota // 1048
	dm1049 decModeID = iota // 1049
	dm2004 decModeID = iota // 2004
	dm2026 decModeID = iota // 2026
	dm2027 decModeID = iota // 2027
	decModeCount
)

// decModeValues lists supported DEC modes in decModeID order.
var decModeValues = [...]int{
	1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 25, 40, 45, 47, 66, 69,
	1000, 1002, 1003, 1004, 1005, 1006, 1007, 1008, 1015, 1016,
	1034, 1036, 1039, 1045, 1047, 1048, 1049, 2004, 2026, 2027,
}

// decModeLookup maps a mode number to its decModeID plus one, or zero when
// unsupported.
var decModeLookup = func() [2028]uint8 {
	var table [2028]uint8
	for i, mode := range decModeValues {
		table[mode] = uint8(i) + 1
	}
	return table
}()

func decModeIndex(mode int) (decModeID, bool) {
	if mode < 0 || mode >= len(decModeLookup) {
		return 0, false
	}
	v := decModeLookup[mode]
	if v == 0 {
		return 0, false
	}
	return decModeID(v - 1), true
}

func (t *Terminal) decModeState(mode int) bool {
	id, ok := decModeIndex(mode)
	if !ok {
		return false
	}
	return t.decModes[id]
}

func (t *Terminal) setDECModeState(mode int, on bool) {
	id, ok := decModeIndex(mode)
	if ok {
		t.decModes[id] = on
	}
}

// decModeSupported reports whether DEC private mode is implemented.
func decModeSupported(mode int) bool {
	_, ok := decModeIndex(mode)
	return ok
}
