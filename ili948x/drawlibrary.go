//go:build tinygo

// The starting point for this code was https://github.com/inindev/ili948x
// but it's been heavily modified to the point where it shares little in common
// with the original.  Some changes:
//
// 1) Use RGB565 instead of RGB666 for faster screen updates
// 2) Introduce compatbility with the tinygo displayer interface
// 3) Add RGB565 and Bitmap for efficient (basically direct) pixel operations.
package ili948x

import (
	//"image/color"

	//"machine"
	"math"
	//"time"

	"github.com/jceaser/picocalc-common/common"

	//"tinygo.org/x/drivers/pixel"
)

func (disp *Ili948x) DrawArrow(from, to common.Point, c RGB565) {
	dx := float64(to.X) - float64(from.X)
	dy := float64(to.Y) - float64(from.Y)
	length := math.Sqrt(dx*dx + dy*dy)
	if length == 0 {
		return
	}

	headHeight := 10.0
	if headHeight > length/2 {
		headHeight = length / 2
	}

	ux := dx / length
	uy := dy / length

	baseX := float64(to.X) - ux*headHeight
	baseY := float64(to.Y) - uy*headHeight

	// An equilateral triangle's half-base is its height / sqrt(3).
	halfBase := headHeight / math.Sqrt(3)
	perpX := -uy
	perpY := ux

	left := common.Point{
		X: int16(math.Round(baseX + perpX*halfBase)),
		Y: int16(math.Round(baseY + perpY*halfBase)),
	}
	right := common.Point{
		X: int16(math.Round(baseX - perpX*halfBase)),
		Y: int16(math.Round(baseY - perpY*halfBase)),
	}
	base := common.Point{
		X: int16(math.Round(baseX)),
		Y: int16(math.Round(baseY)),
	}

	disp.DrawLine(from, base, c)
	disp.FillTriangle(to, left, right, c)
}

/*
example: display.DrawHashMark(center, 130, 90, 12, ili948x.WHITE)
*/
func (disp *Ili948x) DrawHashMark(
	center common.Point,
	radius int16,
	angleDegrees float64,
	length int16,
	c RGB565,
) {
	if radius < 0 || length <= 0 {
		return
	}
	if length > radius {
		length = radius
	}

	angle := angleDegrees * math.Pi / 180.0
	sinAngle := math.Sin(angle)
	cosAngle := math.Cos(angle)

	outerRadius := float64(radius)
	innerRadius := float64(radius - length)

	outer := common.Point{
		X: int16(math.Round(float64(center.X) + outerRadius*sinAngle)),
		Y: int16(math.Round(float64(center.Y) - outerRadius*cosAngle)),
	}
	inner := common.Point{
		X: int16(math.Round(float64(center.X) + innerRadius*sinAngle)),
		Y: int16(math.Round(float64(center.Y) - innerRadius*cosAngle)),
	}

	disp.DrawLine(inner, outer, c)
}


func (disp *Ili948x) DrawHashMarkTangant(
	center common.Point,
	radius int16,
	angleDegrees float64,
	length int16,
	c RGB565,
) {
	if radius < 0 || length <= 0 {
		return
	}

	angle := angleDegrees * math.Pi / 180.0
	sinAngle := math.Sin(angle)
	cosAngle := math.Cos(angle)

	// Midpoint of the mark on the clock face.
	midX := float64(center.X) + float64(radius)*sinAngle
	midY := float64(center.Y) - float64(radius)*cosAngle

	// A tangent is perpendicular to the radius.
	halfLength := float64(length) / 2.0
	dx := halfLength * cosAngle
	dy := halfLength * sinAngle

	p1 := common.Point{
		X: int16(math.Round(midX - dx)),
		Y: int16(math.Round(midY - dy)),
	}
	p2 := common.Point{
		X: int16(math.Round(midX + dx)),
		Y: int16(math.Round(midY + dy)),
	}

	disp.DrawLine(p1, p2, c)
}
