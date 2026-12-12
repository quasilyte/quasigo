package qruntime

import (
	"unsafe"
)

func nativeMakeSlice(ctx NativeCallContext) {
	elemSize := ctx.IntArg(0)
	sliceLen := ctx.IntArg(1)
	sliceCap := ctx.IntArg(2)
	mem := make([]byte, sliceLen*elemSize, sliceCap*elemSize)
	ctx.env.result.setRawSlice(goSlice{
		data: unsafe.Pointer(unsafe.SliceData(mem)),
		len:  sliceLen,
		cap:  sliceCap,
	})
}

func nativeMakePtrSlice(ctx NativeCallContext) {
	sliceLen := ctx.IntArg(0)
	sliceCap := ctx.IntArg(1)
	mem := make([]unsafe.Pointer, sliceLen, sliceCap)
	ctx.env.result.setRawSlice(goSlice{
		data: unsafe.Pointer(unsafe.SliceData(mem)),
		len:  sliceLen,
		cap:  sliceCap,
	})
}

func nativeMakeStringSlice(ctx NativeCallContext) {
	sliceLen := ctx.IntArg(0)
	sliceCap := ctx.IntArg(1)
	mem := make([]string, sliceLen, sliceCap)
	ctx.env.result.setRawSlice(goSlice{
		data: unsafe.Pointer(unsafe.SliceData(mem)),
		len:  sliceLen,
		cap:  sliceCap,
	})
}

func nativeAppend8(ctx NativeCallContext) {
	slice := ctx.SliceArg[byte](0)
	value := getslot(ctx.slotptr, 1).Byte()
	ctx.SetSliceResult(append(slice, value))
}

func nativeAppend64(ctx NativeCallContext) {
	slice := ctx.SliceArg[uint64](0)
	value := getslot(ctx.slotptr, 1).Scalar
	ctx.SetSliceResult(append(slice, value))
}

func nativeAppendPtr(ctx NativeCallContext) {
	slice := ctx.SliceArg[unsafe.Pointer](0)
	value := getslot(ctx.slotptr, 1).ptr
	ctx.SetSliceResult(append(slice, value))
}

func nativeAppendString(ctx NativeCallContext) {
	slice := ctx.SliceArg[string](0)
	value := ctx.StringArg(1)
	ctx.SetSliceResult(append(slice, value))
}

func nativeBytesToString(ctx NativeCallContext) {
	slice := ctx.SliceArg[byte](0)
	ctx.SetStringResult(string(slice))
}
