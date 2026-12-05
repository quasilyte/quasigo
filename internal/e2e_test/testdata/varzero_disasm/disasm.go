package varzerodisasm

//test:disasm_both
// varzerodisasm.varZero code=6 frame=24 (1 slots: 0 params, 1 locals)
//   Zero temp0
//   IntInc temp0
//   ReturnScalar temp0
func varZero() int {
	var x int
	x++
	return x
}

//test:disasm_both
// varzerodisasm.shortZero code=6 frame=24 (1 slots: 0 params, 1 locals)
//   Zero temp0
//   IntInc temp0
//   ReturnScalar temp0
func shortZero() int {
	x := 0
	x++
	return x
}
