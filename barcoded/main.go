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
	//"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"syscall"

	"github.com/lieb/barcodeReader/config"
	"github.com/lieb/barcodeReader/log"
	flag "github.com/spf13/pflag"
)

var (
	eventFile string
	fifoFile  string
	logFile   string
	logLevel  string
	trans     string
	MainLog   *log.Log
	StartLog  *log.CompLog
	ScanLog   *log.CompLog
)

// main
func main() {
	var (
		showVersion bool
		logDest     io.Writer
		err         error
	)

	flag.BoolVarP(&showVersion, "version", "v", false, "Show version")
	flag.StringVarP(&eventFile, "events", "i", config.DefaultEvents, "Event stream")
	flag.StringVarP(&fifoFile, "fifo", "o", config.DefaultFIFO, "FIFO file for decoded scans")
	flag.StringVarP(&trans, "translate", "T", "",
		"Translate record terminator, \"<inEOR>:<outoutEOR>\"")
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
		logDest, err = os.Create(logFile)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Open of log file failed: %s, Aborting", err)
			os.Exit(1) // don't panic, just leave after saying goodbye
		}
	}
	// set up logging
	if MainLog, err = log.NewLog(logDest, logLevel); err != nil {
		err = fmt.Errorf("Error: '%s', default to 'INFO'", logLevel)
		if MainLog, err = log.NewLog(logDest, "INFO"); err != nil {
			err = fmt.Errorf("Can't fallback open log for even with 'INFO': %s", err)
			panic(err.Error())
		}
	}
	StartLog = MainLog.NewCompLog("Startup")
	ScanLog = MainLog.NewCompLog("Scan")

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
					StartLog.Error("Fifo open in signal SIGHUP failed: %s", e)
				} else {
					f.Close()
				}
				StartLog.Trace("SIGHUP signal received")
				done()
			case syscall.SIGINT:
				if f, e := os.Open(fifoFile); e != nil {
					StartLog.Error("Fifo open in signal SIGINT failed: %s", e)
				} else {
					f.Close()
				}
				StartLog.Trace("SIGINT signal received")
				done()
			case syscall.SIGTERM:
				if f, e := os.Open(fifoFile); e != nil {
					StartLog.Error("Fifo open in signal SIGTERM failed: %s", e)
				} else {
					f.Close()
				}
				StartLog.Trace("SIGTERM signal received")
				done()
			case syscall.SIGQUIT:
				if f, e := os.Open(fifoFile); e != nil {
					StartLog.Error("Fifo open in signal SIGQUIT failed: %s", e)
				} else {
					f.Close()
				}
				StartLog.Trace("SIGQUIT signal received")
				done()
			case syscall.SIGPIPE:
				// more stuff to handle the client of our FIFO
				StartLog.Trace("SIGPIPE signal received")
			default:
				StartLog.Info("Ignored signal %s", sig)

			}
		}
	}()

	StartLog.Debug("Set up our FIFO at %s", fifoFile)
	if err = syscall.Mkfifo(fifoFile, 0644); err != nil {
		if errors.Is(err, fs.ErrExist) { // get rid of and replace it
			if err = syscall.Unlink(fifoFile); err != nil {
				StartLog.Error("Unlink of existing fifo %s failed", fifoFile, err)
				return
			} else {
				if err = syscall.Mkfifo(fifoFile, 0644); err != nil {
					StartLog.Error("Failed retry to create FIFO file %s",
						fifoFile, err)
					return
				}
			}
		} else {

			StartLog.Error("Failed to create FIFO file %s", fifoFile, err)
			return
		}
	}
	defer syscall.Unlink(fifoFile)

	StartLog.Debug("Starting main loop")
	// repeat with exit only on errors
main:
	for {
		select {
		case <-ctx.Done():
			StartLog.Trace("Leaving main loop")
			break main
		default:
			if err = EventReader(ctx, eventFile, fifoFile); err != nil {
				ScanLog.Error("EventHandler error: %s", err)
				break
			}
		}
	}

	StartLog.Info("Shutting down")
}
