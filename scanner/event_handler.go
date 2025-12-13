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

	"github.com/holoplot/go-evdev"
	"github.com/lieb/barcodeReader/log"
)

type Scanner struct {
	ctx            context.Context
	in             *evdev.InputDevice
	log            *log.CompLog
	lshift, rshift bool
	capslk, numlk  bool
	lalt, ralt     bool
	lctrl, rctrl   bool
	lmeta, rmeta   bool
}

// New create a keyboard event scanner
func New(ctx context.Context, eventDev string, log *log.Log) (*Scanner, error) {
	var (
		err error
	)

	sl := log.NewCompLog("scanner")
	s := &Scanner{
		log: sl,
		ctx: ctx,
	}
	s.log.Trace("Open event device %s", eventDev)
	if s.in, err = evdev.OpenWithFlags(eventDev, os.O_RDONLY); err != nil {
		s.log.Error("OpenWithFlags failed: %s", err)
		return nil, err
	}

	if err = s.in.Grab(); err != nil {
		s.in.Close()
		s.log.Error("Grab failed: %s", err)
		return nil, err
	}
	return s, nil
}

// Close
func (s *Scanner) Close() {
	if s.in != nil {
		s.in.Ungrab()
		s.in.Close()
	}
}
