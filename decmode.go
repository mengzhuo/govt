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

func decModeIndex(mode int) (decModeID, bool) {
	switch mode {
	case 1:
		return dm1, true
	case 2:
		return dm2, true
	case 3:
		return dm3, true
	case 4:
		return dm4, true
	case 5:
		return dm5, true
	case 6:
		return dm6, true
	case 7:
		return dm7, true
	case 8:
		return dm8, true
	case 9:
		return dm9, true
	case 12:
		return dm12, true
	case 25:
		return dm25, true
	case 40:
		return dm40, true
	case 45:
		return dm45, true
	case 47:
		return dm47, true
	case 66:
		return dm66, true
	case 69:
		return dm69, true
	case 1000:
		return dm1000, true
	case 1002:
		return dm1002, true
	case 1003:
		return dm1003, true
	case 1004:
		return dm1004, true
	case 1005:
		return dm1005, true
	case 1006:
		return dm1006, true
	case 1007:
		return dm1007, true
	case 1008:
		return dm1008, true
	case 1015:
		return dm1015, true
	case 1016:
		return dm1016, true
	case 1034:
		return dm1034, true
	case 1036:
		return dm1036, true
	case 1039:
		return dm1039, true
	case 1045:
		return dm1045, true
	case 1047:
		return dm1047, true
	case 1048:
		return dm1048, true
	case 1049:
		return dm1049, true
	case 2004:
		return dm2004, true
	case 2026:
		return dm2026, true
	case 2027:
		return dm2027, true
	}
	return 0, false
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
