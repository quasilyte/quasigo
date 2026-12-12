package main

import "github.com/quasilyte/quasigo/internal/evaltest"

func main() {
	testStringSlices()
	testPointerSlices()
	testPointerSlices2()
}

func testStringSlices() {
	println("string make len")
	a := make([]string, 2)
	println(len(a))
	println(cap(a))
	println(a[0])
	println(a[1])

	a[0] = "hello"
	a[1] = "world"
	for i, s := range a {
		println(i)
		println(s)
	}

	println("string make len cap")
	b := make([]string, 1, 3)
	b[0] = "first"
	println(len(b))
	println(cap(b))

	println("string append within capacity")
	b = append(b, "second")
	b = append(b, "third")
	println(len(b))
	println(cap(b))
	for _, s := range b {
		println(s)
	}

	println("string append with growth")
	b = append(b, "fourth")
	println(len(b))
	println(cap(b))
	for _, s := range b {
		println(s)
	}

	println("string append zero capacity")
	c := make([]string, 0)
	c = append(c, "a")
	c = append(c, "bbbb")
	c = append(c, "")
	println(len(c))
	println(cap(c))
	for i, s := range c {
		println(i)
		println(s)
	}

	println("string overwrite")
	c[1] = "changed"
	for _, s := range c {
		println(s)
	}

	println("string range value copy")
	for _, s := range c {
		s = "modified"
		println(s)
	}
	println(c[0])
	println(c[1])
	println(c[2])

	println("nil string slice")
	var empty []string
	println(len(empty))
	println(cap(empty))
	for _, s := range empty {
		println(s)
	}
}

//go:noinline
func makePointSlice(length int) []*evaltest.Point {
	return make([]*evaltest.Point, length)
}

func testPointerSlices() {
	pool := evaltest.NewPoints(6)

	println("pointer make len")
	a := make([]*evaltest.Point, 2)
	println(len(a))
	println(cap(a))
	println(a[0] == nil)
	println(a[1] == nil)

	a[0] = pool[0]
	a[1] = pool[1]
	for i, p := range a {
		println(i)
		println(p.X)
		println(p.Y)
	}

	println("pointer make len cap")
	b := make([]*evaltest.Point, 1, 3)
	b[0] = pool[2]
	println(len(b))
	println(cap(b))

	println("pointer append within capacity")
	b = append(b, pool[3])
	b = append(b, pool[4])
	println(len(b))
	println(cap(b))
	for i, p := range b {
		println(i)
		println(p.X)
	}

	println("pointer append with growth")
	b = append(b, pool[5])
	println(len(b))
	println(cap(b))
	for _, p := range b {
		println(p.X)
	}

	println("pointer append zero capacity")
	c := makePointSlice(0)
	println(len(c))
	println(cap(c))
	c = append(c, pool[0])
	c = append(c, pool[1])
	c = append(c, pool[0])
	c = append(c, pool[1])
	println(len(c))
	println(cap(c))
	for _, p := range c {
		println(p.X)
	}

	println("pointer overwrite")
	c[1] = pool[4]
	for _, p := range c {
		println(p.X)
	}

	println("pointer nil elements")
	d := make([]*evaltest.Point, 2)
	d[1] = pool[3]
	for i, p := range d {
		if p == nil {
			println(i)
		} else {
			println(p.X)
		}
	}

	println("nil pointer slice")
	var empty []*evaltest.Point
	println(len(empty))
	println(cap(empty))
	for _, p := range empty {
		println(p == nil)
	}
}

func testPointerSlices2() {
	println("native pointer slice")
	points := evaltest.NewPoints(3)
	println(len(points))
	println(cap(points))

	for i, p := range points {
		println(i)
		println(p.X)
		println(p.Y)
	}

	println("native pointer append")
	extra := evaltest.NewPoints(2)
	points = append(points, extra[0])
	points = append(points, extra[1])
	println(len(points))
	println(cap(points))

	for _, p := range points {
		println(p.X)
	}

	println("native pointer append growth")
	points = append(points, extra[0])
	println(len(points))
	println(cap(points))
	points = append(points, extra[0])
	println(len(points))
	println(cap(points))
	points = append(points, extra[0])
	println(len(points))
	println(cap(points))
	for _, p := range points {
		println(p.X)
	}

	println("native pointer overwrite")
	points[0] = extra[1]
	println(points[0].X)
}
