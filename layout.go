package ukc

import (
	"encoding/binary"
	"errors"
)

const (
	LayoutVersion  = 4
	LayoutKeyCount = 47
	LayoutPlanes   = 8
	layoutHeader   = 8
)

var (
	ErrLayoutTag    = errors.New("ukc: empty or reserved layout tag")
	ErrLayoutFormat = errors.New("ukc: invalid ZKBL layout")
)

// Layout is one immutable BMP national keyboard table loaded from a ZKBL v4
// blob. Each physical graphic key has the eight (AltGr, CapsLock, Shift)
// combinations defined by microlib. ZKBL remains u16 by design.
type Layout struct {
	tag   string
	table [LayoutKeyCount][LayoutPlanes]uint16
}

func ParseLayout(tag string, blob []byte) (Layout, error) {
	var layout Layout
	if tag == "" || tag == "en" {
		return layout, ErrLayoutTag
	}
	if len(blob) < layoutHeader+LayoutKeyCount*LayoutPlanes*2 ||
		string(blob[:4]) != "ZKBL" ||
		binary.LittleEndian.Uint16(blob[4:6]) != LayoutVersion ||
		binary.LittleEndian.Uint16(blob[6:8]) < LayoutKeyCount {
		return layout, ErrLayoutFormat
	}
	layout.tag = tag
	for key := range layout.table {
		for plane := range layout.table[key] {
			offset := layoutHeader + (key*LayoutPlanes+plane)*2
			layout.table[key][plane] = binary.LittleEndian.Uint16(blob[offset : offset+2])
		}
	}
	return layout, nil
}

func (l Layout) Tag() string { return l.tag }

func layoutKeyIndex(code UKC) int {
	switch {
	case code >= Key0 && code <= Key9:
		return int(code - Key0)
	case code >= KeyA && code <= KeyZ:
		return 10 + int(code-KeyA)
	case code >= KeyBackquote && code <= KeySlash:
		return 36 + int(code-KeyBackquote)
	default:
		return -1
	}
}

func (l Layout) translate(code, flags UKC) UKC {
	key := layoutKeyIndex(code)
	if key < 0 {
		return 0
	}
	plane := 0
	if flags&ModShift != 0 {
		plane |= 1
	}
	if flags&ModCapsLock != 0 {
		plane |= 2
	}
	if flags&ModAltGr != 0 {
		plane |= 4
	}
	return UKC(l.table[key][plane])
}
