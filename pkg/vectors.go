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

package vuelto

type Vector2D struct {
	X float32
	Y float32
}

type Vector3D struct {
	X float32
	Y float32
	Z float32
}

type Number interface {
	~int | ~int32 | ~int64 | ~float32 | ~float64
}

// Creates a new 2D vector with x and y values
func NewVector2D[T Number](x, y T) *Vector2D {
	return &Vector2D{
		X: float32(x),
		Y: float32(y),
	}
}

func (v2d *Vector2D) Pos() (float32, float32) {
	return v2d.X, v2d.Y
}

// Adds two 2D vectors together
func AddVector2D(v1, v2 Vector2D) *Vector2D {
	return &Vector2D{
		X: v1.X + v2.X,
		Y: v1.Y + v2.Y,
	}
}

// Subtracts two 2D vectors from each other
func SubtractVector2D(v1, v2 Vector2D) *Vector2D {
	return &Vector2D{
		X: v1.X - v2.X,
		Y: v1.Y - v2.Y,
	}
}

// Creates a new 3D vector with x, y and z values
func NewVector3D[T Number](x, y, z T) *Vector3D {
	return &Vector3D{
		X: float32(x),
		Y: float32(y),
		Z: float32(z),
	}
}

// Adds two 3D vectors together
func AddVector3D(v1, v2 Vector3D) *Vector3D {
	return &Vector3D{
		X: v1.X + v2.X,
		Y: v1.Y + v2.Y,
		Z: v1.Z + v2.Z,
	}
}

// Subtracts two 3D vectors from each other
func SubtractVector3D(v1, v2 Vector3D) *Vector3D {
	return &Vector3D{
		X: v1.X - v2.X,
		Y: v1.Y - v2.Y,
		Z: v1.Z - v2.Z,
	}
}
