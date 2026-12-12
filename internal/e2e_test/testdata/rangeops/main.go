package main

import "github.com/quasilyte/quasigo/internal/evaltest"

func main() {
	ints := make([]int, 3)
	ints[0] = 4
	ints[1] = 5
	ints[2] = 6

	println("values")
	for _, x := range ints {
		println(x)
	}

	println("indices")
	for i := range ints {
		println(i)
	}

	println("index and value")
	for i, x := range ints {
		println(i*10 + x)
	}

	println("value only with continue")
	for _, x := range ints {
		if x == 5 {
			continue
		}
		println(x)
	}

	println("value only with break")
	for _, x := range ints {
		if x == 5 {
			break
		}
		println(x)
	}

	println("write to range value")
	for _, x := range ints {
		println(x)
		x = 99
	}
	for i := range ints {
		{
			i := 99
			i++
			println(i * 10)
		}
		println(i)
	}

	println("assign value only")
	assignedValue := -1
	for _, assignedValue = range ints {
		println(assignedValue)
		assignedValue = 99
	}
	println(assignedValue)

	println("write to range index")
	for i := range ints {
		println(i)
		i = 99
	}

	println("write to assigned range variables")
	writeIndex := -1
	writeValue := -1
	for writeIndex, writeValue = range ints {
		println(writeIndex*10 + writeValue)
		writeIndex = 99
		writeValue = 99
	}
	println(writeIndex)
	println(writeValue)

	println("no variables")
	for range ints {
		println("tick")
	}

	println("assignment to existing variables")
	unusedIndex := 0
	unusedValue := 0
	for unusedIndex, unusedValue = range ints {
		println(unusedIndex + unusedValue)
	}
	println(unusedIndex)
	println(unusedValue)

	println("assign index only")
	index := -1
	for index = range ints {
		println(index)
	}
	println(index)

	println("read-only range index")
	for i := range ints {
		println(i)
	}

	println("blank variables")
	for _, _ = range ints {
		println("blank")
	}

	println("break")
	for i, x := range ints {
		if i == 1 {
			break
		}
		println(x)
	}

	println("range expression before declaration")
	for ints := range ints {
		println(ints)
	}

	println("range source snapshot")
	values := ints
	for i, x := range values {
		if i == 0 {
			values = nil
		}
		println(x)
	}

	println("value-only range source snapshot")
	snapshot := ints
	for _, x := range snapshot {
		snapshot = nil
		println(x)
	}

	println("nested loops")
	for i := range ints {
		for j := range ints {
			if j == 1 {
				break
			}
			println(i*10 + j)
		}
	}

	println("string slice")
	sslice := make([]string, 0, 2)
	sslice = append(sslice, "a")
	sslice = append(sslice, "bbbb")
	for _, s := range sslice {
		println(s)
	}

	println("pointer slice value only")
	for _, p := range evaltest.NewPoints(2) {
		println(p.X)
	}

	println("pointer slice from native result")
	sum := 0
	for i, p := range evaltest.NewPoints(3) {
		if p != nil {
			println(i*100 + p.X + p.Y)
			sum += p.X
		}
	}
	println(sum)

	println("float slice")
	floats := make([]float64, 2)
	floats[0] = 1.5
	floats[1] = 2.5
	floatSum := 0
	for _, x := range floats {
		floatSum += int(x)
	}
	println(floatSum)

	println("bool slice")
	bools := make([]bool, 2)
	bools[0] = true
	bools[1] = false
	for _, x := range bools {
		println(x)
	}

	println("byte slice")
	bytes := make([]byte, 2)
	bytes[0] = 7
	bytes[1] = 8
	for i, b := range bytes {
		println(i + int(b))
	}

	println("empty value-only slice")
	var empty []int
	for _, x := range empty {
		println(x)
	}

	println("empty slice")
	for range empty {
		println("unexpected")
	}
}
