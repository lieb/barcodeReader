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

// These need to be static so we can handle a string of modified keys
var (
	lshift, rshift bool
	capslk, numlk  bool
	lalt, ralt     bool
	lctrl, rctrl   bool
	lmeta, rmeta   bool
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
		if !capslk {
			capslk = true
		} else {
			capslk = false
		}
	case evdev.KEY_NUMLOCK:
		if !numlk {
			numlk = true
		} else {
			numlk = false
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

// KeyState
var keys = make(map[evdev.EvCode]int)

// GetChar read enough events to produce a keyboard char
// This emulates a US-ASCII keyboard (more or less). It does not implement the full 108 key+ layout
// and some keys will report an error in the log. The primary reason for the range it has is to handle
// some 2D (QR) codes that may have a fuller alphabet than your typical 1D barcode like a UPC.
// The emulation also does not handle "N key rollover" which would be more appropriate for an actual keyboard.
func (s *Scanner) GetChar() (string, error) {
	var (
		err error
		ch  string
		e   *evdev.InputEvent
		k   KeyEntry
		ok  bool
	)

	s.log.Trace("Entering GetChar")
loop:
	for {
		select {
		case <-s.ctx.Done():
			s.log.Trace("GetChar done")
			return "", err
		default:
			if e, err = s.in.ReadOne(); err != nil {
				// The error is [io.EOF] only if no bytes were read.
				// If an [io.EOF] happens after reading some but not all the bytes,
				// Read returns [io.ErrUnexpectedEOF].
				return "", fmt.Errorf("Input event read error: %s", err)
			} else {
				s.log.Trace("Read event %s, %s", e.TypeName(), e.CodeName())
			}
			switch e.Type {
			case evdev.EV_MSC:
				if e.Code == evdev.MSC_SCAN {
					s.log.Trace("Got EV_MSC+MSC_SCAN")
				} else {
					s.log.Trace("Expected EV_MSC type and MSC_SCAN code, got %s and %s",
						e.TypeName(), e.CodeName())
				}
			case evdev.EV_SYN:
				if e.Code == evdev.SYN_REPORT {
					s.log.Trace("Got EV_SYN with SYN_REPORT")
				} else {
					s.log.Trace("Strange EV_SYN code: %s", evdev.CodeName(e.Type, e.Code))
				}
			case evdev.EV_KEY:
				if k, ok = KeyMap[e.Code]; !ok {
					s.log.Trace("Unknown rendering for key: %s",
						evdev.CodeName(e.Type, e.Code))
				} else {
					switch e.Value {
					case press:
						if keys[e.Code] == 0 { // this must be the first one...GetChar
							keys[e.Code] = 1
							if k.modifier {
								s.log.Trace("ModifierPress: %s",
									evdev.CodeName(e.Type, e.Code))
								s.ModifierPress(e)
							}
						} else {
							keys[e.Code] = keys[e.Code] + 1 // ignore all the repeats of this key
						}
					case release:
						if k.modifier {
							s.log.Trace("ModifierRelease: %s",
								evdev.CodeName(e.Type, e.Code))
							s.ModifierRelease(e)
						} else {

							s.log.Trace("Printable %s, lctrl=%t rctrl=%t lshift=%t rshift=%t lalt=%t ralt=%t lmeta=%t rmeta=%t capslk=%t numlk=%t",
								evdev.CodeName(e.Type, e.Code),
								lctrl, rctrl, lshift, rshift, lalt, ralt,
								lmeta, rmeta, capslk, numlk)
							if s.lctrl || s.rctrl {
								ch = k.ctrl
							} else if s.lshift || s.rshift || s.capslk {
								ch = k.shift
							} else if s.lalt || s.ralt {
								ch = k.altgr
							} else if s.lmeta || s.rmeta {
								ch = k.shift
							} else {
								ch = k.plain
							}
							if len(ch) > 0 { // just skip an empty rendering.
								s.log.Trace("GetChar returning [%s]", ch)
								break loop
							}
						}
						keys[e.Code] = 0 // mark the key as done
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
