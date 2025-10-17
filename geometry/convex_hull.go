package main

import (
	"fmt"
	"math"
)

// Point represents a point in 2D space
type Point struct {
	X, Y float64
}

// Vector represents a vector in 2D space
type Vector struct {
	X, Y float64
}

// NewVector creates a vector from two points
func NewVector(from, to Point) Vector {
	return Vector{to.X - from.X, to.Y - from.Y}
}

// CrossProduct calculates the cross product of two vectors
// The cross product can be used to determine the orientation of points
func (v Vector) CrossProduct(other Vector) float64 {
	return v.X*other.Y - v.Y*other.X
}

// DotProduct calculates the dot product of two vectors
func (v Vector) DotProduct(other Vector) float64 {
	return v.X*other.X + v.Y*other.Y
}

// Length calculates the length (magnitude) of a vector
func (v Vector) Length() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

// Distance calculates the Euclidean distance between two points
func Distance(p1, p2 Point) float64 {
	dx := p1.X - p2.X
	dy := p1.Y - p2.Y
	return math.Sqrt(dx*dx + dy*dy)
}

// Orientation determines the orientation of three points
// Returns:
// 0 - colinear
// 1 - clockwise
// 2 - counterclockwise
func Orientation(p, q, r Point) int {
	// Calculate the cross product of vectors pq and qr
	val := (q.Y-p.Y)*(r.X-q.X) - (q.X-p.X)*(r.Y-q.Y)

	if val == 0 {
		return 0 // colinear
	} else if val > 0 {
		return 1 // clockwise
	} else {
		return 2 // counterclockwise
	}
}

// ConvexHull computes the convex hull of a set of points using Graham Scan algorithm
// Time Complexity: O(n log n)
// Space Complexity: O(n)
func ConvexHull(points []Point) []Point {
	n := len(points)

	// Handle edge cases
	if n < 3 {
		return points
	}

	// Find the bottom-most point (or left-most in case of tie)
	l := 0
	for i := 1; i < n; i++ {
		if points[i].Y < points[l].Y || (points[i].Y == points[l].Y && points[i].X < points[l].X) {
			l = i
		}
	}

	// Create an array of indices to sort points by polar angle
	indices := make([]int, n)
	for i := range indices {
		indices[i] = i
	}

	// Sort points by polar angle with respect to the bottom-most point
	pivot := points[l]
	for i := 1; i < n; i++ {
		for j := i; j > 0 && compareAngle(pivot, points[indices[j-1]], points[indices[j]]) > 0; j-- {
			indices[j], indices[j-1] = indices[j-1], indices[j]
		}
	}

	// If two or more points make same angle with pivot,
	// remove all but the farthest point
	m := 1 // Initialize size of modified array
	for i := 1; i < n; i++ {
		// Keep removing i while angle of i and i+1 is same with respect to pivot
		for i < n-1 && Orientation(pivot, points[indices[i]], points[indices[i+1]]) == 0 {
			i++
		}
		indices[m] = indices[i]
		m++
	}

	// If modified array of points has less than 3 points, convex hull is not possible
	if m < 3 {
		result := make([]Point, m)
		for i := 0; i < m; i++ {
			result[i] = points[indices[i]]
		}
		return result
	}

	// Create a stack and push first three points
	hull := make([]Point, 0, m)
	hull = append(hull, points[indices[0]], points[indices[1]], points[indices[2]])

	// Process remaining n-3 points
	for i := 3; i < m; i++ {
		// Keep removing the top while the angle formed by points next-to-top,
		// top, and points[indices[i]] makes a non-left turn
		for len(hull) > 1 && Orientation(hull[len(hull)-2], hull[len(hull)-1], points[indices[i]]) != 2 {
			hull = hull[:len(hull)-1]
		}
		hull = append(hull, points[indices[i]])
	}

	return hull
}

