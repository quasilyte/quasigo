package rangedisasm

//test:disasm_both
// rangedisasm.rangeSum code=22 frame=120 (5 slots: 1 params, 4 locals)
//   Zero temp0
//   Move temp1 = xs
//   Zero temp3
//   Jump L0
// L1:
//   IntAdd64 temp0 = temp0 temp2
// L0:
//   RangeNextScalar64 temp2 = temp1 temp3 L1
//   ReturnScalar temp0
func rangeSum(xs []int) int {
	sum := 0
	for _, x := range xs {
		sum += x
	}
	return sum
}

//test:disasm
// rangedisasm.forSum code=33 frame=144 (6 slots: 1 params, 5 locals)
//   Zero temp0
//   Move temp1 = xs
//   Zero temp2
//   Jump L0
// L1:
//   SliceIndexScalar64 temp3 = temp1 temp2
//   IntAdd64 temp0 = temp0 temp3
//   IntInc temp2
// L0:
//   Move temp4 = temp1
//   IntLt temp3 = temp2 temp4
//   JumpNotZero L1 temp3
//   ReturnScalar temp0
//test:disasm_opt
// rangedisasm.forSum code=30 frame=120 (5 slots: 1 params, 4 locals)
//   Zero temp0
//   Move temp1 = xs
//   Zero temp2
//   Jump L0
// L1:
//   SliceIndexScalar64 temp3 = temp1 temp2
//   IntAdd64 temp0 = temp0 temp3
//   IntInc temp2
// L0:
//   IntLt temp3 = temp2 temp1
//   JumpNotZero L1 temp3
//   ReturnScalar temp0
func forSum(xs []int) int {
	sum := 0
	slice := xs
	for i := 0; i < len(slice); i++ {
		x := slice[i]
		sum += x
	}
	return sum
}

//test:disasm_both
// rangedisasm.rangeIndexSum code=29 frame=144 (6 slots: 1 params, 5 locals)
//   Zero temp0
//   Move temp1 = xs
//   Zero temp3
//   Jump L0
// L1:
//   Move temp2 = temp3
//   IntAdd64 temp0 = temp0 temp2
//   IntInc temp3
// L0:
//   IntLt temp4 = temp3 temp1
//   JumpNotZero L1 temp4
//   ReturnScalar temp0
func rangeIndexSum(xs []int) int {
	sum := 0
	for i := range xs {
		sum += i
	}
	return sum
}

//test:disasm
// rangedisasm.forIndexSum code=29 frame=144 (6 slots: 1 params, 5 locals)
//   Zero temp0
//   Move temp1 = xs
//   Zero temp2
//   Jump L0
// L1:
//   IntAdd64 temp0 = temp0 temp2
//   IntInc temp2
// L0:
//   Move temp4 = temp1
//   IntLt temp3 = temp2 temp4
//   JumpNotZero L1 temp3
//   ReturnScalar temp0
//test:disasm_opt
// rangedisasm.forIndexSum code=26 frame=120 (5 slots: 1 params, 4 locals)
//   Zero temp0
//   Move temp1 = xs
//   Zero temp2
//   Jump L0
// L1:
//   IntAdd64 temp0 = temp0 temp2
//   IntInc temp2
// L0:
//   IntLt temp3 = temp2 temp1
//   JumpNotZero L1 temp3
//   ReturnScalar temp0
func forIndexSum(xs []int) int {
	sum := 0
	slice := xs
	for i := 0; i < len(slice); i++ {
		sum += i
	}
	return sum
}
