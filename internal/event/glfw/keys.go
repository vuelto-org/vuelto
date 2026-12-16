//go:build (windows || linux || darwin || freebsd || netbsd) && !x11 && !wayland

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

package glfw

import (
	glfwlib "vuelto.pp.ua/internal/window/glfw"
)

var KeyMap = map[string]Key{
	"A":       {Key: glfwlib.KeyA},
	"B":       {Key: glfwlib.KeyB},
	"C":       {Key: glfwlib.KeyC},
	"D":       {Key: glfwlib.KeyD},
	"E":       {Key: glfwlib.KeyE},
	"F":       {Key: glfwlib.KeyF},
	"G":       {Key: glfwlib.KeyG},
	"H":       {Key: glfwlib.KeyH},
	"I":       {Key: glfwlib.KeyI},
	"J":       {Key: glfwlib.KeyJ},
	"K":       {Key: glfwlib.KeyK},
	"L":       {Key: glfwlib.KeyL},
	"M":       {Key: glfwlib.KeyM},
	"N":       {Key: glfwlib.KeyN},
	"O":       {Key: glfwlib.KeyO},
	"P":       {Key: glfwlib.KeyP},
	"Q":       {Key: glfwlib.KeyQ},
	"R":       {Key: glfwlib.KeyR},
	"S":       {Key: glfwlib.KeyS},
	"T":       {Key: glfwlib.KeyT},
	"U":       {Key: glfwlib.KeyU},
	"V":       {Key: glfwlib.KeyV},
	"W":       {Key: glfwlib.KeyW},
	"X":       {Key: glfwlib.KeyX},
	"Y":       {Key: glfwlib.KeyY},
	"Z":       {Key: glfwlib.KeyZ},
	"Up":      {Key: glfwlib.KeyUp},
	"Down":    {Key: glfwlib.KeyDown},
	"Left":    {Key: glfwlib.KeyLeft},
	"Right":   {Key: glfwlib.KeyRight},
	"Num0":    {Key: glfwlib.Key0},
	"Num1":    {Key: glfwlib.Key1},
	"Num2":    {Key: glfwlib.Key2},
	"Num3":    {Key: glfwlib.Key3},
	"Num4":    {Key: glfwlib.Key4},
	"Num5":    {Key: glfwlib.Key5},
	"Num6":    {Key: glfwlib.Key6},
	"Num7":    {Key: glfwlib.Key7},
	"Num8":    {Key: glfwlib.Key8},
	"Num9":    {Key: glfwlib.Key9},
	"Space":   {Key: glfwlib.KeySpace},
	"Enter":   {Key: glfwlib.KeyEnter},
	"Escape":  {Key: glfwlib.KeyEscape},
	"Tab":     {Key: glfwlib.KeyTab},
	"Shift":   {Key: glfwlib.KeyLeftShift},
	"Control": {Key: glfwlib.KeyLeftControl},
	"Alt":     {Key: glfwlib.KeyLeftAlt},
	"F1":      {Key: glfwlib.KeyF1},
	"F2":      {Key: glfwlib.KeyF2},
	"F3":      {Key: glfwlib.KeyF3},
	"F4":      {Key: glfwlib.KeyF4},
	"F5":      {Key: glfwlib.KeyF5},
	"F6":      {Key: glfwlib.KeyF6},
	"F7":      {Key: glfwlib.KeyF7},
	"F8":      {Key: glfwlib.KeyF8},
	"F9":      {Key: glfwlib.KeyF9},
	"F10":     {Key: glfwlib.KeyF10},
	"F11":     {Key: glfwlib.KeyF11},
	"F12":     {Key: glfwlib.KeyF12},
}
