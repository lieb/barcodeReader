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
	"context"
	"os"
	"strings"

	"github.com/holoplot/go-evdev"
)

type Scanner struct {
	ctx            context.Context
	lshift, rshift bool
	capslk, numlk  bool
	lalt, ralt     bool
	lctrl, rctrl   bool
	lmeta, rmeta   bool
}

func New(ctx context.Context) *Scanner {
	s := &Scanner{
		ctx: ctx,
	}
}

// EventReader reads events from input system and outputs translated keystroke characters
// This will hang until the fifo is opened for reading.
// we read events and process them until either the fifo reader closes its end or
// we get an error. In either event, we release all the event resources
// Return nil on closed pipe, otherwise return the error
func EventReader(ctx context.Context, eventDev, fifoPath string) error {
	var (
		err error
		in  *evdev.InputDevice
		out *os.File
	)

	ScanLog.Trace("Open output fifo %s", fifoPath)
	if out, err = os.OpenFile(fifoPath, os.O_WRONLY, 0644); err != nil { // waits for a reader
		ScanLog.Error("Open of fifo failed: %s", err)
		return err
	}

	defer out.Close()

	ScanLog.Trace("Open event device %s", eventDev)
	if in, err = evdev.OpenWithFlags(eventDev, os.O_RDONLY); err != nil {
		ScanLog.Error("OpenWithFlags failed: %s", err)
		return err
	}
	defer in.Close()

	if err = in.Grab(); err != nil {
		ScanLog.Error("Grab failed: %s", err)
		return err
	}
	defer in.Ungrab()

	// Read events and queue them
	ScanLog.Trace("Entering events loop")
	for {
		select {
		case <-ctx.Done():
			ScanLog.Trace("EventReader done")
			return err
		default:
			ch, err := s.EventsToChar(ctx, in)
			if err != nil {
				ScanLog.Error("EventsToChar error: %s", err)
				return err
			}
			//Log.Trace("Write %s to fifo", ch)
			n, err := out.WriteString(ch)
			if err != nil {
				ScanLog.Trace("Write err as string: '%s'", err.Error())
				if strings.Contains(err.Error(), "broken pipe") {
					ScanLog.Debug("Tried to write %s to the closed fifo")
					return nil
				} else {
					ScanLog.Error("Error while writing to fifo: %v", err)
					return err
				}
			} else if n != len(ch) {
				ScanLog.Error("Failed write the to the fifo, tried %d, got %d",
					len(ch), n)
				return err
			}
		}
	}
	return err
}
