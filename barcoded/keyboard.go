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
package main

import (
	"context"
	"fmt"

	"github.com/holoplot/go-evdev"
)

// EV_KEY values
const (
	press   = 1 // keypress down
	release = 0 // keypress up
	repeat  = 2 // key held down (for repeat...)
)

/*
 // Synchronization events.
const (
	SYN_REPORT    = 0
	SYN_CONFIG    = 1
	SYN_MT_REPORT = 2
	SYN_DROPPED   = 3
	SYN_MAX       = 0xf
	SYN_CNT       = (SYN_MAX + 1)
)
// Misc events
const (
	MSC_SERIAL    = 0x00
	MSC_PULSELED  = 0x01
	MSC_GESTURE   = 0x02
	MSC_RAW       = 0x03
	MSC_SCAN      = 0x04
	MSC_TIMESTAMP = 0x05
	MSC_MAX       = 0x07
	MSC_CNT       = (MSC_MAX + 1)
)
* */

// These need to be static so we can handle a string of modified keys
var (
	lshift, rshift bool
	capslk, numlk  bool
	lalt, ralt     bool
	lctrl, rctrl   bool
	lmeta, rmeta   bool
)

// ModifierPress
func ModifierPress(e *evdev.InputEvent) {
	switch e.Code {
	case evdev.KEY_LEFTCTRL:
		lctrl = true
	case evdev.KEY_RIGHTCTRL:
		rctrl = true
	case evdev.KEY_LEFTSHIFT:
		lshift = true
	case evdev.KEY_RIGHTSHIFT:
		rshift = true
	case evdev.KEY_LEFTALT:
		lalt = true
	case evdev.KEY_RIGHTALT:
		ralt = true
	case evdev.KEY_LEFTMETA:
		lmeta = true
	case evdev.KEY_RIGHTMETA:
		rmeta = true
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
func ModifierRelease(e *evdev.InputEvent) {
	switch e.Code {
	case evdev.KEY_LEFTCTRL:
		lctrl = false
	case evdev.KEY_RIGHTCTRL:
		rctrl = false
	case evdev.KEY_LEFTSHIFT:
		lshift = false
	case evdev.KEY_RIGHTSHIFT:
		rshift = false
	case evdev.KEY_LEFTALT:
		lalt = false
	case evdev.KEY_RIGHTALT:
		ralt = false
	case evdev.KEY_LEFTMETA:
		lmeta = false
	case evdev.KEY_RIGHTMETA:
		rmeta = false
		// release on KEY_CAPSLOCK and KEY_NUMLOCK is a NOOP
	}
}

// KeyState
var keys = make(map[evdev.EvCode]int)

// EventsToChar read enough events to produce a keyboard char
// This emulates a US-ASCII keyboard (more or less). It does not implement the full 108 key+ layout
// and some keys will cause an error in the log. The primary reason for the range it has is to handle
// some 2D (QR) codes that may have a fuller alphabet than your typical 1D barcode like a UPC.EventsToChar
// the emulation also does not handle "N key rollover" which would be more appropriate for an actual keyboard.
func EventsToChar(ctx context.Context, in *evdev.InputDevice) (string, error) {
	var (
		err error
		ch  string
		e   *evdev.InputEvent
		k   KeyEntry
		ok  bool
	)

	ScanLog.Trace("Entering EventsToChar")
loop:
	for {
		select {
		case <-ctx.Done():
			ScanLog.Trace("EventsToChar done")
			return "", err
		default:
			if e, err = in.ReadOne(); err != nil { // get a EV_MSC with MSC_SCAN
				return "", fmt.Errorf("Input event read error: %s", err)
			} else {
				ScanLog.Trace("Read event %s, %s", e.TypeName(), e.CodeName())
			}
			switch e.Type {
			case evdev.EV_MSC:
				if e.Code == evdev.MSC_SCAN {
					ScanLog.Trace("Got EV_MSC+MSC_SCAN")
				} else {
					ScanLog.Trace("Expected EV_MSC type and MSC_SCAN code, got %s and %s",
						e.TypeName(), e.CodeName())
				}
			case evdev.EV_SYN:
				if e.Code == evdev.SYN_REPORT {
					ScanLog.Trace("Got EV_SYN with SYN_REPORT")
				} else {
					ScanLog.Trace("Strange EV_SYN code: %s", evdev.CodeName(e.Type, e.Code))
				}
			case evdev.EV_KEY:
				if k, ok = KeyMap[e.Code]; !ok {
					ScanLog.Trace("Unknown rendering for key: %s",
						evdev.CodeName(e.Type, e.Code))
				} else {
					switch e.Value {
					case press:
						if keys[e.Code] == 0 { // this must be the first one...EventsToChar
							keys[e.Code] = 1
							if k.modifier {
								ScanLog.Trace("ModifierPress: %s",
									evdev.CodeName(e.Type, e.Code))
								ModifierPress(e)
							}
						} else {
							keys[e.Code] = keys[e.Code] + 1 // ignore all the repeats of this key
						}
					case release:
						if k.modifier {
							ScanLog.Trace("ModifierRelease: %s",
								evdev.CodeName(e.Type, e.Code))
							ModifierRelease(e)
						} else {

							ScanLog.Trace("Printable %s, lctrl=%t rctrl=%t lshift=%t rshift=%t lalt=%t ralt=%t lmeta=%t rmeta=%t capslk=%t numlk=%t",
								evdev.CodeName(e.Type, e.Code),
								lctrl, rctrl, lshift, rshift, lalt, ralt,
								lmeta, rmeta, capslk, numlk)
							if lctrl || rctrl {
								ch = k.ctrl
							} else if lshift || rshift || capslk {
								ch = k.shift
							} else if lalt || ralt {
								ch = k.altgr
							} else if lmeta || rmeta {
								ch = k.shift
							} else {
								ch = k.plain
							}
							if len(ch) > 0 { // just skip an empty rendering.
								ScanLog.Trace("EventToChar returning [%s]", ch)
								break loop
							}
						}
						keys[e.Code] = 0 // mark the key as done
					case repeat:
						ScanLog.Trace("Repeated key %s", evdev.CodeName(e.Type, e.Code))
					default:
						ScanLog.Trace("Key %s: unexpected value %d",
							evdev.CodeName(e.Type, e.Code), int(e.Value))
					}
				}
			default:
				ScanLog.Trace("Unexpected event: %s, %s - skipped", e.TypeName(), e.CodeName())
			}
		}
	}
	ScanLog.Trace("Exiting EventsToChar")
	return ch, err
}
