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
	"context"
	"fmt"
	"io"
	"log/slog"
)

/* The LogChan type etc. tests and works here. However, it has done strange things
   when used in testing the server. Some messages (consistenty in testing) get lost
   and others, the ones following get entered twice. Maybe there is something strange
   going on in the io.Writer interface inside the 'log' and 'slog' packages. for now,
   don't use it outside of here without warning. It was only intended for testing anyway...
*/

// LogChan - an io.Writer to send log messages to a chan
type LogChan struct {
	read, write int
	lines       chan []byte
}

// NewLogChan
func NewLogChan() *LogChan {
	ch := &LogChan{}
	ch.lines = make(chan []byte, 10) // allows a 10 line backlog
	return ch
}

// Close
func (ch *LogChan) Close() {
	close(ch.lines)
}

// Write
// same signature as io.Writer
func (ch *LogChan) Write(p []byte) (n int, err error) {
	ch.lines <- p
	ch.write++
	return len(p), nil
}

// GetString
// return line as string
func (ch *LogChan) GetString() string {
	var s []byte

	s = <-ch.lines
	ch.read++
	return string(s)
}

// GetBytes
// return same as []byte
func (ch *LogChan) GetBytes() []byte {
	var s []byte

	s = <-ch.lines
	ch.read++
	return s
}

// Read
// returns number of lines gotten so far
func (ch *LogChan) Read() int {
	return ch.read
}

// Written
// returns number of lines written so far
func (ch *LogChan) Written() int {
	return ch.write
}

// logSoFar
func (ch *LogChan) LogSoFar(tag string) string {
	var s string

	if ch.Read() < ch.Written() {
		s += fmt.Sprintf("At '%s'. Log so far(%d entries):\n", tag, ch.Written()-ch.Read())
		for ch.Read() < ch.Written() {
			s += ch.GetString()
		}

	} else {
		s += fmt.Sprintf("No new log entries\n")
	}
	return s
}

// Add extra levels
// NOTICE - more important than just info but not a WARN
// TRACE  - trace processing steps
// FATAL  - an ERROR that makes us give up and crash

const (
	LevelNotice = slog.Level(2)
	LevelTrace  = slog.Level(-2)
	LevelFatal  = slog.Level(10)
)

var LevelNames = map[slog.Leveler]string{
	LevelNotice: "NOTICE",
	LevelTrace:  "TRACE",
	LevelFatal:  "FATAL",
}

var namesLevel = map[string]slog.Level{
	"DEBUG":  slog.LevelDebug,
	"TRACE":  LevelTrace,
	"INFO":   slog.LevelInfo,
	"NOTICE": LevelNotice,
	"WARN":   slog.LevelWarn,
	"ERROR":  slog.LevelError,
	"FATAL":  LevelFatal,
}

// type Log
type Log struct {
	logger   *slog.Logger
	logLevel *slog.LevelVar
	Out      io.Writer
}

// NewLog
// Called by main init returns true if level string is valid
// else no log opened and returns false
func NewLog(out io.Writer, levelName string) (*Log, error) {
	lev, ok := namesLevel[levelName]
	if !ok {
		return nil, fmt.Errorf("Unrecognized log level '%s'", levelName)
	}
	lg := &Log{
		logLevel: new(slog.LevelVar),
	}
	lg.logLevel.Set(lev)
	opts := &slog.HandlerOptions{
		Level: lg.logLevel,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.LevelKey {
				level := a.Value.Any().(slog.Level)
				levelLabel, exists := LevelNames[level]
				if !exists {
					levelLabel = level.String()
				}
				a.Value = slog.StringValue(levelLabel)
			}
			return a
		},
	}
	th := slog.NewTextHandler(out, opts)
	lg.logger = slog.New(th)
	return lg, nil
}

// SetLogLevel
// global setter of log levels
func (lg *Log) SetLogLevel(levelName string) (slog.Level, bool) {
	lev, ok := namesLevel[levelName]
	if !ok {
		return lg.logLevel.Level(), false
	}
	oldLevel := lg.logLevel.Level()
	lg.logLevel.Set(lev)
	return oldLevel, true
}

// CompLog
// adds tag attributes for logging
type CompLog struct {
	log *slog.Logger
}

// NewCompLog
// return a logging instance with necessary component tag
func (lg *Log) NewCompLog(component string) *CompLog {
	l := lg.logger.With(slog.String("Component", component))
	cl := &CompLog{
		log: l,
	}
	return cl
}

// Add attributes
// WithJob
// add backup job number
func (cl *CompLog) WithJob(job int) *CompLog {
	cl.log = cl.log.With(slog.Int("Job", job))
	return cl
}

// WithClient
// add client name
func (cl *CompLog) WithClient(client string) *CompLog {
	cl.log = cl.log.With(slog.String("Client", client))
	return cl
}

// Logging calls

// Debug - Add source info
func (l *CompLog) Debug(msg string, args ...any) {
	l.log.Debug(fmt.Sprintf(msg, args...))
}

// Trace - trace process flow
func (l *CompLog) Trace(msg string, args ...any) {
	ctx := context.Background()
	l.log.Log(ctx, LevelTrace, fmt.Sprintf(msg, args...))
}

// Info - general information
func (l *CompLog) Info(msg string, args ...any) {
	l.log.Info(fmt.Sprintf(msg, args...))
}

// Notice - Inportant information, i.e. client status changes
func (l *CompLog) Notice(msg string, args ...any) {
	ctx := context.Background()
	l.log.Log(ctx, LevelNotice, fmt.Sprintf(msg, args...))
}

// Warn - something is not right, i.e. overdue clients or long net transfers
func (l *CompLog) Warn(msg string, args ...any) {
	l.log.Warn(fmt.Sprintf(msg, args...))
}

// Error - needs intervention
func (l *CompLog) Error(msg string, args ...any) {
	l.log.Error(fmt.Sprintf(msg, args...))
}

// Fatal - no longer safe. do no more harm by exiting.
// either have a recover() to catch this or die...
func (l *CompLog) Fatal(msg string, args ...any) {
	ctx := context.Background()
	m := fmt.Sprintf(msg, args...)
	l.log.Log(ctx, LevelFatal, m)
	panic(fmt.Sprintf("Fatal called with: %s", m))
}
