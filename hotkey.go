package ukc

import (
	"errors"
	"strings"
)

var ErrHotkey = errors.New("ukc: invalid hotkey")

const HotkeyModifiers = ModCtrl | ModAlt | ModAltGr | ModMeta1 | ModMeta2 | ModShift

// Hotkey is Microlib's canonical modifier set plus at most one ordinary key.
// A zero Key denotes a modifier-only chord such as ctrl+shift.
type Hotkey struct {
	Modifiers UKC
	Key       UKC
}

var namedKeys = [...]struct {
	code UKC
	name string
}{
	{KeyShiftLeft, "lshift"}, {KeyShiftRight, "rshift"},
	{KeyControlLeft, "lctrl"}, {KeyControlRight, "rctrl"},
	{KeyAltLeft, "lalt"}, {KeyAltRight, "ralt"},
	{KeyMetaLeft, "lmeta1"}, {KeyMetaRight, "rmeta1"},
	{KeyMeta2Left, "lmeta2"}, {KeyMeta2Right, "rmeta2"},
	{KeyCapsLock, "capslock"}, {KeyNumLock, "numlock"}, {KeyScrollLock, "scrolllock"},
	{KeyBackquote, "backquote"}, {KeyMinus, "minus"}, {KeyEqual, "equals"},
	{KeyBracketLeft, "leftbrace"}, {KeyBracketRight, "rightbrace"},
	{KeyBackslash, "backslash"}, {KeySemicolon, "semicolon"}, {KeyQuote, "quote"},
	{KeyComma, "comma"}, {KeyPeriod, "point"}, {KeySlash, "slash"},
	{KeyBackspace, "backspace"}, {KeyTab, "tab"}, {KeyClear, "clear"},
	{KeyEnter, "enter"}, {KeyEscape, "escape"}, {KeySpace, "space"},
	{KeyNumpad0, "pad0"}, {KeyNumpad1, "pad1"}, {KeyNumpad2, "pad2"},
	{KeyNumpad3, "pad3"}, {KeyNumpad4, "pad4"}, {KeyNumpad5, "pad5"},
	{KeyNumpad6, "pad6"}, {KeyNumpad7, "pad7"}, {KeyNumpad8, "pad8"},
	{KeyNumpad9, "pad9"}, {KeyNumpadDecimal, "padpoint"},
	{KeyNumpadAdd, "padplus"}, {KeyNumpadSubtract, "padminus"},
	{KeyNumpadMultiply, "padasterisk"}, {KeyNumpadDivide, "padslash"},
	{KeyNumpadEnter, "padenter"}, {KeyNumpadEqual, "padequals"},
	{KeySysRq, "sysrq"}, {KeyMenu, "menu"},
	{KeyF1, "f1"}, {KeyF2, "f2"}, {KeyF3, "f3"}, {KeyF4, "f4"}, {KeyF5, "f5"},
	{KeyF6, "f6"}, {KeyF7, "f7"}, {KeyF8, "f8"}, {KeyF9, "f9"}, {KeyF10, "f10"},
	{KeyF11, "f11"}, {KeyF12, "f12"}, {KeyF13, "f13"}, {KeyF14, "f14"}, {KeyF15, "f15"},
	{KeyArrowUp, "up"}, {KeyArrowDown, "down"}, {KeyArrowRight, "right"},
	{KeyArrowLeft, "left"}, {KeyPageUp, "pageup"}, {KeyPageDown, "pagedown"},
	{KeyHome, "home"}, {KeyEnd, "end"}, {KeyInsert, "insert"}, {KeyDelete, "delete"},
	{KeyPause, "pause"}, {KeyHelp, "help"},
}

var namedModifiers = [...]struct {
	bit  UKC
	name string
}{
	{ModCtrl, "ctrl"}, {ModAlt, "alt"}, {ModAltGr, "altgr"},
	{ModMeta1, "meta1"}, {ModMeta2, "meta2"}, {ModShift, "shift"},
}

// KeyFromName implements Microlib's UKC name table. Names are ASCII
// case-insensitive; letters and digits name themselves.
func KeyFromName(name string) (UKC, bool) {
	name = strings.ToLower(name)
	if len(name) == 1 && (name[0] >= 'a' && name[0] <= 'z' || name[0] >= '0' && name[0] <= '9') {
		return UKC(name[0]), true
	}
	for _, named := range namedKeys {
		if name == named.name {
			return named.code, true
		}
	}
	return Null, false
}

func KeyName(code UKC) (string, bool) {
	if code >= KeyA && code <= KeyZ || code >= Key0 && code <= Key9 {
		return string(rune(code)), true
	}
	for _, named := range namedKeys {
		if code == named.code {
			return named.name, true
		}
	}
	return "", false
}

// ParseHotkey accepts the same grammar as Microlib: whitespace around each
// plus-separated component is ignored, modifiers may occur in any order, and
// at most one named key may be present.
func ParseHotkey(text string) (Hotkey, error) {
	var hotkey Hotkey
	parts := strings.Split(text, "+")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return Hotkey{}, ErrHotkey
		}
		lower := strings.ToLower(part)
		modifier := UKC(0)
		for _, named := range namedModifiers {
			if lower == named.name {
				modifier = named.bit
				break
			}
		}
		if modifier != 0 {
			if hotkey.Modifiers&modifier != 0 {
				return Hotkey{}, ErrHotkey
			}
			hotkey.Modifiers |= modifier
			continue
		}
		if hotkey.Key != Null {
			return Hotkey{}, ErrHotkey
		}
		key, ok := KeyFromName(lower)
		if !ok {
			return Hotkey{}, ErrHotkey
		}
		hotkey.Key = key
	}
	if hotkey.Modifiers == 0 && hotkey.Key == Null {
		return Hotkey{}, ErrHotkey
	}
	return hotkey, nil
}

// String returns Microlib's stable canonical spelling.
func (h Hotkey) String() string {
	if h.Modifiers&^HotkeyModifiers != 0 || h.Modifiers == 0 && h.Key == Null {
		return ""
	}
	parts := make([]string, 0, len(namedModifiers)+1)
	for _, named := range namedModifiers {
		if h.Modifiers&named.bit != 0 {
			parts = append(parts, named.name)
		}
	}
	if h.Key != Null {
		name, ok := KeyName(h.Key)
		if !ok {
			return ""
		}
		parts = append(parts, name)
	}
	return strings.Join(parts, "+")
}
