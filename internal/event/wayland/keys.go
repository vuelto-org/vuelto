//go:build (linux || freebsd || netbsd) && wayland

/*
 * Copyright (C) 2026 vuelto-org
 *
 * This file is part of the Vuelto project, licensed under the VL-Cv1.1 License.
 * Primary License: GNU GPLv3 or later (see <https://www.gnu.org/licenses/>).
 * If unmaintained, this software defaults to the MIT License as per Vuelto License V1.1,
 * at which point the copyright no longer applies.
 *
 * Distributed WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
 */

package wayland

var KeyMap = map[string]Key{
	"A":       {Key: 0x61},
	"B":       {Key: 0x62},
	"C":       {Key: 0x63},
	"D":       {Key: 0x64},
	"E":       {Key: 0x65},
	"F":       {Key: 0x66},
	"G":       {Key: 0x67},
	"H":       {Key: 0x68},
	"I":       {Key: 0x69},
	"J":       {Key: 0x6a},
	"K":       {Key: 0x6b},
	"L":       {Key: 0x6c},
	"M":       {Key: 0x6d},
	"N":       {Key: 0x6e},
	"O":       {Key: 0x6f},
	"P":       {Key: 0x70},
	"Q":       {Key: 0x71},
	"R":       {Key: 0x72},
	"S":       {Key: 0x73},
	"T":       {Key: 0x74},
	"U":       {Key: 0x75},
	"V":       {Key: 0x76},
	"W":       {Key: 0x77},
	"X":       {Key: 0x78},
	"Y":       {Key: 0x79},
	"Z":       {Key: 0x7a},
	"Up":      {Key: 0xff52},
	"Down":    {Key: 0xff54},
	"Left":    {Key: 0xff51},
	"Right":   {Key: 0xff53},
	"Num0":    {Key: 0x30},
	"Num1":    {Key: 0x31},
	"Num2":    {Key: 0x32},
	"Num3":    {Key: 0x33},
	"Num4":    {Key: 0x34},
	"Num5":    {Key: 0x35},
	"Num6":    {Key: 0x36},
	"Num7":    {Key: 0x37},
	"Num8":    {Key: 0x38},
	"Num9":    {Key: 0x39},
	"Space":   {Key: 0x20},
	"Enter":   {Key: 0xff0d},
	"Escape":  {Key: 0xff1b},
	"Tab":     {Key: 0xff09},
	"Shift":   {Key: 0xffe1},
	"Control": {Key: 0xffe3},
	"Alt":     {Key: 0xffe9},
	"F1":      {Key: 0xffbe},
	"F2":      {Key: 0xffbf},
	"F3":      {Key: 0xffc0},
	"F4":      {Key: 0xffc1},
	"F5":      {Key: 0xffc2},
	"F6":      {Key: 0xffc3},
	"F7":      {Key: 0xffc4},
	"F8":      {Key: 0xffc5},
	"F9":      {Key: 0xffc6},
	"F10":     {Key: 0xffc7},
	"F11":     {Key: 0xffc8},
	"F12":     {Key: 0xffc9},
}
