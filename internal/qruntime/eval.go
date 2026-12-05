package qruntime

import (
	"fmt"

	"github.com/quasilyte/quasigo/internal/bytecode"
)

//go:noinline
func panicStackOverflow(srcFunc, dstFunc *Func) {
	panic(fmt.Sprintf("can't call %s -> %s: stack overflow", srcFunc.Name, dstFunc.Name))
}

//go:noinline
func panicStackOverflowRecur(fn *Func) {
	panic(fmt.Sprintf("can't recursively call %s: stack overflow", fn.Name))
}

func eval(env *EvalEnv, fn *Func, slotptr *Slot) {
	codeptr := fn.Codeptr

	for {
		switch op := bytecode.Op(*codeptr); op {
		case bytecode.OpLoadStrConst:
			dstslot, constindex := unpack8x2(codeptr, 1)
			getslot(slotptr, dstslot).SetString(fn.StrConstants[constindex])
			codeptr = ptradd(codeptr, 3)
		case bytecode.OpLoadScalarConst:
			dstslot, constindex := unpack8x2(codeptr, 1)
			getslot(slotptr, dstslot).Scalar = fn.ScalarConstants[constindex]
			codeptr = ptradd(codeptr, 3)

		case bytecode.OpZero:
			dstslot := unpack8(codeptr, 1)
			*getslot(slotptr, dstslot) = Slot{}
			codeptr = ptradd(codeptr, 2)
		case bytecode.OpMove:
			dstslot, srcslot := unpack8x2(codeptr, 1)
			*getslot(slotptr, dstslot) = *getslot(slotptr, srcslot)
			codeptr = ptradd(codeptr, 3)
		case bytecode.OpMove8:
			dstslot, srcslot := unpack8x2(codeptr, 1)
			getslot(slotptr, dstslot).SetByte(getslot(slotptr, srcslot).Byte())
			codeptr = ptradd(codeptr, 3)
		case bytecode.OpMoveResult2:
			dstslot := unpack8(codeptr, 1)
			*getslot(slotptr, dstslot) = env.result2
			codeptr = ptradd(codeptr, 2)

		case bytecode.OpCap:
			dstslot, srcslot := unpack8x2(codeptr, 1)
			getslot(slotptr, dstslot).Scalar = getslot(slotptr, srcslot).Scalar2
			codeptr = ptradd(codeptr, 3)

		case bytecode.OpStrIndex:
			dstslot, strslot, indexslot := unpack8x3(codeptr, 1)
			str := getslot(slotptr, strslot).String()
			index := getslot(slotptr, indexslot).Int()
			getslot(slotptr, dstslot).SetByte(str[index])
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpSliceIndexScalar8:
			dstslot, sliceslot, indexslot := unpack8x3(codeptr, 1)
			slice := *getslot(slotptr, sliceslot).Slice[byte]()
			index := getslot(slotptr, indexslot).Int()
			getslot(slotptr, dstslot).SetByte(slice[index])
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpSliceIndexScalar64:
			dstslot, sliceslot, indexslot := unpack8x3(codeptr, 1)
			slice := *getslot(slotptr, sliceslot).Slice[uint64]()
			index := getslot(slotptr, indexslot).Int()
			getslot(slotptr, dstslot).Scalar = slice[index]
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpSliceIndexStr:
			dstslot, sliceslot, indexslot := unpack8x3(codeptr, 1)
			slice := *getslot(slotptr, sliceslot).Slice[string]()
			index := getslot(slotptr, indexslot).Int()
			getslot(slotptr, dstslot).SetString(slice[index])
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpSliceIndexPtr:
			dstslot, sliceslot, indexslot := unpack8x3(codeptr, 1)
			slice := getslot(slotptr, sliceslot).ptrSlice()
			index := getslot(slotptr, indexslot).Int()
			getslot(slotptr, dstslot).ptr = slice[index]
			codeptr = ptradd(codeptr, 4)

		case bytecode.OpSliceSetScalar8:
			sliceslot, indexslot, valueslot := unpack8x3(codeptr, 1)
			slice := *getslot(slotptr, sliceslot).Slice[byte]()
			index := getslot(slotptr, indexslot).Int()
			slice[index] = byte(getslot(slotptr, valueslot).Scalar)
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpSliceSetScalar64:
			sliceslot, indexslot, valueslot := unpack8x3(codeptr, 1)
			slice := *getslot(slotptr, sliceslot).Slice[uint64]()
			index := getslot(slotptr, indexslot).Int()
			slice[index] = getslot(slotptr, valueslot).Scalar
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpSliceSetStr:
			sliceslot, indexslot, valueslot := unpack8x3(codeptr, 1)
			slice := *getslot(slotptr, sliceslot).Slice[string]()
			index := getslot(slotptr, indexslot).Int()
			slice[index] = getslot(slotptr, valueslot).String()
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpSliceSetPtr:
			sliceslot, indexslot, valueslot := unpack8x3(codeptr, 1)
			slice := getslot(slotptr, sliceslot).ptrSlice()
			index := getslot(slotptr, indexslot).Int()
			slice[index] = getslot(slotptr, valueslot).ptr
			codeptr = ptradd(codeptr, 4)

		case bytecode.OpBytesSliceFrom:
			dstslot, sliceslot, fromslot := unpack8x3(codeptr, 1)
			slice := *getslot(slotptr, sliceslot).Slice[byte]()
			from := getslot(slotptr, fromslot).Scalar
			*getslot(slotptr, dstslot).Slice[byte]() = slice[from:]
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpBytesSliceTo:
			dstslot, sliceslot, toslot := unpack8x3(codeptr, 1)
			slice := *getslot(slotptr, sliceslot).Slice[byte]()
			to := getslot(slotptr, toslot).Scalar
			*getslot(slotptr, dstslot).Slice[byte]() = slice[:to]
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpBytesSlice:
			dstslot, sliceslot, fromslot, toslot := unpack8x4(codeptr, 1)
			slice := *getslot(slotptr, sliceslot).Slice[byte]()
			from := getslot(slotptr, fromslot).Scalar
			to := getslot(slotptr, toslot).Scalar
			*getslot(slotptr, dstslot).Slice[byte]() = slice[from:to]
			codeptr = ptradd(codeptr, 5)

		case bytecode.OpStrSliceFrom:
			dstslot, strslot, fromslot := unpack8x3(codeptr, 1)
			str := getslot(slotptr, strslot).String()
			from := getslot(slotptr, fromslot).Scalar
			getslot(slotptr, dstslot).SetString(str[from:])
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpStrSliceTo:
			dstslot, strslot, toslot := unpack8x3(codeptr, 1)
			str := getslot(slotptr, strslot).String()
			to := getslot(slotptr, toslot).Scalar
			getslot(slotptr, dstslot).SetString(str[:to])
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpStrSlice:
			dstslot, strslot, fromslot, toslot := unpack8x4(codeptr, 1)
			str := getslot(slotptr, strslot).String()
			from := getslot(slotptr, fromslot).Scalar
			to := getslot(slotptr, toslot).Scalar
			getslot(slotptr, dstslot).SetString(str[from:to])
			codeptr = ptradd(codeptr, 5)

		case bytecode.OpNot:
			dstslot, srcslot := unpack8x2(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(!getslot(slotptr, srcslot).Bool())
			codeptr = ptradd(codeptr, 3)

		case bytecode.OpIsNil:
			dstslot, srcslot := unpack8x2(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(getslot(slotptr, srcslot).IsNil())
			codeptr = ptradd(codeptr, 3)
		case bytecode.OpIsNotNil:
			dstslot, srcslot := unpack8x2(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(!getslot(slotptr, srcslot).IsNil())
			codeptr = ptradd(codeptr, 3)
		case bytecode.OpIsNilInterface:
			dstslot, srcslot := unpack8x2(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(getslot(slotptr, srcslot).IsNilInterface())
			codeptr = ptradd(codeptr, 3)
		case bytecode.OpIsNotNilInterface:
			dstslot, srcslot := unpack8x2(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(!getslot(slotptr, srcslot).IsNilInterface())
			codeptr = ptradd(codeptr, 3)

		case bytecode.OpStrEq:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(getslot(slotptr, xslot).String() == getslot(slotptr, yslot).String())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpStrNotEq:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(getslot(slotptr, xslot).String() != getslot(slotptr, yslot).String())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpStrGt:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(getslot(slotptr, xslot).String() > getslot(slotptr, yslot).String())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpStrLt:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(getslot(slotptr, xslot).String() < getslot(slotptr, yslot).String())
			codeptr = ptradd(codeptr, 4)

		case bytecode.OpIntNeg:
			dstslot, xslot := unpack8x2(codeptr, 1)
			getslot(slotptr, dstslot).SetInt(-getslot(slotptr, xslot).Int())
			codeptr = ptradd(codeptr, 3)
		case bytecode.OpIntBitwiseNot:
			dstslot, xslot := unpack8x2(codeptr, 1)
			getslot(slotptr, dstslot).SetInt(^getslot(slotptr, xslot).Int())
			codeptr = ptradd(codeptr, 3)

		case bytecode.OpScalarEq:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(getslot(slotptr, xslot).Scalar == getslot(slotptr, yslot).Scalar)
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpScalarNotEq:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(getslot(slotptr, xslot).Scalar != getslot(slotptr, yslot).Scalar)
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntGt:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(getslot(slotptr, xslot).Int() > getslot(slotptr, yslot).Int())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntGtEq:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(getslot(slotptr, xslot).Int() >= getslot(slotptr, yslot).Int())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntLt:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(getslot(slotptr, xslot).Int() < getslot(slotptr, yslot).Int())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntLtEq:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(getslot(slotptr, xslot).Int() <= getslot(slotptr, yslot).Int())
			codeptr = ptradd(codeptr, 4)

		case bytecode.OpConcat:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetString(getslot(slotptr, xslot).String() + getslot(slotptr, yslot).String())
			codeptr = ptradd(codeptr, 4)

		case bytecode.OpIntOr:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetInt(getslot(slotptr, xslot).Int() | getslot(slotptr, yslot).Int())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntAnd:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).Scalar = getslot(slotptr, xslot).Scalar & getslot(slotptr, yslot).Scalar
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntAndNot:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).Scalar = getslot(slotptr, xslot).Scalar &^ getslot(slotptr, yslot).Scalar
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntLshift:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetInt(getslot(slotptr, xslot).Int() << getslot(slotptr, yslot).Int())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntRshift:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetInt(getslot(slotptr, xslot).Int() >> getslot(slotptr, yslot).Int())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntXor:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetInt(getslot(slotptr, xslot).Int() ^ getslot(slotptr, yslot).Int())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntAdd8:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetByte(getslot(slotptr, xslot).Byte() + getslot(slotptr, yslot).Byte())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntAdd64:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).Scalar = getslot(slotptr, xslot).Scalar + getslot(slotptr, yslot).Scalar
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntSub8:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetByte(getslot(slotptr, xslot).Byte() - getslot(slotptr, yslot).Byte())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntSub64:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).Scalar = getslot(slotptr, xslot).Scalar - getslot(slotptr, yslot).Scalar
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntMul8:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetByte(getslot(slotptr, xslot).Byte() * getslot(slotptr, yslot).Byte())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntMul64:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).Scalar = getslot(slotptr, xslot).Scalar * getslot(slotptr, yslot).Scalar
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntDiv:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetInt(getslot(slotptr, xslot).Int() / getslot(slotptr, yslot).Int())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpIntMod:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetInt(getslot(slotptr, xslot).Int() % getslot(slotptr, yslot).Int())
			codeptr = ptradd(codeptr, 4)

		case bytecode.OpIntInc:
			dstslot := unpack8(codeptr, 1)
			getslot(slotptr, dstslot).Scalar++
			codeptr = ptradd(codeptr, 2)
		case bytecode.OpIntDec:
			dstslot := unpack8(codeptr, 1)
			getslot(slotptr, dstslot).Scalar--
			codeptr = ptradd(codeptr, 2)

		case bytecode.OpJump:
			offset := unpack16(codeptr, 1)
			codeptr = ptradd(codeptr, offset)

		case bytecode.OpJumpTable:
			slot := unpack8(codeptr, 1)
			offset := (getslot(slotptr, slot).Int() * 3) + 2
			codeptr = ptradd(codeptr, offset)

		case bytecode.OpJumpZero:
			srcslot := unpack8(codeptr, 3)
			if getslot(slotptr, srcslot).Scalar == 0 {
				offset := unpack16(codeptr, 1)
				codeptr = ptradd(codeptr, offset)
			} else {
				codeptr = ptradd(codeptr, 4)
			}
		case bytecode.OpJumpNotZero:
			srcslot := unpack8(codeptr, 3)
			if getslot(slotptr, srcslot).Scalar != 0 {
				offset := unpack16(codeptr, 1)
				codeptr = ptradd(codeptr, offset)
			} else {
				codeptr = ptradd(codeptr, 4)
			}

		case bytecode.OpRangeNextScalar8:
			dstslot, sliceslot, indexslot := unpack8x3(codeptr, 1)
			slice := *getslot(slotptr, sliceslot).Slice[byte]()
			index := getslot(slotptr, indexslot).Int()
			if index < len(slice) {
				getslot(slotptr, dstslot).SetByte(slice[index])
				getslot(slotptr, indexslot).Scalar++
				codeptr = ptradd(codeptr, unpack16(codeptr, 4))
			} else {
				codeptr = ptradd(codeptr, 6)
			}
		case bytecode.OpRangeNextScalar64:
			dstslot, sliceslot, indexslot := unpack8x3(codeptr, 1)
			slice := *getslot(slotptr, sliceslot).Slice[uint64]()
			index := getslot(slotptr, indexslot).Int()
			if index < len(slice) {
				getslot(slotptr, dstslot).Scalar = slice[index]
				getslot(slotptr, indexslot).Scalar++
				codeptr = ptradd(codeptr, unpack16(codeptr, 4))
			} else {
				codeptr = ptradd(codeptr, 6)
			}
		case bytecode.OpRangeNextStr:
			dstslot, sliceslot, indexslot := unpack8x3(codeptr, 1)
			slice := *getslot(slotptr, sliceslot).Slice[string]()
			index := getslot(slotptr, indexslot).Int()
			if index < len(slice) {
				getslot(slotptr, dstslot).SetString(slice[index])
				getslot(slotptr, indexslot).Scalar++
				codeptr = ptradd(codeptr, unpack16(codeptr, 4))
			} else {
				codeptr = ptradd(codeptr, 6)
			}
		case bytecode.OpRangeNextPtr:
			dstslot, sliceslot, indexslot := unpack8x3(codeptr, 1)
			slice := getslot(slotptr, sliceslot).ptrSlice()
			index := getslot(slotptr, indexslot).Int()
			if index < len(slice) {
				getslot(slotptr, dstslot).ptr = slice[index]
				getslot(slotptr, indexslot).Scalar++
				codeptr = ptradd(codeptr, unpack16(codeptr, 4))
			} else {
				codeptr = ptradd(codeptr, 6)
			}

		case bytecode.OpCall:
			dstslot := unpack8(codeptr, 1)
			funcid := unpack16(codeptr, 2)
			callFunc := env.userFuncs[funcid]
			nextslot := nextFrameSlot(slotptr, fn.FrameSize)
			if !canAllocFrame(nextslot, env.slotend, callFunc.FrameSize) {
				panicStackOverflow(fn, callFunc)
			}
			eval(env, callFunc, nextslot)
			*getslot(slotptr, dstslot) = env.result
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpCallRecur:
			dstslot := unpack8(codeptr, 1)
			nextslot := nextFrameSlot(slotptr, fn.FrameSize)
			if !canAllocFrame(nextslot, env.slotend, fn.FrameSize) {
				panicStackOverflowRecur(fn)
			}
			eval(env, fn, nextslot)
			*getslot(slotptr, dstslot) = env.result
			codeptr = ptradd(codeptr, 2)
		case bytecode.OpCallRecurVoid:
			nextslot := nextFrameSlot(slotptr, fn.FrameSize)
			if !canAllocFrame(nextslot, env.slotend, fn.FrameSize) {
				panicStackOverflowRecur(fn)
			}
			eval(env, fn, nextslot)
			codeptr = ptradd(codeptr, 1)
		case bytecode.OpCallVoid:
			funcid := unpack16(codeptr, 1)
			callFunc := env.userFuncs[funcid]
			nextslot := nextFrameSlot(slotptr, fn.FrameSize)
			if !canAllocFrame(nextslot, env.slotend, callFunc.FrameSize) {
				panicStackOverflow(fn, callFunc)
			}
			eval(env, callFunc, nextslot)
			codeptr = ptradd(codeptr, 3)

		case bytecode.OpVariadicReset:
			env.vararg = env.vararg[:0]
			codeptr = ptradd(codeptr, 1)
		case bytecode.OpPushVariadicBoolArg:
			srcslot := unpack8(codeptr, 1)
			env.vararg = append(env.vararg, getslot(slotptr, srcslot).Bool())
			codeptr = ptradd(codeptr, 2)
		case bytecode.OpPushVariadicFloatArg:
			srcslot := unpack8(codeptr, 1)
			env.vararg = append(env.vararg, getslot(slotptr, srcslot).Float())
			codeptr = ptradd(codeptr, 2)
		case bytecode.OpPushVariadicScalarArg:
			srcslot := unpack8(codeptr, 1)
			env.vararg = append(env.vararg, getslot(slotptr, srcslot).Int())
			codeptr = ptradd(codeptr, 2)
		case bytecode.OpPushVariadicStrArg:
			srcslot := unpack8(codeptr, 1)
			env.vararg = append(env.vararg, getslot(slotptr, srcslot).String())
			codeptr = ptradd(codeptr, 2)
		case bytecode.OpPushVariadicInterfaceArg:
			srcslot := unpack8(codeptr, 1)
			env.vararg = append(env.vararg, getslot(slotptr, srcslot).Interface())
			codeptr = ptradd(codeptr, 2)
		case bytecode.OpPushVariadicPtrArg:
			srcslot := unpack8(codeptr, 1)
			env.vararg = append(env.vararg, getslot(slotptr, srcslot).ptr)
			codeptr = ptradd(codeptr, 2)

		case bytecode.OpCallNative:
			// Notice the lack of stack overflow check.
			// The stack guarantees some excessive slots to accommodate
			// the max number of native call args.
			dstslot := unpack8(codeptr, 1)
			funcid := unpack16(codeptr, 2)
			callFunc := env.nativeFuncs[funcid]
			callFunc.mappedFunc(NativeCallContext{
				env:     env,
				slotptr: nextFrameSlot(slotptr, fn.FrameSize),
			})
			*getslot(slotptr, dstslot) = env.result
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpCallVoidNative:
			// Same as OpCallNative, no stack check.
			funcid := unpack16(codeptr, 1)
			callFunc := env.nativeFuncs[funcid]
			callFunc.mappedFunc(NativeCallContext{
				env:     env,
				slotptr: nextFrameSlot(slotptr, fn.FrameSize),
			})
			codeptr = ptradd(codeptr, 3)

		case bytecode.OpReturnVoid:
			return
		case bytecode.OpReturnZero:
			env.result.Scalar = 0
			return
		case bytecode.OpReturnOne:
			env.result.Scalar = 1
			return
		case bytecode.OpReturnStr:
			srcslot := unpack8(codeptr, 1)
			env.result.SetString(getslot(slotptr, srcslot).String())
			return
		case bytecode.OpReturnScalar:
			srcslot := unpack8(codeptr, 1)
			env.result.Scalar = getslot(slotptr, srcslot).Scalar
			return
		case bytecode.OpReturn:
			srcslot := unpack8(codeptr, 1)
			env.result = *getslot(slotptr, srcslot)
			return
		case bytecode.OpReturn2:
			srcslot1, srcslot2 := unpack8x2(codeptr, 1)
			env.result = *getslot(slotptr, srcslot1)
			env.result2 = *getslot(slotptr, srcslot2)
			return

		case bytecode.OpFloatAdd64:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetFloat(getslot(slotptr, xslot).Float() + getslot(slotptr, yslot).Float())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpFloatSub64:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetFloat(getslot(slotptr, xslot).Float() - getslot(slotptr, yslot).Float())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpFloatMul64:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetFloat(getslot(slotptr, xslot).Float() * getslot(slotptr, yslot).Float())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpFloatDiv64:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetFloat(getslot(slotptr, xslot).Float() / getslot(slotptr, yslot).Float())
			codeptr = ptradd(codeptr, 4)

		case bytecode.OpFloatGt:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(getslot(slotptr, xslot).Float() > getslot(slotptr, yslot).Float())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpFloatGtEq:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(getslot(slotptr, xslot).Float() >= getslot(slotptr, yslot).Float())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpFloatLt:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(getslot(slotptr, xslot).Float() < getslot(slotptr, yslot).Float())
			codeptr = ptradd(codeptr, 4)
		case bytecode.OpFloatLtEq:
			dstslot, xslot, yslot := unpack8x3(codeptr, 1)
			getslot(slotptr, dstslot).SetBool(getslot(slotptr, xslot).Float() <= getslot(slotptr, yslot).Float())
			codeptr = ptradd(codeptr, 4)

		case bytecode.OpFloatNeg:
			dstslot, xslot := unpack8x2(codeptr, 1)
			getslot(slotptr, dstslot).SetFloat(-getslot(slotptr, xslot).Float())
			codeptr = ptradd(codeptr, 3)

		case bytecode.OpConvIntToFloat:
			dstslot, xslot := unpack8x2(codeptr, 1)
			getslot(slotptr, dstslot).SetFloat(float64(getslot(slotptr, xslot).Int()))
			codeptr = ptradd(codeptr, 3)
		case bytecode.OpConvFloatToInt:
			dstslot, xslot := unpack8x2(codeptr, 1)
			getslot(slotptr, dstslot).SetInt(int(getslot(slotptr, xslot).Float()))
			codeptr = ptradd(codeptr, 3)

		default:
			panic(fmt.Sprintf("malformed bytecode: unexpected %s found", op))
		}
	}
}
