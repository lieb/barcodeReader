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
	"fmt"

	"github.com/holoplot/go-evdev"
)

const (
	press   = 1 // keypress down
	release = 0 // keypress up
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

type KeyEvent struct {
	Seq   int32        // a sequence event? from the EV_MSC
	Type  evdev.EvType // the EV_KEY or EV_SYN. the EV_MSC got combined...Type
	Code  evdev.EvCode // the code from the EV_KEY
	State int32        // key pressed == 1, key released = 0
}

// eventToKey Convert the EV_MSC+MSC_SCAN and following EV_KEY events into a combined eventToKey
// swallow the EV_SYN event (for now)
func eventToKey(in *evdev.InputDevice) (*KeyEvent, error) {
	var (
		e   *evdev.InputEvent
		ke  *KeyEvent
		seq int32
		err error
	)

	if e, err = in.ReadOne(); err != nil { // get a EV_MSC with MSC_SCAN
		return nil, fmt.Errorf("First event read error: %s", err)
	}
	switch e.Type {
	case evdev.EV_MSC:
		if e.Code != evdev.MSC_SCAN {
			return nil, fmt.Errorf("Expected EV_MSC type and MSC_SCAN code, got %s and %s",
				e.TypeName(), e.CodeName())
		}
		seq = e.Value
		ScanLog.Trace("In EV_MSC+MSC_SCAN. looking for an EV_KEY")
		if e, err = in.ReadOne(); err != nil { // get an EV_KEY
			err = fmt.Errorf("Error while reading next after EV_MSC: %s", err)
			break
		}
		if e.Type == evdev.EV_KEY {
			ke = &KeyEvent{
				Type:  e.Type,
				Seq:   seq,
				Code:  e.Code,
				State: e.Value,
			}
			return ke, nil
		} else {
			err = fmt.Errorf("Expected EV_KEY event, got %s, %s",
				e.TypeName(), e.CodeName())
			break
		}

	case evdev.EV_SYN:
		ScanLog.Trace("in EV_SCN")
		ke = &KeyEvent{
			Type: e.Type,
			Code: e.Code,
		}
	default:
		err = fmt.Errorf("Unexpected event: %s, %s", e.TypeName(), e.CodeName())

	}
	return ke, err
}

// These need to be static so we can handle a string of modified keys
var (
	lshift, rshift bool
	capslk         bool
	lalt, ralt     bool
	lctrl, rctrl   bool
	lmeta, rmeta   bool
)

// EventsToChar read enough events to produce a keyboard char
// This emulates a US-ASCII keyboard (more or less). It does not implement the full 108 key+ layout
// and some keys will cause an error in the log. The primary reason for the range it has is to handle
// some 2D (QR) codes that may have a fuller alphabet than your typical 1D barcode like a UPC.EventsToChar
// the emulation also does not handle "N key rollover" which would be more appropriate for an actual keyboard.
func EventsToChar(in *evdev.InputDevice) (string, error) {
	var (
		err error
		ch  string
		ke  *KeyEvent
		k   KeyEntry
		ok  bool
	)
loop:
	for {
		if ke, err = eventToKey(in); err != nil {
			return "", err
		}
		switch ke.Type {
		case evdev.EV_KEY:
			if k, ok = KeyMap[ke.Code]; !ok {
				return "", fmt.Errorf("Unknown rendering for key: %s", evdev.CodeName(ke.Type, ke.Code))
			}
			if k.modifier {
				ScanLog.Trace("Modifier: %s", evdev.CodeName(ke.Type, ke.Code))
				switch ke.Code {
				case evdev.KEY_LEFTCTRL:
					if ke.State == press {
						lctrl = true
					} else {
						lctrl = false
					}
				case evdev.KEY_RIGHTCTRL:
					if ke.State == press {
						rctrl = true
					} else {
						rctrl = false
					}
				case evdev.KEY_LEFTSHIFT:
					if ke.State == press {
						lshift = true
					} else {
						lshift = false
					}
				case evdev.KEY_RIGHTSHIFT:
					if ke.State == press {
						rshift = true
					} else {
						rshift = false
					}
				case evdev.KEY_LEFTALT:
					if ke.State == press {
						lalt = true
					} else {
						lalt = false
					}
				case evdev.KEY_RIGHTALT:
					if ke.State == press {
						ralt = true
					} else {
						ralt = false
					}
				case evdev.KEY_LEFTMETA:
					if ke.State == press {
						lmeta = true
					} else {
						lmeta = false
					}
				case evdev.KEY_RIGHTMETA:
					if ke.State == press {
						rmeta = true
					} else {
						rmeta = false
					}
				case evdev.KEY_CAPSLOCK:
					if ke.State == press {
						capslk = true
					} else {
						capslk = false
					}
				}
				continue loop // modifiers just set state
			} else { // an actual char save it for the release event
				ScanLog.Trace("Printable %s, lctrl=%t rctrl=%t lshift=%t rshift=%t lalt=%t ralt=%t lmeta=%t rmeta=%t",
					evdev.CodeName(ke.Type, ke.Code),
					lctrl, rctrl, lshift, rshift, lalt, ralt, lmeta, rmeta)
				if ke.State == press {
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
					continue loop // to look for key release event
				} else { // we have a char/string to return. Is it printable?
					if len(ch) > 0 {
						ScanLog.Trace("EventToChar returning %s", ch)
						break loop
					} else {
						continue loop // ch is a "dead key", loop back to get another
					}
				}
			}

		case evdev.EV_SYN:
			if ke.Code == evdev.SYN_REPORT {
				continue loop // what we'd expect at the end of the event sequence.
			} else {
				ScanLog.Trace("Strange EV_SYN code: %s", evdev.CodeName(ke.Type, ke.Code))
				continue loop
			}
		}
	}
	return ch, err
}
