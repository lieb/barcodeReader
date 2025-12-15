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
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/lieb/barcodeReader/config"
	"github.com/lieb/barcodeReader/log"
	"github.com/lieb/barcodeReader/scanner"
	flag "github.com/spf13/pflag"
)

var (
	eventFile string
	fifoFile  string
	logFile   string
	logLevel  string
)

// main
func main() {
	var (
		showVersion bool
		Log         *log.Log
		MainLog     *log.CompLog
		logDest     io.Writer
		out         *os.File
		err         error
	)

	flag.BoolVarP(&showVersion, "version", "v", false, "Show version")
	flag.StringVarP(&eventFile, "events", "i", config.DefaultEvents, "Event stream")
	flag.StringVarP(&fifoFile, "fifo", "o", config.DefaultFIFO, "FIFO file for decoded scans")
	flag.StringVarP(&logFile, "logfile", "l", config.DefaultLog, "Log file")
	flag.StringVarP(&logLevel, "level", "L", config.DefaultLogLevel, "Log reporting level")
	flag.Parse()

	if showVersion {
		fmt.Printf("Version: %s\n", config.Version)
		return
	}

	// fall through to running the server
	if logFile == "-" {
		logDest = os.Stderr
	} else {
		logDest, err = os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Open of log file failed: %s, Aborting", err)
			os.Exit(1) // don't panic, just leave after saying goodbye
		}
	}
	// set up logging
	if Log, err = log.NewLog(logDest, logLevel); err != nil {
		err = fmt.Errorf("Error: '%s', default to 'INFO'", logLevel)
		if Log, err = log.NewLog(logDest, "INFO"); err != nil {
			err = fmt.Errorf("Can't fallback open log for even with 'INFO': %s", err)
			panic(err.Error())
		}
	}
	MainLog = Log.NewCompLog("Main")

	ctx, done := context.WithCancel(context.Background())
	// Handle signals so we can clean up event stuff
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt,
		syscall.SIGHUP,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
		syscall.SIGPIPE)

	// Launch Signal catcher
	// The signal handlers open the fifo to unblock the write open.
	go func() {
		for {
			sig := <-signals
			switch sig {
			case syscall.SIGHUP:
				if f, e := os.Open(fifoFile); e != nil {
					MainLog.Error("Fifo open in signal SIGHUP failed: %s", e)
				} else {
					f.Close()
				}
				MainLog.Trace("SIGHUP signal received")
				done()
			case syscall.SIGINT:
				if f, e := os.Open(fifoFile); e != nil {
					MainLog.Error("Fifo open in signal SIGINT failed: %s", e)
				} else {
					f.Close()
				}
				MainLog.Trace("SIGINT signal received")
				done()
			case syscall.SIGTERM:
				if f, e := os.Open(fifoFile); e != nil {
					MainLog.Error("Fifo open in signal SIGTERM failed: %s", e)
				} else {
					f.Close()
				}
				MainLog.Trace("SIGTERM signal received")
				done()
			case syscall.SIGQUIT:
				if f, e := os.Open(fifoFile); e != nil {
					MainLog.Error("Fifo open in signal SIGQUIT failed: %s", e)
				} else {
					f.Close()
				}
				MainLog.Trace("SIGQUIT signal received")
				done()
			case syscall.SIGPIPE:
				// more stuff to handle the client of our FIFO
				MainLog.Trace("SIGPIPE signal received")
			default:
				MainLog.Info("Ignored signal %s", sig)

			}
		}
	}()

	MainLog.Info("Starting service with event device %s to output file %s", eventFile, fifoFile)
	if err = syscall.Mkfifo(fifoFile, 0644); err != nil {
		if errors.Is(err, fs.ErrExist) { // get rid of and replace it
			if err = syscall.Unlink(fifoFile); err != nil {
				MainLog.Error("Unlink of existing fifo %s failed", fifoFile, err)
				return
			} else {
				if err = syscall.Mkfifo(fifoFile, 0644); err != nil {
					MainLog.Error("Failed retry to create FIFO file %s",
						fifoFile, err)
					return
				}
			}
		} else {

			MainLog.Error("Failed to create FIFO file %s", fifoFile, err)
			return
		}
	}
	defer syscall.Unlink(fifoFile)

	MainLog.Debug("Starting main loop for %s and %s", eventFile, fifoFile)
	// repeat with exit only on errors
main:
	for { // restart scanning
		select {
		case <-ctx.Done():
			break main // our chain has been jerked
		default:
			MainLog.Trace("Open output fifo %s", fifoFile)
			// we wait here in OpenFile for an active reader before we capture the input device
			if out, err = os.OpenFile(fifoFile, os.O_WRONLY, 0644); err != nil { // waits for a reader
				MainLog.Error("Open of fifo failed: %s", err)
				break main
			}
			// we have an active reader so give them stuff
			if s, err := scanner.New(ctx, eventFile, Log); err != nil {
				MainLog.Error("Failed to open scanner: %s", err)
				out.Close()
				break main
			} else {
			copyloop:
				for { // copy chars to FIFO
					ch, err := s.GetChar()
					if err != nil {
						if err != io.EOF && err != io.ErrUnexpectedEOF {
							MainLog.Error("GetChar error not from an EOF: %s", err)
							// break main
						}
						break copyloop // in any event we are done
					}
					//Log.Trace("Write %s to fifo", ch)
					n, err := out.WriteString(ch)
					if err != nil {
						if strings.Contains(err.Error(), "broken pipe") {
							MainLog.Debug("Tried to write %s to %s (closed)",
								ch, fifoFile)
						} else {
							MainLog.Error("Unexpected error while writing to %s: %s",
								fifoFile, err)
						}
						break copyloop
					} else if n != len(ch) {
						MainLog.Error("Failed write the to %s, tried %d, got %d",
							fifoFile, ch, n)
						break copyloop
					}
				}
				s.Close()
				out.Close()
			}
		}
	}

	MainLog.Info("Shutting down %s to %s", eventFile, fifoFile)
}
