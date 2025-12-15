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
	"github.com/holoplot/go-evdev"
)

// Modifier bit masks. There are other language/charset modifiers like KEY_KATAKANA or KEY_HANGUL
// which can be added if needed but I don't know how those things work.
// Besides, they are outside the scope of barcode scanner type devices.
const (
	Plain            = 0x00 // no modifiers
	Shift            = 0x01 // <shift> pressed
	Ctrl             = 0x02 // <control> pessed
	CtrlShift        = 0x03 // <ctrl><shift> pressed
	Alt              = 0x04 // <alt> pressed
	AltShift         = 0x05 // etc.
	AltCtrl          = 0x06
	AltCtrlShift     = 0x07
	Meta             = 0x08
	MetaShift        = 0x0a
	MetaCtrl         = 0x0b
	MetaAlt          = 0x0c
	MetaAltShift     = 0x0d
	MetaAltCtrl      = 0x0e
	MetaAltCtrlShift = 0x0f
)

// Key map of strings indexed by Modifier bit mask
type Key map[int]string

type KeyEntry struct {
	modifier bool // this key is a modifier
	chars    Key
}

/*
 * Keymap generates chars to be returned by GetChar() for an EV_KEY event
 * Modifiers do not generate their own chars but they select the string that is returned
 * Note that the Key chars is a string. We have only populated the map entries that generate a single char but
 * since it is a string, you can do things like "\0x1bC" to return the chars for a "<ESC>C" sequenct but beware
 * these are UTF-8 strings so you could be stompiing around in non-US codepoints.
 * I don't worry about this here since the input device is a barcode scanner which is pretty much confined into
 * reading things like warehouse SKUs, ISBN/UPC codes, or web URLs which are pretty much restricted to ASCII with
 * ASCII based escape sequences
 */

