// Package shapes models geometric shapes behind one interface (Exercise 2).
package shapes

import (
	"fmt"
	"math"
)

// Shape is implemented by every shape in this package (S1).
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rectangle has a width and a height (S2).
type Rectangle struct {
	Width, Height float64
}

// Circle has a radius (S2).
type Circle struct {
	Radius float64
}

// Square has one side length (S2).
type Square struct {
	Side float64
}

// Triangle has three side lengths (S2).
type Triangle struct {
	SideA, SideB, SideC float64
}

// Area returns the area of the rectangle.
func (r Rectangle) Area() float64 { return r.Width * r.Height }

// Perimeter returns the perimeter of the rectangle.
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

// Area returns the area of the circle.
func (c Circle) Area() float64 { return math.Pi * c.Radius * c.Radius }

// Perimeter returns the circumference of the circle.
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

// Area returns the area of the square.
func (s Square) Area() float64 { return s.Side * s.Side }

// Perimeter returns the perimeter of the square.
func (s Square) Perimeter() float64 { return 4 * s.Side }

// Area uses Heron's formula: sqrt(s(s-a)(s-b)(s-c)), s = half the perimeter.
func (t Triangle) Area() float64 {
	semiPerimeter := t.Perimeter() / 2
	return math.Sqrt(semiPerimeter *
		(semiPerimeter - t.SideA) *
		(semiPerimeter - t.SideB) *
		(semiPerimeter - t.SideC))
}

// Perimeter returns the sum of the three sides.
func (t Triangle) Perimeter() float64 { return t.SideA + t.SideB + t.SideC }

// shapeName returns the type name of a shape for printing.
func shapeName(s Shape) string {
	switch s.(type) {
	case Rectangle:
		return "Rectangle"
	case Circle:
		return "Circle"
	case Square:
		return "Square"
	case Triangle:
		return "Triangle"
	default:
		return "Unknown"
	}
}

// Run stores one of each shape in a []Shape and prints them in a loop (S3).
func Run() {
	allShapes := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	fmt.Println()
	fmt.Println("=== Shapes ===")
	for _, s := range allShapes {
		fmt.Printf("%-10s  area: %-8.2f  perimeter: %.2f\n",
			shapeName(s), s.Area(), s.Perimeter())
	}
}
