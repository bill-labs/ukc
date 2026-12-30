// Package ukc defines the host-neutral event language used at an application
// boundary. The numeric values intentionally match microlib's UKC codes.
//
// Bits 28 and 29 have type-dependent meanings. For a raw event bit 29 marks a
// release and bit 28 marks a virtual key. For a special event bit 29 is the
// press-only special marker and bit 28 is Shift. Decode the event type before
// interpreting either bit.
//
// CodeMask applies only to raw and special key codes. A symbol is TypeSymbol
// followed by a bare Unicode scalar; extracting it clears only TypeSymbol.
package ukc

import "unicode/utf8"

type UKC uint32

const (
	Null          UKC = 0x00000000
	TypeSymbol    UKC = 0x80000000
	TypeRaw       UKC = 0x40000000
	TypeReleased  UKC = 0x20000000
	TypeVirtual   UKC = 0x10000000
	TypeSpecial   UKC = 0x20000000
	ModShift      UKC = 0x10000000
	ModCtrl       UKC = 0x08000000
	ModAlt        UKC = 0x04000000
	ModMeta1      UKC = 0x02000000
	ModMeta2      UKC = 0x01000000
	ModCapsLock   UKC = 0x00800000
	ModNumLock    UKC = 0x00400000
	ModScrollLock UKC = 0x00200000
	Keypad        UKC = 0x00100000
	ModAltGr      UKC = 0x00080000
	CodeMask      UKC = 0x0000ffff
	CodeModMask       = CodeMask | ModShift | ModCtrl | ModAlt | ModMeta1 |
		ModMeta2 | ModCapsLock | ModNumLock | ModScrollLock | Keypad | ModAltGr
)

const (
	Key0 UKC = '0' + iota
	Key1
	Key2
	Key3
	Key4
	Key5
	Key6
	Key7
	Key8
	Key9
)
const (
	KeyA UKC = 'a' + iota
	KeyB
	KeyC
	KeyD
	KeyE
	KeyF
	KeyG
	KeyH
	KeyI
	KeyJ
	KeyK
	KeyL
	KeyM
	KeyN
	KeyO
	KeyP
	KeyQ
	KeyR
	KeyS
	KeyT
	KeyU
	KeyV
	KeyW
	KeyX
	KeyY
	KeyZ
)
const (
	KeyShiftLeft UKC = 128 + iota
	KeyShiftRight
	KeyControlLeft
	KeyControlRight
	KeyAltLeft
	KeyAltRight
	KeyCapsLock
	KeyNumLock
	KeyScrollLock
	KeyBackquote
	KeyMinus
	KeyEqual
	KeyBracketLeft
	KeyBracketRight
	KeyBackslash
	KeySemicolon
	KeyQuote
	KeyComma
	KeyPeriod
	KeySlash
	KeyBackspace
	KeyTab
	KeyClear
	KeyEnter
	KeyEscape
	KeySpace
	KeyNumpad0
	KeyNumpad1
	KeyNumpad2
	KeyNumpad3
	KeyNumpad4
	KeyNumpad5
	KeyNumpad6
	KeyNumpad7
	KeyNumpad8
	KeyNumpad9
	KeyNumpadDecimal
	KeyNumpadAdd
	KeyNumpadSubtract
	KeyNumpadMultiply
	KeyNumpadDivide
	KeyNumpadEnter
	KeyNumpadEqual
	MouseButton1
	MouseButton2
	MouseButton3
	MouseButton4
	MouseButton5
	MouseButton6
	MouseButton7
	MouseButton8
	MouseButton9
	MouseButton10
	MouseButton11
	MouseButton12
	MouseButton13
	MouseButton14
	MouseButton15
	MouseButton16
	KeySysRq
	KeyMenu
)
const (
	KeyF1 UKC = 201 + iota
	KeyF2
	KeyF3
	KeyF4
	KeyF5
	KeyF6
	KeyF7
	KeyF8
	KeyF9
	KeyF10
	KeyF11
	KeyF12
	KeyF13
	KeyF14
	KeyF15
	KeyArrowUp
	KeyArrowDown
	KeyArrowRight
	KeyArrowLeft
	KeyPageUp
	KeyPageDown
	KeyHome
	KeyEnd
	KeyInsert
	KeyDelete
	KeyPause
	KeyMetaLeft
	KeyMetaRight
	KeyMeta2Left
	KeyMeta2Right
	KeyFn
	KeySwitchDigits
	KeySwitchLanguage
	KeySwitchLetters
	KeySwitchCode
	KeyHelp
	KeyIntlBackslash // ISO key next to left Shift.
)

func Press(code UKC) UKC   { return TypeRaw | code }
func Release(code UKC) UKC { return TypeRaw | TypeReleased | code }

// Symbol constructs a character event. Invalid Unicode values produce Null.
func Symbol(r rune) UKC {
	if !utf8.ValidRune(r) {
		return Null
	}
	return TypeSymbol | UKC(r)
}

// Code returns the raw/special key code or the complete Unicode scalar of a
// symbol event. It intentionally does not apply CodeMask to symbols.
func (u UKC) Code() UKC {
	if u.IsSymbol() {
		return u &^ TypeSymbol
	}
	return u & CodeMask
}

func IsRaw(u UKC) bool       { return u&TypeSymbol == 0 && u&TypeRaw != 0 }
func (u UKC) IsRaw() bool    { return IsRaw(u) }
func (u UKC) IsSymbol() bool { return u&TypeSymbol != 0 }

func (u UKC) Rune() (rune, bool) {
	if !u.IsSymbol() {
		return 0, false
	}
	r := rune(u &^ TypeSymbol)
	return r, utf8.ValidRune(r)
}

// RawCode removes only the transport bits removed by zxinput.c. Other UKC
// type/modifier bits remain, so character events cannot become physical keys.
func (u UKC) RawCode() UKC { return u &^ (TypeRaw | TypeReleased) }
func (u UKC) Released() bool {
	return u.IsRaw() && u&TypeReleased != 0
}

// Queue is the shared fixed-size transition FIFO. It drops the oldest event on
// overflow and lets a machine consume input at its own emulated cadence.
type Queue struct {
	items [64]UKC
	head  uint8
	len   uint8
}

func (q *Queue) Push(v UKC) {
	if q.len == uint8(len(q.items)) {
		q.head = (q.head + 1) % uint8(len(q.items))
		q.len--
	}
	i := (q.head + q.len) % uint8(len(q.items))
	q.items[i] = v
	q.len++
}
func (q *Queue) Pop() (UKC, bool) {
	if q.len == 0 {
		return 0, false
	}
	v := q.items[q.head]
	q.head = (q.head + 1) % uint8(len(q.items))
	q.len--
	return v, true
}
func (q *Queue) Reset()   { q.head, q.len = 0, 0 }
func (q *Queue) Len() int { return int(q.len) }
