/************************************************************************************************100
A simple struct for tracking two values of a a point

***************************************************************************************************/

package common

type Point struct {
	X int16
	Y int16
}

/* take numbers and set them as the point value */
func (p *Point) Set(x, y int16) {
	p.X = x
	p.Y = y
}

/* Move this point to another points location */
func (p *Point) Move(other Point) {
	p.X = other.X
	p.Y = other.Y
}

/* Test if this point has collided with another point */
func (p Point) Collition(other Point) bool {
	return (p.X == other.X) && (p.Y == other.Y)
}

func NewPoint(x, y int16) Point {
	return Point{X: x, Y: y}
}
