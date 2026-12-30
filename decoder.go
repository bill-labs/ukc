package ukc

type Mode uint8

const (
	ModeRaw Mode = iota
	ModeSpecial
	ModeCharacter
	ModeVM
)

var switchers = [...]UKC{
	KeyShiftLeft, KeyShiftRight,
	KeyControlLeft, KeyControlRight,
	KeyAltLeft, KeyAltRight,
	KeyMetaLeft, KeyMetaRight,
	KeyMeta2Left, KeyMeta2Right,
}

var digitShift = [...]byte{')', '!', '@', '#', '$', '%', '^', '&', '*', '('}
var symbols = [...]byte{'`', '-', '=', '[', ']', '\\', ';', '\'', ',', '.', '/', 8, 9, 12, 13, 27, ' '}
var symbolsShift = [...]byte{'~', '_', '+', '{', '}', '|', ':', '"', '<', '>', '?', 8, 9, 12, 13, 27, ' '}
var keypadChars = [...]byte{'.', '+', '-', '*', '/', 13, '='}
var keypadSpecial = [...]UKC{
	KeyInsert, KeyEnd, KeyArrowDown, KeyPageDown,
	KeyArrowLeft, Null, KeyArrowRight, KeyHome,
	KeyArrowUp, KeyPageUp, KeyDelete,
}

// Decoder is the stateful Raw -> Special -> Character half of the UKC
// protocol. It owns modifier locks and national layout selection, but no input
// queue or machine-specific key interpretation.
type Decoder struct {
	mode         Mode
	modState     UKC
	modState2    uint16
	layouts      []Layout
	activeLayout int
	lastNational int
	holdSaved    int
}

func NewDecoder(layouts ...Layout) *Decoder {
	return &Decoder{mode: ModeVM, layouts: append([]Layout(nil), layouts...), holdSaved: -1}
}

func (d *Decoder) Mode() Mode { return d.mode }

func (d *Decoder) SetMode(mode Mode) Mode {
	old := d.mode
	if mode == old {
		return mode
	}
	if mode <= ModeVM {
		d.mode = mode
	}
	d.Reset()
	return old
}

// Reset clears decode latches while preserving the locked layout. A
// momentary layout hold cannot outlive the modifier state that sustained it.
func (d *Decoder) Reset() {
	d.modState, d.modState2 = 0, 0
	d.UnholdLayout()
}

func (d *Decoder) Decode(event UKC) UKC {
	switch d.mode {
	case ModeSpecial:
		return d.ToSpecial(event)
	case ModeCharacter:
		return d.ToCharacter(event)
	default:
		return event
	}
}

func (d *Decoder) ToSpecial(event UKC) UKC {
	if !event.IsRaw() {
		return event
	}
	flags := event &^ CodeMask
	code := event & CodeMask
	codeWithMods := event & CodeModMask
	for i, key := range switchers {
		if code != key {
			continue
		}
		mask := uint16(1 << i)
		d.modState2 &^= mask
		if flags&TypeReleased == 0 {
			d.modState2 |= mask
		}
		pairs, modifier := d.modState2, ModShift
		for pair := 0; pair < len(switchers)/2; pair++ {
			if pairs&3 != 0 {
				d.modState |= modifier
			} else {
				d.modState &^= modifier
			}
			modifier >>= 1
			pairs >>= 2
		}
		if d.modState2&(1<<5) != 0 {
			d.modState |= ModAltGr
		} else {
			d.modState &^= ModAltGr
		}
		if d.modState2&(1<<4) != 0 {
			d.modState |= ModAlt
		} else {
			d.modState &^= ModAlt
		}
		break
	}
	if flags&TypeReleased == 0 {
		switch code {
		case KeyCapsLock:
			d.modState ^= ModCapsLock
		case KeyNumLock:
			d.modState ^= ModNumLock
		case KeyScrollLock:
			d.modState ^= ModScrollLock
		}
	}
	if flags&TypeReleased != 0 {
		return Null
	}
	return codeWithMods | TypeSpecial | d.modState
}

