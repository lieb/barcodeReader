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

package config

import (
	_ "embed"
)

//go:embed version.txt
var gitVersion string // this is special and alone so embed works

// We set Version above via go:embed because it is cleaner for the build but we
// can't reference main.Version in any other package because the main package can't be
// imported by anyone else due to circular references. Our workaround is to make a copy
// here to the cmd package located in ./cmd/root.go. The rest of the app constants are
// in root.go and can be imported and referenced by everybody else. Isn't life grand...
func init() {
	Version = gitVersion
}

// Bodega system constants
// Version is set by go:embed on main.go
// Default* have to be here as constants because cmd.init() runs before main.init()
// and cobra makes an internal copy of those bits. Server can and does get them from here.
var (
	Version         string // Version from git tag
	DefaultEvents   string = "/dev/input/barcodeRAW"
	DefaultFIFO     string = "/dev/barcodes"
	DefaultLog      string = "/var/log/barcodes.log"
	DefaultLogLevel string = "INFO"
)
