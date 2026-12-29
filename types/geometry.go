package types

import (
	"math"
)

// Vector3 is a position or direction.
type Vector3 struct{ X, Y, Z float64 }

func (v Vector3) GetX() float64      { return v.X }
func (v Vector3) GetY() float64      { return v.Y }
func (v Vector3) GetZ() float64      { return v.Z }
func (v Vector3) GetFloorX() int64   { return int64(math.Floor(v.X)) }
func (v Vector3) GetFloorY() int64   { return int64(math.Floor(v.Y)) }
func (v Vector3) GetFloorZ() int64   { return int64(math.Floor(v.Z)) }
func (v Vector3) AsVector3() Vector3 { return v }

// Vector2 is a direction or a position on the ground.
type Vector2 struct{ X, Y float64 }

func (v Vector2) GetX() float64 { return v.X }
func (v Vector2) GetY() float64 { return v.Y }

// Color is a colour with transparency.
type Color struct{ R, G, B, A uint8 }

// Color_New creates a colour. The transparency is optional.
func Color_New(r, g, b int64, a ...int64) Color {
	c := Color{uint8(r), uint8(g), uint8(b), 255}
	if len(a) > 0 {
		c.A = uint8(a[0])
	}
	return c
}
func Color_FromARGB(v int64) Color {
	return Color{uint8(v >> 16), uint8(v >> 8), uint8(v), uint8(v >> 24)}
}
func Color_FromRGBA(v int64) Color {
	return Color{uint8(v >> 24), uint8(v >> 16), uint8(v >> 8), uint8(v)}
}
func (c Color) ToARGB() int64 { return int64(c.A)<<24 | int64(c.R)<<16 | int64(c.G)<<8 | int64(c.B) }
func (c Color) ToRGBA() int64 { return int64(c.R)<<24 | int64(c.G)<<16 | int64(c.B)<<8 | int64(c.A) }
func (c Color) GetR() int64   { return int64(c.R) }
func (c Color) GetG() int64   { return int64(c.G) }
func (c Color) GetB() int64   { return int64(c.B) }
func (c Color) GetA() int64   { return int64(c.A) }
