/*
Copyright © 2024 Jim Lieb <lieb@sea-troll.net>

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
package log

import (
	"fmt"
	//"io"
	"log/slog"
	"strings"
	"testing"
)

// TestChan
func TestChan(t *testing.T) {
	ch := NewLogChan()
	defer ch.Close()

	teststr := "123456"
	testbytes := []byte(teststr)

	// first with strings
	n, _ := ch.Write([]byte(teststr))
	if n != len(teststr) {
		t.Errorf("Expected write of %d bytes, got %d", len(teststr), n)
	}
	if ch.Written() != 1 {
		t.Errorf("Expected write of one string, got %d", ch.Written())
	}
	res := ch.GetString()
	if len(res) != len(teststr) {
		t.Errorf("Expected string len(res) == %d, got %d", len(teststr), len(res))
	}
	if res != teststr {
		t.Errorf("Strings not equal '%s' != '%s'", teststr, res)
	}
	if ch.Read() != 1 {
		t.Errorf("Expected read of one string, got %d", ch.Read())
	}

	// now with bytes
	n, _ = ch.Write(testbytes)
	if n != 6 {
		t.Errorf("Expected write of 6 bytes, got %d", n)
	}
	if ch.Written() != 2 {
		t.Errorf("Expected write of one string, got %d", ch.Written())
	}
	resbytes := ch.GetBytes()
	if len(resbytes) != len(testbytes) {
		t.Errorf("Expected bytes len(res) == %d, got %d", len(testbytes), len(resbytes))
	}
	if ch.Read() != 2 {
		t.Errorf("Expected read of two, got %d", ch.Read())
	}
	if res != string(resbytes) {
		t.Errorf("Expected match, got '%s' != '%s", res, string(resbytes))
	}

	// fill up and drain
	// We already start with 2 reads and writes
	_, _ = ch.Write([]byte("abcd"))
	_, _ = ch.Write([]byte("efgh"))
	_, _ = ch.Write([]byte("ijkl"))
	if ch.Read() != 2 || ch.Written() != 5 {
		t.Errorf("counts not right: %d, %d", ch.Read(), ch.Written())
	}
	s := ch.LogSoFar("first")
	expected := "At 'first'. Log so far(3 entries):\nabcdefghijkl"
	if s != expected {
		t.Errorf("First read: expected: '%s', got '%s'", expected, s)
	}
	_, _ = ch.Write([]byte("mnop"))
	_, _ = ch.Write([]byte("qrst"))
	s = ch.LogSoFar("second")
	expected = "At 'second'. Log so far(2 entries):\nmnopqrst"
	if s != expected {
		t.Errorf("second read: expected: '%s', got '%s'", expected, s)
	}
	if ch.Read() != 7 || ch.Written() != 7 {
		t.Errorf("Expected 5, 5 counts, got %d, %d", ch.Read(), ch.Written())
	}
}

// TestLog
func TestLog(t *testing.T) {
	var (
		lg  *Log
		err error
	)

	fmt.Printf("Test Log functions\n")

	ch := NewLogChan()
	if lg, err = NewLog(ch, "BOGUS"); err == nil { // first test level arg...
		t.Fatalf("Expected BOGUS log level to fail")
	}
	if lg, err = NewLog(ch, "INFO"); err != nil {
		t.Fatalf("Log Level INFO should be ok")
	}
	defer ch.Close()

	l := lg.NewCompLog("Base")
	expected := "level=INFO msg=\"First time: 42\" Component=Base"
	l.Info("First time: %d", 42)
	msg := ch.GetString()
	if ch.Read() != 1 || ch.Written() != 1 {
		t.Errorf("Should one log line entered, one received, got %d, %d",
			ch.Written(), ch.Read())
	}
	if !strings.Contains(msg, expected) {
		t.Errorf("Expected '%s', got '%s'", expected, msg)
	}

	// try DEBUG and TRACE which should not print
	l.Debug("Debug time: %d", 42)
	if ch.Written() > ch.Read() {
		t.Errorf("Unexpected log message: '%s'", msg)
	}
	l.Trace("Trace time: %d", 42)
	if ch.Written() > ch.Read() {
		t.Errorf("Unexpected log message: '%s'", msg)
	}
	// now NOTICE and above
	expected = "level=NOTICE msg=\"Notice time: 42\" Component=Base"
	l.Notice("Notice time: %d", 42)
	if ch.Written() != ch.Read()+1 {
		t.Errorf("Expected NOTICE to be in log")
	}
	msg = ch.GetString()
	if !strings.Contains(msg, expected) {
		t.Errorf("Expected '%s', got '%s'", expected, msg)
	}
	expected = "level=WARN msg=\"Warn time: 42\" Component=Base"
	l.Warn("Warn time: %d", 42)
	if ch.Written() != ch.Read()+1 {
		t.Errorf("Expected WARN to be in log")
	}
	msg = ch.GetString()
	if !strings.Contains(msg, expected) {
		t.Errorf("Expected '%s', got '%s'", expected, msg)
	}
	expected = "level=ERROR msg=\"Error time: 42\" Component=Base"
	l.Error("Error time: %d", 42)
	if ch.Written() != ch.Read()+1 {
		t.Errorf("Expected ERROR to be in log")
	}
	msg = ch.GetString()
	if !strings.Contains(msg, expected) {
		t.Errorf("Expected '%s', got '%s'", expected, msg)
	}

	fmt.Printf("Test Fatal\n")
	expected = "level=FATAL msg=\"Fatal time: 42\" Component=Base"
	defer func() {
		switch e := recover().(type) {
		case nil:
			t.Errorf("Fatal() should have paniced")
		case string:
			if e != "Fatal called with: Fatal time: 42" { // get only msg part in panic
				t.Errorf("Unexpected error from Fatal(): '%s'", e)
			}
			// logging should happen before the panic()
			// look at it here because the chain is jerked and we only see it deferred...
			if ch.Written() != ch.Read()+1 {
				t.Errorf("Expected ERROR to be in log")
			}
			msg = ch.GetString()
			if !strings.Contains(msg, expected) {
				t.Errorf("Expected '%s', got '%s'", expected, msg)
			}
		default:
			t.Error("Unexpected typed error from Fatal()")
		}
	}()
	l.Fatal("Fatal time: %d", 42)
	// line we never get to
}

// Test added attributes
func TestAttr(t *testing.T) {
	var (
		lg  *Log
		err error
	)

	fmt.Printf("Test added attributes\n")

	ch := NewLogChan()
	if lg, err = NewLog(ch, "INFO"); err != nil {
		t.Fatalf("Log Level INFO should be ok")
	}
	defer ch.Close()

	l := lg.NewCompLog("Base").WithJob(1).WithClient("foo.com")
	expected := "level=INFO msg=\"First time: 42\" Component=Base Job=1 Client=foo.com"
	l.Info("First time: %d", 42)
	if ch.Written() != ch.Read()+1 {
		t.Errorf("Expected INFO with attributes to be in log")
	}
	msg := ch.GetString()
	if !strings.Contains(msg, expected) {
		t.Errorf("Expected '%s', got '%s'", expected, msg)
	}
}

// test multiple component logs
func TestMulti(t *testing.T) {
	var (
		lg  *Log
		err error
	)

	fmt.Printf("Test multiple component logs\n")

	ch := NewLogChan()
	if lg, err = NewLog(ch, "INFO"); err != nil {
		t.Fatalf("Log Level INFO should be ok")
	}
	defer ch.Close()

	fl := lg.NewCompLog("First")
	sl := lg.NewCompLog("Second")
	expected := " level=INFO msg=\"First log: baz\" Component=First"
	fl.Info("First log: %s", "baz")
	if ch.Written() != ch.Read()+1 {
		t.Errorf("Expected INFO from 'first' to be in log")
	}
	msg := ch.GetString()
	if !strings.Contains(msg, expected) {
		t.Errorf("Expected '%s', got '%s'", expected, msg)
	}
	sl.Notice("Second try")
	expected2 := " level=NOTICE msg=\"Second try\" Component=Second"
	if ch.Written() != ch.Read()+1 {
		t.Errorf("Expected INFO from 'first' to be in log")
	}
	msg = ch.GetString()
	if !strings.Contains(msg, expected2) {
		t.Errorf("Expected '%s', got '%s'", expected2, msg)
	}

}

// now test setting levels
func TestLevels(t *testing.T) {
	var (
		lg  *Log
		msg string
		err error
	)

	fmt.Printf("Test multple log levels\n")

	ch := NewLogChan()
	if lg, err = NewLog(ch, "INFO"); err != nil {
		t.Fatalf("Unexpected failure to create log at INFO level: %s", err)
	}
	l := lg.NewCompLog("Levels")
	l.Trace("Tracing stuff") // should not be logged at INFO level
	if ch.Written() > 0 {
		msg = ch.GetString()
		t.Errorf("Expected no log output, got '%s'", msg)
	}
	lvl, ok := lg.SetLogLevel("BOGUS")
	if ok {
		t.Errorf("SetLogLevel to BOGUS should have failed")
		if lvl != slog.LevelInfo {
			t.Errorf("Level should have remained INFO")
		}
	}
	lvl, ok = lg.SetLogLevel("DEBUG")
	if !ok {
		t.Errorf("Unexpected error attemptng to set level to DEBUG")
	}
	// try it again. should work since TRACE is higher than DEBUG
	l.Trace("Tracing stuff")
	if ch.Written() != ch.Read()+1 {
		t.Errorf("Expected TRACE to be in log")
	}
	msg = ch.GetString()
	expected := "level=TRACE msg=\"Tracing stuff\" Component=Levels"
	if !strings.Contains(msg, expected) {
		t.Errorf("Expected '%s', got '%s'", expected, msg)
	}
	lvl, ok = lg.SetLogLevel("NOTICE")
	l.Trace("More Tracing stuff") // should not be logged at NOTICE level
	if ch.Written() == ch.Read()+1 {
		msg = ch.GetString()
		t.Errorf("Expected no log output with level reset to NOTICE, got '%s'", msg)
	}
}
