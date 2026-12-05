package evaltest

import (
	"fmt"
)

// This package is used for quasigo testing.

type Foo struct {
	Prefix string
}

func (foo *Foo) String() string { return foo.Prefix }

func (foo *Foo) Method1(x int) string { return foo.Prefix + fmt.Sprint(x) }

func NewFoo(prefix string) *Foo { return &Foo{Prefix: prefix} }

func NilEface() any { return nil }

func NilFoo() *Foo { return nil }

func NilFooAsEface() any { return (*Foo)(nil) }

type FooPair struct {
	first  *Foo
	second *Foo
}

func NewFooPair(x, y *Foo) *FooPair {
	return &FooPair{first: x, second: y}
}

func (p *FooPair) SetFirst(x *Foo) { p.first = x }

func (p *FooPair) SetFirstPrefix(s string) { p.first.Prefix = s }

func (p *FooPair) Get(key string) *Foo {
	if key == "first" {
		return p.first
	}
	if key == "second" {
		return p.second
	}
	return nil
}

func (p *FooPair) First() *Foo  { return p.first }
func (p *FooPair) Second() *Foo { return p.second }

type Point struct {
	X int
	Y int
}

func NewPoint(x, y int) *Point {
	return &Point{X: x, Y: y}
}

func NewStrings() []string { return []string{"a", "b"} }

func NewPoints(n int) []*Point {
	points := make([]*Point, n)
	for i := range points {
		points[i] = &Point{X: i, Y: i * 10}
	}
	return points
}

// Digits folds xs into a single number: the result depends
// on both the values and their order, 0 is returned for an empty xs.
func Digits(xs ...int) int {
	result := 0
	for _, x := range xs {
		result = result*10 + x
	}
	return result
}

// SumX returns the sum of the X fields, nil elements are skipped.
func SumX(points []*Point) int {
	sum := 0
	for _, p := range points {
		if p != nil {
			sum += p.X
		}
	}
	return sum
}

// The generic funcs below are bound as natives for some instantiations.

func If[T any](cond bool, onTrue, onFalse T) T {
	if cond {
		return onTrue
	}
	return onFalse
}

func Len[T any](xs []T) int { return len(xs) }

func Describe[K comparable, V any](k K, v V) string {
	return fmt.Sprintf("%v=%v", k, v)
}