func (d *Decoder) ToCharacter(event UKC) UKC {
	if event.IsRaw() {
		event = d.ToSpecial(event)
		if event == Null {
			return Null
		}
	}
	if event&TypeSpecial == 0 {
		return event
	}
	if event&(ModAlt|ModMeta1|ModMeta2) != 0 {
		return event
	}
	if symbol := d.symbol(event); symbol != Null {
		return symbol
	}
	return event
}

func (d *Decoder) symbol(event UKC) UKC {
	code := event & CodeMask
	if national := d.translateNational(code, event&^CodeMask); national != Null {
		return Symbol(rune(national))
	}
	switch {
	case code >= Key0 && code <= Key9:
		if event&ModShift != 0 {
			code = UKC(digitShift[code-Key0])
		}
	case code >= KeyA && code <= KeyZ:
		upper := event&ModCapsLock != 0
		if event&ModShift != 0 {
			upper = !upper
		}
		if upper {
			code -= 'a' - 'A'
		}
	case code >= KeyBackquote && code <= KeySpace:
		if event&ModShift != 0 {
			code = UKC(symbolsShift[code-KeyBackquote])
		} else {
			code = UKC(symbols[code-KeyBackquote])
		}
	case code >= KeyNumpad0 && code <= KeyNumpadEqual:
		if event&ModNumLock != 0 {
			if code <= KeyNumpad9 {
				code = '0' + code - KeyNumpad0
			} else {
				code = UKC(keypadChars[code-KeyNumpadDecimal])
			}
		} else if code <= KeyNumpadDecimal {
			code = keypadSpecial[code-KeyNumpad0]
			if code == Null {
				return Null
			}
			return (event &^ CodeMask) | Keypad | code
		} else {
			code = UKC(keypadChars[code-KeyNumpadDecimal])
		}
	default:
		return Null
	}
	return Symbol(rune(code))
}

func (d *Decoder) translateNational(code, flags UKC) UKC {
	if d.activeLayout == 0 {
		return Null
	}
	return d.layouts[d.activeLayout-1].translate(code, flags)
}

func (d *Decoder) ActiveLayout() int { return d.activeLayout }
func (d *Decoder) LayoutCount() int  { return len(d.layouts) + 1 }

func (d *Decoder) LayoutIndex(tag string) int {
	if tag == "en" {
		return 0
	}
	for i := range d.layouts {
		if d.layouts[i].tag == tag {
			return i + 1
		}
	}
	return -1
}

func (d *Decoder) LayoutTag(index int) string {
	if index == 0 {
		return "en"
	}
	if index > 0 && index <= len(d.layouts) {
		return d.layouts[index-1].tag
	}
	return ""
}

func (d *Decoder) LockLayout(index int) int {
	if index < 0 || index > len(d.layouts) {
		return d.activeLayout
	}
	d.activeLayout = index
	if index != 0 {
		d.lastNational = index
	}
	d.holdSaved = -1
	return d.activeLayout
}

func (d *Decoder) ToggleLayout() int {
	if d.activeLayout != 0 {
		return d.LockLayout(0)
	}
	if d.lastNational == 0 && len(d.layouts) != 0 {
		d.lastNational = 1
	}
	if d.lastNational == 0 {
		return d.activeLayout
	}
	return d.LockLayout(d.lastNational)
}

func (d *Decoder) HoldLayout(index int) int {
	if index < 0 || index > len(d.layouts) {
		return d.activeLayout
	}
	if d.holdSaved < 0 {
		d.holdSaved = d.activeLayout
	}
	d.activeLayout = index
	return d.activeLayout
}

func (d *Decoder) UnholdLayout() int {
	if d.holdSaved >= 0 {
		d.activeLayout = d.holdSaved
		d.holdSaved = -1
	}
	return d.activeLayout
}
