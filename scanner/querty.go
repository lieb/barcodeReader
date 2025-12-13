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

type KeyEntry struct {
	modifier bool   // this key is a modifier for following keys
	plain    string // no modifiers pressed
	altgr    string // <ALT> pressed
	shift    string // <shift> pressed
	meta     string // <meta> pressed
	ctrl     string // <ctrl> pressed
}

var (
	KeyMap = map[evdev.EvCode]KeyEntry{
		// modifier keys
		evdev.KEY_LEFTCTRL:   {modifier: true, plain: "", altgr: "", shift: "", meta: "", ctrl: ""},
		evdev.KEY_LEFTSHIFT:  {modifier: true, plain: "", altgr: "", shift: "", meta: "", ctrl: ""},
		evdev.KEY_RIGHTSHIFT: {modifier: true, plain: "", altgr: "", shift: "", meta: "", ctrl: ""},
		evdev.KEY_LEFTALT:    {modifier: true, plain: "", altgr: "", shift: "", meta: "", ctrl: ""},
		evdev.KEY_CAPSLOCK:   {modifier: true, plain: "", altgr: "", shift: "", meta: "", ctrl: ""},
		evdev.KEY_NUMLOCK:    {modifier: true, plain: "", altgr: "", shift: "", meta: "", ctrl: ""},
		evdev.KEY_RIGHTALT:   {modifier: true, plain: "", altgr: "", shift: "", meta: "", ctrl: ""},
		evdev.KEY_LEFTMETA:   {modifier: true, plain: "", altgr: "", shift: "", meta: "", ctrl: ""},
		evdev.KEY_RIGHTMETA:  {modifier: true, plain: "", altgr: "", shift: "", meta: "", ctrl: ""},
		// number pad
		evdev.KEY_NUMERIC_STAR: {modifier: false, plain: "*", altgr: "*", shift: "*", meta: "", ctrl: ""},
		evdev.KEY_NUMERIC_1:    {modifier: false, plain: "1", altgr: "1", shift: "1", meta: "", ctrl: ""},
		evdev.KEY_NUMERIC_2:    {modifier: false, plain: "2", altgr: "2", shift: "2", meta: "", ctrl: ""},
		evdev.KEY_NUMERIC_3:    {modifier: false, plain: "3", altgr: "3", shift: "3", meta: "", ctrl: ""},
		evdev.KEY_NUMERIC_4:    {modifier: false, plain: "4", altgr: "4", shift: "4", meta: "", ctrl: ""},
		evdev.KEY_NUMERIC_5:    {modifier: false, plain: "5", altgr: "5", shift: "5", meta: "", ctrl: ""},
		evdev.KEY_NUMERIC_6:    {modifier: false, plain: "6", altgr: "6", shift: "6", meta: "", ctrl: ""},
		evdev.KEY_NUMERIC_7:    {modifier: false, plain: "7", altgr: "7", shift: "7", meta: "", ctrl: ""},
		evdev.KEY_NUMERIC_8:    {modifier: false, plain: "8", altgr: "8", shift: "8", meta: "", ctrl: ""},
		evdev.KEY_NUMERIC_9:    {modifier: false, plain: "9", altgr: "9", shift: "9", meta: "", ctrl: ""},
		evdev.KEY_NUMERIC_0:    {modifier: false, plain: "0", altgr: "0", shift: "0", meta: "", ctrl: ""},
		// keypad
		evdev.KEY_KP0:        {modifier: false, plain: "0", altgr: "0", shift: "0", meta: "", ctrl: ""},
		evdev.KEY_KP1:        {modifier: false, plain: "1", altgr: "1", shift: "1", meta: "", ctrl: ""},
		evdev.KEY_KP2:        {modifier: false, plain: "2", altgr: "2", shift: "2", meta: "", ctrl: ""},
		evdev.KEY_KP3:        {modifier: false, plain: "3", altgr: "3", shift: "3", meta: "", ctrl: ""},
		evdev.KEY_KP4:        {modifier: false, plain: "4", altgr: "4", shift: "4", meta: "", ctrl: ""},
		evdev.KEY_KP5:        {modifier: false, plain: "5", altgr: "5", shift: "5", meta: "", ctrl: ""},
		evdev.KEY_KP6:        {modifier: false, plain: "6", altgr: "6", shift: "6", meta: "", ctrl: ""},
		evdev.KEY_KP7:        {modifier: false, plain: "7", altgr: "7", shift: "7", meta: "", ctrl: ""},
		evdev.KEY_KP8:        {modifier: false, plain: "8", altgr: "8", shift: "8", meta: "", ctrl: ""},
		evdev.KEY_KP9:        {modifier: false, plain: "9", altgr: "9", shift: "9", meta: "", ctrl: ""},
		evdev.KEY_KPMINUS:    {modifier: false, plain: "-", altgr: "-", shift: "-", meta: "-", ctrl: "-"},
		evdev.KEY_KPPLUS:     {modifier: false, plain: "+", altgr: "+", shift: "+", meta: "+", ctrl: "+"},
		evdev.KEY_KPDOT:      {modifier: false, plain: ".", altgr: ".", shift: ".", meta: ".", ctrl: "."},
		evdev.KEY_KPASTERISK: {modifier: false, plain: "*", altgr: "*", shift: "*", meta: "*", ctrl: "*"},
		evdev.KEY_KPSLASH:    {modifier: false, plain: "/", altgr: "/", shift: "/", meta: "/", ctrl: "/"},
		evdev.KEY_KPENTER:    {modifier: false, plain: "\n", altgr: "\n", shift: "\n", meta: "\n", ctrl: "\n"}, // UNIX|Linux std
		// keyboard
		evdev.KEY_A: {modifier: false, plain: "a", altgr: "a", shift: "A", meta: "", ctrl: "\x01"},
		evdev.KEY_B: {modifier: false, plain: "b", altgr: "b", shift: "B", meta: "", ctrl: "\x02"},
		evdev.KEY_C: {modifier: false, plain: "c", altgr: "c", shift: "C", meta: "", ctrl: "\x03"},
		evdev.KEY_D: {modifier: false, plain: "d", altgr: "d", shift: "D", meta: "", ctrl: "\x04"},
		evdev.KEY_E: {modifier: false, plain: "e", altgr: "e", shift: "E", meta: "", ctrl: "\x05"},
		evdev.KEY_F: {modifier: false, plain: "f", altgr: "f", shift: "F", meta: "", ctrl: "\x06"},
		evdev.KEY_G: {modifier: false, plain: "g", altgr: "g", shift: "G", meta: "", ctrl: "\x07"},
		evdev.KEY_H: {modifier: false, plain: "h", altgr: "h", shift: "H", meta: "", ctrl: "\x08"},
		evdev.KEY_I: {modifier: false, plain: "i", altgr: "i", shift: "I", meta: "", ctrl: "\x09"},
		evdev.KEY_J: {modifier: false, plain: "j", altgr: "j", shift: "J", meta: "", ctrl: "\x0a"},
		evdev.KEY_K: {modifier: false, plain: "k", altgr: "k", shift: "K", meta: "", ctrl: "\x0b"},
		evdev.KEY_L: {modifier: false, plain: "l", altgr: "l", shift: "L", meta: "", ctrl: "\x0c"},
		evdev.KEY_M: {modifier: false, plain: "m", altgr: "m", shift: "M", meta: "", ctrl: "\x0d"},
		evdev.KEY_N: {modifier: false, plain: "n", altgr: "n", shift: "N", meta: "", ctrl: "\x0e"},
		evdev.KEY_O: {modifier: false, plain: "o", altgr: "o", shift: "O", meta: "", ctrl: "\x0f"},
		evdev.KEY_P: {modifier: false, plain: "p", altgr: "p", shift: "P", meta: "", ctrl: "\x10"},
		evdev.KEY_Q: {modifier: false, plain: "q", altgr: "q", shift: "Q", meta: "", ctrl: "\x11"},
		evdev.KEY_R: {modifier: false, plain: "r", altgr: "r", shift: "R", meta: "", ctrl: "\x12"},
		evdev.KEY_S: {modifier: false, plain: "s", altgr: "s", shift: "S", meta: "", ctrl: "\x13"},
		evdev.KEY_T: {modifier: false, plain: "t", altgr: "t", shift: "T", meta: "", ctrl: "\x14"},
		evdev.KEY_U: {modifier: false, plain: "u", altgr: "u", shift: "U", meta: "", ctrl: "\x15"},
		evdev.KEY_V: {modifier: false, plain: "v", altgr: "v", shift: "V", meta: "", ctrl: "\x16"},
		evdev.KEY_W: {modifier: false, plain: "w", altgr: "w", shift: "W", meta: "", ctrl: "\x17"},
		evdev.KEY_X: {modifier: false, plain: "x", altgr: "x", shift: "X", meta: "", ctrl: "\x18"},
		evdev.KEY_Y: {modifier: false, plain: "y", altgr: "y", shift: "Y", meta: "", ctrl: "\x10"},
		evdev.KEY_Z: {modifier: false, plain: "z", altgr: "z", shift: "Z", meta: "", ctrl: "\x1a"},
		// top row of keyboard
		evdev.KEY_ESC: {modifier: false, plain: "\x1b", altgr: "\x1b", shift: "\x1b", meta: "\x1b", ctrl: "\x1b"},
		evdev.KEY_1:   {modifier: false, plain: "1", altgr: "1", shift: "!", meta: "", ctrl: ""},
		evdev.KEY_2:   {modifier: false, plain: "2", altgr: "2", shift: "@", meta: "", ctrl: ""},
		evdev.KEY_3:   {modifier: false, plain: "3", altgr: "3", shift: "#", meta: "", ctrl: ""},
		evdev.KEY_4:   {modifier: false, plain: "4", altgr: "4", shift: "$", meta: "", ctrl: ""},
		evdev.KEY_5:   {modifier: false, plain: "5", altgr: "5", shift: "%", meta: "", ctrl: ""},
		evdev.KEY_6:   {modifier: false, plain: "6", altgr: "6", shift: "^", meta: "", ctrl: ""},
		evdev.KEY_7:   {modifier: false, plain: "7", altgr: "7", shift: "&", meta: "", ctrl: ""},
		evdev.KEY_8:   {modifier: false, plain: "8", altgr: "8", shift: "*", meta: "", ctrl: ""},
		evdev.KEY_9:   {modifier: false, plain: "9", altgr: "9", shift: "(", meta: "", ctrl: ""},
		evdev.KEY_0:   {modifier: false, plain: "0", altgr: "0", shift: ")", meta: "", ctrl: ""},
		// misc keyboard
		evdev.KEY_BACKSLASH:  {modifier: false, plain: "\\", altgr: "\\", shift: "|", meta: "", ctrl: "\x1c"},
		evdev.KEY_MINUS:      {modifier: false, plain: "-", altgr: "-", shift: "_", meta: "", ctrl: ""},
		evdev.KEY_SPACE:      {modifier: false, plain: " ", altgr: " ", shift: " ", meta: "", ctrl: ""},
		evdev.KEY_GRAVE:      {modifier: false, plain: "`", altgr: "`", shift: "~", meta: "", ctrl: ""},
		evdev.KEY_LEFTBRACE:  {modifier: false, plain: "[", altgr: "[", shift: "{", meta: "", ctrl: "\x1b"},
		evdev.KEY_RIGHTBRACE: {modifier: false, plain: "]", altgr: "]", shift: "}", meta: "", ctrl: "\x1d"},
		evdev.KEY_COMMA:      {modifier: false, plain: ",", altgr: ",", shift: "<", meta: "", ctrl: ""},
		evdev.KEY_EQUAL:      {modifier: false, plain: "=", altgr: "=", shift: "+", meta: "", ctrl: ""},
		evdev.KEY_SEMICOLON:  {modifier: false, plain: ";", altgr: ";", shift: ":", meta: "", ctrl: ""},
		evdev.KEY_APOSTROPHE: {modifier: false, plain: "'", altgr: "'", shift: "\"", meta: "", ctrl: ""},
		evdev.KEY_DOT:        {modifier: false, plain: ".", altgr: ".", shift: ">", meta: "", ctrl: ""},
		evdev.KEY_SLASH:      {modifier: false, plain: "/", altgr: "/", shift: "?", meta: "", ctrl: ""},

		evdev.KEY_TAB:       {modifier: false, plain: "\t", altgr: "\t", shift: "\t", meta: "", ctrl: "\t"},
		evdev.KEY_ENTER:     {modifier: false, plain: "\n", altgr: "\n", shift: "\n", meta: "\n", ctrl: "\n"}, // UNIX/Linux std
		evdev.KEY_BACKSPACE: {modifier: false, plain: "\b", altgr: "\b", shift: "\b", meta: "\b", ctrl: "\b"},
	}
)
