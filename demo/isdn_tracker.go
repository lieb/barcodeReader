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
	"bufio"
	"fmt"
	"os"
	"strings"

	flag "github.com/spf13/pflag"
)

var (
	barcodes string
)

/*
 * Quick demo program to illustrate how to read barcode scan data from the FIFO
 * The loop just reads and displays output.
 * Note the handling of ReadString. The format of the data including the "suffix" used here
 * assumes the scanner has been set to terminate every scan with an <ENTER>. If the
 * scanner is set differently, the code here must be changed to match.
 */

// main
func main() {
	var (
		in  *os.File
		err error
	)

	flag.StringVarP(&barcodes, "input", "i", "/dev/barcodes", "Barcode input")
	flag.Parse()

	in, err = os.Open(barcodes)
	if err != nil {
		fmt.Printf("Failed to open barcode file %s: %s\n", barcodes, err)
		os.Exit(1)
	}
	defer in.Close()

	reader := bufio.NewReader(in)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err.Error() == "EOF" {
				fmt.Printf("End of barcodes\n")
				break
			}
			fmt.Printf("Error reading barcodes: %s\n", err)
		}
		line = strings.TrimSuffix(line, "\n")
		fmt.Printf("barcode: %s\n", line)
	}
}