// compareAngle compares the polar angles of two points with respect to a pivot
func compareAngle(pivot, a, b Point) int {
	orientation := Orientation(pivot, a, b)
	if orientation == 0 {
		// If points are colinear, the closer one comes first
		distA := Distance(pivot, a)
		distB := Distance(pivot, b)
		if distA < distB {
			return -1
		} else if distA > distB {
			return 1
		} else {
			return 0
		}
	} else if orientation == 2 {
		return -1 // a comes before b (counterclockwise)
	} else {
		return 1 // b comes before a (clockwise)
	}
}

// Line represents a line in 2D space using the equation ax + by + c = 0
type Line struct {
	A, B, C float64
}

// NewLineFromPoints creates a line passing through two points
func NewLineFromPoints(p1, p2 Point) Line {
	// Line equation: (y - y1) = ((y2 - y1)/(x2 - x1)) * (x - x1)
	// Rearranging: (y2-y1)x - (x2-x1)y + (x2-x1)y1 - (y2-y1)x1 = 0
	// So: a = y2-y1, b = x1-x2, c = (x2-x1)y1 - (y2-y1)x1
	a := p2.Y - p1.Y
	b := p1.X - p2.X
	c := (p2.X-p1.X)*p1.Y - (p2.Y-p1.Y)*p1.X
	return Line{a, b, c}
}

// LineIntersection finds the intersection point of two lines
// Returns the intersection point and a boolean indicating if intersection exists
func LineIntersection(l1, l2 Line) (Point, bool) {
	// Using Cramer's rule to solve the system of linear equations:
	// l1.A * x + l1.B * y = -l1.C
	// l2.A * x + l2.B * y = -l2.C

	det := l1.A*l2.B - l2.A*l1.B

	// If determinant is zero, lines are parallel
	if math.Abs(det) < 1e-9 {
		return Point{}, false
	}

	x := (l1.B*l2.C - l2.B*l1.C) / det
	y := (l2.A*l1.C - l1.A*l2.C) / det

	return Point{x, y}, true
}

// PointInPolygon determines if a point is inside a polygon using ray casting algorithm
// Time Complexity: O(n) where n is the number of vertices
// Space Complexity: O(1)
func PointInPolygon(point Point, polygon []Point) bool {
	n := len(polygon)

	// Handle edge cases
	if n < 3 {
		return false
	}

	// Create a point for line segment from point to infinity
	// We'll use a large x coordinate for the "infinity" point
	infPoint := Point{10000.0, point.Y}

	// Count intersections of the above line with sides of polygon
	count := 0
	i := 0

	for {
		next := (i + 1) % n

		// Check if the line segment from 'point' to 'infPoint' intersects
		// with the line segment from 'polygon[i]' to 'polygon[next]'
		if doIntersect(polygon[i], polygon[next], point, infPoint) {
			// If the point 'point' is colinear with line segment 'i-next',
			// then check if it lies on segment. If it lies, return true,
			// otherwise false
			if Orientation(polygon[i], point, polygon[next]) == 0 {
				return onSegment(polygon[i], point, polygon[next])
			}

			count++
		}

		i = next
		if i == 0 {
			break
		}
	}

	// Return true if count is odd, false otherwise
	return count%2 == 1
}

// onSegment checks if point q lies on line segment pr
func onSegment(p, q, r Point) bool {
	return q.X <= math.Max(p.X, r.X) && q.X >= math.Min(p.X, r.X) &&
		q.Y <= math.Max(p.Y, r.Y) && q.Y >= math.Min(p.Y, r.Y)
}

