package main

type Point struct{}
type Count int

func main() {
	var i int
	var b bool
	var f float64
	var by byte
	var s string
	var p *Point
	var xs []int
	var value any
	var count Count

	println(i)
	println(b)
	println(f)
	println(int(by))
	println(s)
	println(p == nil)
	println(len(xs))
	println(cap(xs))
	println(value == nil)
	println(int(count))

	count = 42
	println(int(count))

	outer := 10
	{
		var outer int
		println(outer)
	}
	println(outer)

	var n int
	n++
	println(n)
}