var (
	KeyMap = map[evdev.EvCode]KeyEntry{
		// modifier keys
		evdev.KEY_LEFTCTRL:   {modifier: true},
		evdev.KEY_LEFTSHIFT:  {modifier: true},
		evdev.KEY_RIGHTSHIFT: {modifier: true},
		evdev.KEY_LEFTALT:    {modifier: true},
		evdev.KEY_CAPSLOCK:   {modifier: true},
		evdev.KEY_NUMLOCK:    {modifier: true},
		evdev.KEY_RIGHTALT:   {modifier: true},
		evdev.KEY_LEFTMETA:   {modifier: true},
		evdev.KEY_RIGHTMETA:  {modifier: true},
		// number pad
		evdev.KEY_NUMERIC_STAR: {modifier: false, chars: Key{Plain: "*"}},
		evdev.KEY_NUMERIC_1:    {modifier: false, chars: Key{Plain: "1"}},
		evdev.KEY_NUMERIC_2:    {modifier: false, chars: Key{Plain: "2"}},
		evdev.KEY_NUMERIC_3:    {modifier: false, chars: Key{Plain: "3"}},
		evdev.KEY_NUMERIC_4:    {modifier: false, chars: Key{Plain: "4"}},
		evdev.KEY_NUMERIC_5:    {modifier: false, chars: Key{Plain: "5"}},
		evdev.KEY_NUMERIC_6:    {modifier: false, chars: Key{Plain: "6"}},
		evdev.KEY_NUMERIC_7:    {modifier: false, chars: Key{Plain: "7"}},
		evdev.KEY_NUMERIC_8:    {modifier: false, chars: Key{Plain: "8"}},
		evdev.KEY_NUMERIC_9:    {modifier: false, chars: Key{Plain: "9"}},
		evdev.KEY_NUMERIC_0:    {modifier: false, chars: Key{Plain: "0"}},
		// keypad
		evdev.KEY_KP0:        {modifier: false, chars: Key{Plain: "0", Shift: "0"}},
		evdev.KEY_KP1:        {modifier: false, chars: Key{Plain: "1", Shift: "1"}},
		evdev.KEY_KP2:        {modifier: false, chars: Key{Plain: "2", Shift: "2"}},
		evdev.KEY_KP3:        {modifier: false, chars: Key{Plain: "3", Shift: "3"}},
		evdev.KEY_KP4:        {modifier: false, chars: Key{Plain: "4", Shift: "4"}},
		evdev.KEY_KP5:        {modifier: false, chars: Key{Plain: "5", Shift: "5"}},
		evdev.KEY_KP6:        {modifier: false, chars: Key{Plain: "6", Shift: "6"}},
		evdev.KEY_KP7:        {modifier: false, chars: Key{Plain: "7", Shift: "7"}},
		evdev.KEY_KP8:        {modifier: false, chars: Key{Plain: "8", Shift: "8"}},
		evdev.KEY_KP9:        {modifier: false, chars: Key{Plain: "9", Shift: "9"}},
		evdev.KEY_KPMINUS:    {modifier: false, chars: Key{Plain: "-", Alt: "-", Shift: "-", Meta: "-", Ctrl: "-"}},
		evdev.KEY_KPPLUS:     {modifier: false, chars: Key{Plain: "+", Alt: "+", Shift: "+", Meta: "+", Ctrl: "+"}},
		evdev.KEY_KPDOT:      {modifier: false, chars: Key{Plain: ".", Alt: ".", Shift: ".", Meta: ".", Ctrl: "."}},
		evdev.KEY_KPASTERISK: {modifier: false, chars: Key{Plain: "*", Alt: "*", Shift: "*", Meta: "*", Ctrl: "*"}},
		evdev.KEY_KPSLASH:    {modifier: false, chars: Key{Plain: "/", Alt: "/", Shift: "/", Meta: "/", Ctrl: "/"}},
		evdev.KEY_KPENTER:    {modifier: false, chars: Key{Plain: "\n", Alt: "\n", Shift: "\n", Meta: "\n", Ctrl: "\n"}}, // UNIX|Linux std
		// QWERTY keyboard
		evdev.KEY_A: {modifier: false, chars: Key{Plain: "a", Shift: "A", Ctrl: "\x01"}},
		evdev.KEY_B: {modifier: false, chars: Key{Plain: "b", Shift: "B", Ctrl: "\x02"}},
		evdev.KEY_C: {modifier: false, chars: Key{Plain: "c", Shift: "C", Ctrl: "\x03"}},
		evdev.KEY_D: {modifier: false, chars: Key{Plain: "d", Shift: "D", Ctrl: "\x04"}},
		evdev.KEY_E: {modifier: false, chars: Key{Plain: "e", Shift: "E", Ctrl: "\x05"}},
		evdev.KEY_F: {modifier: false, chars: Key{Plain: "f", Shift: "F", Ctrl: "\x06"}},
		evdev.KEY_G: {modifier: false, chars: Key{Plain: "g", Shift: "G", Ctrl: "\x07"}},
		evdev.KEY_H: {modifier: false, chars: Key{Plain: "h", Shift: "H", Ctrl: "\x08"}},
		evdev.KEY_I: {modifier: false, chars: Key{Plain: "i", Shift: "I", Ctrl: "\x09"}},
		evdev.KEY_J: {modifier: false, chars: Key{Plain: "j", Shift: "J", Ctrl: "\x0a"}},
		evdev.KEY_K: {modifier: false, chars: Key{Plain: "k", Shift: "K", Ctrl: "\x0b"}},
		evdev.KEY_L: {modifier: false, chars: Key{Plain: "l", Shift: "L", Ctrl: "\x0c"}},
		evdev.KEY_M: {modifier: false, chars: Key{Plain: "m", Shift: "M", Ctrl: "\x0d"}},
		evdev.KEY_N: {modifier: false, chars: Key{Plain: "n", Shift: "N", Ctrl: "\x0e"}},
		evdev.KEY_O: {modifier: false, chars: Key{Plain: "o", Shift: "O", Ctrl: "\x0f"}},
		evdev.KEY_P: {modifier: false, chars: Key{Plain: "p", Shift: "P", Ctrl: "\x10"}},
		evdev.KEY_Q: {modifier: false, chars: Key{Plain: "q", Shift: "Q", Ctrl: "\x11"}},
		evdev.KEY_R: {modifier: false, chars: Key{Plain: "r", Shift: "R", Ctrl: "\x12"}},
		evdev.KEY_S: {modifier: false, chars: Key{Plain: "s", Shift: "S", Ctrl: "\x13"}},
		evdev.KEY_T: {modifier: false, chars: Key{Plain: "t", Shift: "T", Ctrl: "\x14"}},
		evdev.KEY_U: {modifier: false, chars: Key{Plain: "u", Shift: "U", Ctrl: "\x15"}},
		evdev.KEY_V: {modifier: false, chars: Key{Plain: "v", Shift: "V", Ctrl: "\x16"}},
		evdev.KEY_W: {modifier: false, chars: Key{Plain: "w", Shift: "W", Ctrl: "\x17"}},
		evdev.KEY_X: {modifier: false, chars: Key{Plain: "x", Shift: "X", Ctrl: "\x18"}},
		evdev.KEY_Y: {modifier: false, chars: Key{Plain: "y", Shift: "Y", Ctrl: "\x10"}},
		evdev.KEY_Z: {modifier: false, chars: Key{Plain: "z", Shift: "Z", Ctrl: "\x1a"}},
		// top row of keyboard
		evdev.KEY_ESC: {modifier: false, chars: Key{Plain: "\x1b", Alt: "\x1b", Shift: "\x1b", Meta: "\x1b", Ctrl: "\x1b"}},
		evdev.KEY_1:   {modifier: false, chars: Key{Plain: "1", Shift: "!"}},
		evdev.KEY_2:   {modifier: false, chars: Key{Plain: "2", Shift: "@"}},
		evdev.KEY_3:   {modifier: false, chars: Key{Plain: "3", Shift: "#"}},
		evdev.KEY_4:   {modifier: false, chars: Key{Plain: "4", Shift: "$"}},
		evdev.KEY_5:   {modifier: false, chars: Key{Plain: "5", Shift: "%"}},
		evdev.KEY_6:   {modifier: false, chars: Key{Plain: "6", Shift: "^"}},
		evdev.KEY_7:   {modifier: false, chars: Key{Plain: "7", Shift: "&"}},
		evdev.KEY_8:   {modifier: false, chars: Key{Plain: "8", Shift: "*"}},
		evdev.KEY_9:   {modifier: false, chars: Key{Plain: "9", Shift: "("}},
		evdev.KEY_0:   {modifier: false, chars: Key{Plain: "0", Shift: ")"}},
		// misc keyboard
		evdev.KEY_BACKSLASH:  {modifier: false, chars: Key{Plain: "\\", Shift: "|", Meta: "", Ctrl: "\x1c"}},
		evdev.KEY_MINUS:      {modifier: false, chars: Key{Plain: "-", Shift: "_"}},
		evdev.KEY_SPACE:      {modifier: false, chars: Key{Plain: " ", Shift: " "}},
		evdev.KEY_GRAVE:      {modifier: false, chars: Key{Plain: "`", Shift: "~"}},
		evdev.KEY_LEFTBRACE:  {modifier: false, chars: Key{Plain: "[", Shift: "{", Ctrl: "\x1b"}},
		evdev.KEY_RIGHTBRACE: {modifier: false, chars: Key{Plain: "]", Shift: "}", Ctrl: "\x1d"}},
		evdev.KEY_COMMA:      {modifier: false, chars: Key{Plain: ",", Shift: "<"}},
		evdev.KEY_EQUAL:      {modifier: false, chars: Key{Plain: "=", Shift: "+"}},
		evdev.KEY_SEMICOLON:  {modifier: false, chars: Key{Plain: ";", Shift: ":"}},
		evdev.KEY_APOSTROPHE: {modifier: false, chars: Key{Plain: "'", Shift: "\""}},
		evdev.KEY_DOT:        {modifier: false, chars: Key{Plain: ".", Shift: ">"}},
		evdev.KEY_SLASH:      {modifier: false, chars: Key{Plain: "/", Shift: "?"}},

		evdev.KEY_TAB:       {modifier: false, chars: Key{Plain: "\t", Alt: "\t", Shift: "\t", Ctrl: "\t"}},
		evdev.KEY_ENTER:     {modifier: false, chars: Key{Plain: "\n", Alt: "\n", Shift: "\n", Meta: "\n", Ctrl: "\n"}}, // UNIX/Linux std
		evdev.KEY_BACKSPACE: {modifier: false, chars: Key{Plain: "\b", Alt: "\b", Shift: "\b", Meta: "\b", Ctrl: "\b"}},
	}
)
