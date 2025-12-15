/*
Copyright © 2025 Jim Lieb <lieb@sea-troll.net>

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program. If not, see <http://www.gnu.org/licenses/>.
*/
package scanner

import (
	"fmt"

	"github.com/holoplot/go-evdev"
)

// EV_KEY values
const (
	press   = 1 // keypress down
	release = 0 // keypress up
	repeat  = 2 // key held down (for repeat...)
)

// ModifierPress
func (s *Scanner) ModifierPress(e *evdev.InputEvent) {
	switch e.Code {
	case evdev.KEY_LEFTCTRL:
		s.lctrl = true
	case evdev.KEY_RIGHTCTRL:
		s.rctrl = true
	case evdev.KEY_LEFTSHIFT:
		s.lshift = true
	case evdev.KEY_RIGHTSHIFT:
		s.rshift = true
	case evdev.KEY_LEFTALT:
		s.lalt = true
	case evdev.KEY_RIGHTALT:
		s.ralt = true
	case evdev.KEY_LEFTMETA:
		s.lmeta = true
	case evdev.KEY_RIGHTMETA:
		s.rmeta = true
	case evdev.KEY_CAPSLOCK:
		if !s.capslk {
			s.capslk = true
		} else {
			s.capslk = false
		}
	case evdev.KEY_NUMLOCK:
		if !s.numlk {
			s.numlk = true
		} else {
			s.numlk = false
		}
	}
}

// ModifierRelease
func (s *Scanner) ModifierRelease(e *evdev.InputEvent) {
	switch e.Code {
	case evdev.KEY_LEFTCTRL:
		s.lctrl = false
	case evdev.KEY_RIGHTCTRL:
		s.rctrl = false
	case evdev.KEY_LEFTSHIFT:
		s.lshift = false
	case evdev.KEY_RIGHTSHIFT:
		s.rshift = false
	case evdev.KEY_LEFTALT:
		s.lalt = false
	case evdev.KEY_RIGHTALT:
		s.ralt = false
	case evdev.KEY_LEFTMETA:
		s.lmeta = false
	case evdev.KEY_RIGHTMETA:
		s.rmeta = false
		// release on KEY_CAPSLOCK and KEY_NUMLOCK is a NOOP
	}
}

// GetMods get the current modifiers KeyState
func (s *Scanner) GetMods() int {
	var (
		mods int
	)

	if s.lshift || s.rshift {
		mods |= Shift
	}
	if s.lctrl || s.rctrl {
		mods |= Ctrl
	}
	if s.lalt || s.ralt {
		mods |= Alt
	}
	if s.lmeta || s.rmeta {
		mods |= Meta
	}
	if s.capslk || s.numlk {
		mods |= Shift
	}
	return mods
}

// GetChar read enough events to produce a keyboard char
// This emulates a US-ASCII keyboard (more or less). It does not implement the full 108 key+ layout
// and some keys will report an error in the log. The primary reason for the range it has is to handle
// some 2D (QR) codes that may have a fuller alphabet than your typical 1D barcode like a UPC.
// The emulation also does not handle "N key rollover" which would be more appropriate for an actual keyboard.
func (s *Scanner) GetChar() (string, error) {
	var (
		err  error
		ch   string
		mods int
		e    *evdev.InputEvent
		k    KeyEntry
		ok   bool
	)

	s.log.Trace("Entering GetChar")
loop:
	for {
		select {
		case <-s.ctx.Done():
			return "", fmt.Errorf("GetChar context exit")
		default:
			if e, err = s.in.ReadOne(); err != nil {
				// The error is [io.EOF] only if no bytes were read.
				// If an [io.EOF] happens after reading some but not all the bytes,
				// Read returns [io.ErrUnexpectedEOF].
				return "", err
			} else {
				s.log.Trace("Read event %s, %s", e.TypeName(), e.CodeName())
			}
			switch e.Type {
			case evdev.EV_MSC:
				if e.Code != evdev.MSC_SCAN {
					s.log.Trace("Expected EV_MSC type and MSC_SCAN code, got %s and %s",
						e.TypeName(), e.CodeName())
				}
			case evdev.EV_SYN:
				if e.Code != evdev.SYN_REPORT {
					s.log.Trace("Strange EV_SYN code: %s", evdev.CodeName(e.Type, e.Code))
				}
			case evdev.EV_KEY:
				if k, ok = KeyMap[e.Code]; !ok {
					s.log.Trace("Unknown rendering for key: %s",
						evdev.CodeName(e.Type, e.Code))
				} else {
					switch e.Value {
					case press:
						if k.modifier {
							s.log.Trace("ModifierPress: %s",
								evdev.CodeName(e.Type, e.Code))
							s.ModifierPress(e)
						} else { // capture the char on press, return on releaee
							ch, ok = k.chars[s.GetMods()]
							if ok {
								s.log.Trace("Printable %s as [%s], mods %x",
									evdev.CodeName(e.Type, e.Code), ch, mods)
							} else {
								s.log.Trace("Not printable %s",
									evdev.CodeName(e.Type, e.Code))
							}
						}
					case release:
						if k.modifier {
							s.log.Trace("ModifierRelease: %s",
								evdev.CodeName(e.Type, e.Code))
							s.ModifierRelease(e)
						} else if len(ch) > 0 { // just skip an empty rendering.
							s.log.Trace("GetChar returning [%s]", ch)
							break loop
						} // else loop back for a good one
					case repeat:
						s.log.Trace("Repeated key %s", evdev.CodeName(e.Type, e.Code))
					default:
						s.log.Trace("Key %s: unexpected value %d",
							evdev.CodeName(e.Type, e.Code), int(e.Value))
					}
				}
			default:
				s.log.Trace("Unexpected event: %s, %s - skipped", e.TypeName(), e.CodeName())
			}
		}
	}
	s.log.Trace("Exiting GetChar")
	return ch, err
}