// doIntersect checks if line segment p1q1 and p2q2 intersect
func doIntersect(p1, q1, p2, q2 Point) bool {
	// Find the four orientations needed for general and special cases
	o1 := Orientation(p1, q1, p2)
	o2 := Orientation(p1, q1, q2)
	o3 := Orientation(p2, q2, p1)
	o4 := Orientation(p2, q2, q1)

	// General case
	if o1 != o2 && o3 != o4 {
		return true
	}

	// Special cases
	// p1, q1 and p2 are colinear and p2 lies on segment p1q1
	if o1 == 0 && onSegment(p1, p2, q1) {
		return true
	}

	// p1, q1 and q2 are colinear and q2 lies on segment p1q1
	if o2 == 0 && onSegment(p1, q2, q1) {
		return true
	}

	// p2, q2 and p1 are colinear and p1 lies on segment p2q2
	if o3 == 0 && onSegment(p2, p1, q2) {
		return true
	}

	// p2, q2 and q1 are colinear and q1 lies on segment p2q2
	if o4 == 0 && onSegment(p2, q1, q2) {
		return true
	}

	return false
}

func main() {
	// Test cases for distance calculation
	fmt.Println("Distance Calculation:")
	fmt.Println("====================")
	p1 := Point{0, 0}
	p2 := Point{3, 4}
	dist := Distance(p1, p2)
	fmt.Printf("Distance between %v and %v: %.2f\n", p1, p2, dist)

	// Test cases for orientation
	fmt.Println("\nPoint Orientation:")
	fmt.Println("=================")
	points := []Point{{0, 0}, {4, 4}, {1, 2}}
	orientation := Orientation(points[0], points[1], points[2])
	orientationStr := []string{"colinear", "clockwise", "counterclockwise"}
	fmt.Printf("Orientation of %v, %v, %v: %s\n", points[0], points[1], points[2], orientationStr[orientation])

	// Test cases for convex hull
	fmt.Println("\nConvex Hull:")
	fmt.Println("============")
	hullPoints := []Point{{0, 3}, {1, 1}, {2, 2}, {4, 4}, {0, 0}, {1, 2}, {3, 1}, {3, 3}}
	hull := ConvexHull(hullPoints)
	fmt.Printf("Points: %v\n", hullPoints)
	fmt.Printf("Convex Hull: %v\n", hull)

	// Test cases for line intersection
	fmt.Println("\nLine Intersection:")
	fmt.Println("=================")
	line1 := NewLineFromPoints(Point{0, 0}, Point{1, 1})
	line2 := NewLineFromPoints(Point{0, 1}, Point{1, 0})
	intersection, exists := LineIntersection(line1, line2)
	if exists {
		fmt.Printf("Line 1: %vx + %vy + %v = 0\n", line1.A, line1.B, line1.C)
		fmt.Printf("Line 2: %vx + %vy + %v = 0\n", line2.A, line2.B, line2.C)
		fmt.Printf("Intersection: %v\n", intersection)
	} else {
		fmt.Println("Lines are parallel, no intersection")
	}

	// Test cases for point in polygon
	fmt.Println("\nPoint in Polygon:")
	fmt.Println("=================")
	// Square polygon
	square := []Point{{0, 0}, {0, 2}, {2, 2}, {2, 0}}
	testPoint1 := Point{1, 1} // Inside
	testPoint2 := Point{3, 3} // Outside
	inside1 := PointInPolygon(testPoint1, square)
	inside2 := PointInPolygon(testPoint2, square)
	fmt.Printf("Square vertices: %v\n", square)
	fmt.Printf("Point %v is inside: %t\n", testPoint1, inside1)
	fmt.Printf("Point %v is inside: %t\n", testPoint2, inside2)

	// Detailed explanation
	fmt.Println("\nDetailed explanation:")
	fmt.Println("1. Distance: Euclidean distance between two points in 2D space")
	fmt.Println("2. Orientation: Determining if three points are colinear, clockwise, or counterclockwise")
	fmt.Println("3. Convex Hull: Graham Scan algorithm to find the smallest convex polygon containing all points")
	fmt.Println("4. Line Intersection: Using Cramer's rule to find intersection of two lines")
	fmt.Println("5. Point in Polygon: Ray casting algorithm to determine if a point is inside a polygon")
}
