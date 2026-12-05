// Code generated "gen_opcodes.go"; DO NOT EDIT.

package bytecode

const (
	OpInvalid Op = 0

	// Encoding: 0x01 dst:u8 value:u8 (width=3)
	OpLoadScalarConst Op = 1

	// Encoding: 0x02 dst:u8 value:u8 (width=3)
	OpLoadStrConst Op = 2

	// Encoding: 0x03 dst:u8 (width=2)
	OpZero Op = 3

	// Encoding: 0x04 dst:u8 src:u8 (width=3)
	OpMove Op = 4

	// Encoding: 0x05 dst:u8 src:u8 (width=3)
	OpMove8 Op = 5

	// Encoding: 0x06 dst:u8 (width=2)
	OpMoveResult2 Op = 6

	// Encoding: 0x07 dst:u8 x:u8 (width=3)
	OpNot Op = 7

	// Encoding: 0x08 dst:u8 x:u8 (width=3)
	OpIsNil Op = 8

	// Encoding: 0x09 dst:u8 x:u8 (width=3)
	OpIsNotNil Op = 9

	// Encoding: 0x0a dst:u8 x:u8 (width=3)
	OpIsNilInterface Op = 10

	// Encoding: 0x0b dst:u8 x:u8 (width=3)
	OpIsNotNilInterface Op = 11

	// Encoding: 0x0c dst:u8 str:u8 (width=3)
	OpCap Op = 12

	// Encoding: 0x0d dst:u8 str:u8 from:u8 to:u8 (width=5)
	OpStrSlice Op = 13

	// Encoding: 0x0e dst:u8 str:u8 from:u8 (width=4)
	OpStrSliceFrom Op = 14

	// Encoding: 0x0f dst:u8 str:u8 to:u8 (width=4)
	OpStrSliceTo Op = 15

	// Encoding: 0x10 dst:u8 str:u8 index:u8 (width=4)
	OpStrIndex Op = 16

	// Encoding: 0x11 dst:u8 slice:u8 index:u8 (width=4)
	OpSliceIndexScalar8 Op = 17

	// Encoding: 0x12 dst:u8 slice:u8 index:u8 (width=4)
	OpSliceIndexScalar64 Op = 18

	// Encoding: 0x13 dst:u8 slice:u8 index:u8 (width=4)
	OpSliceIndexStr Op = 19

	// Encoding: 0x14 dst:u8 slice:u8 index:u8 (width=4)
	OpSliceIndexPtr Op = 20

	// Encoding: 0x15 dst:u8 str:u8 from:u8 to:u8 (width=5)
	OpBytesSlice Op = 21

	// Encoding: 0x16 dst:u8 str:u8 from:u8 (width=4)
	OpBytesSliceFrom Op = 22

	// Encoding: 0x17 dst:u8 str:u8 to:u8 (width=4)
	OpBytesSliceTo Op = 23

	// Encoding: 0x18 slice:u8 index:u8 value:u8 (width=4)
	OpSliceSetScalar8 Op = 24

	// Encoding: 0x19 slice:u8 index:u8 value:u8 (width=4)
	OpSliceSetScalar64 Op = 25

	// Encoding: 0x1a slice:u8 index:u8 value:u8 (width=4)
	OpSliceSetStr Op = 26

	// Encoding: 0x1b slice:u8 index:u8 value:u8 (width=4)
	OpSliceSetPtr Op = 27

	// Encoding: 0x1c dst:u8 s1:u8 s2:u8 (width=4)
	OpConcat Op = 28

	// Encoding: 0x1d dst:u8 s1:u8 s2:u8 (width=4)
	OpStrEq Op = 29

	// Encoding: 0x1e dst:u8 s1:u8 s2:u8 (width=4)
	OpStrNotEq Op = 30

	// Encoding: 0x1f dst:u8 s1:u8 s2:u8 (width=4)
	OpStrGt Op = 31

	// Encoding: 0x20 dst:u8 s1:u8 s2:u8 (width=4)
	OpStrLt Op = 32

	// Encoding: 0x21 dst:u8 x:u8 (width=3)
	OpIntNeg Op = 33

	// Encoding: 0x22 dst:u8 x:u8 (width=3)
	OpIntBitwiseNot Op = 34

	// Encoding: 0x23 dst:u8 x:u8 y:u8 (width=4)
	OpScalarEq Op = 35

	// Encoding: 0x24 dst:u8 x:u8 y:u8 (width=4)
	OpScalarNotEq Op = 36

	// Encoding: 0x25 dst:u8 x:u8 y:u8 (width=4)
	OpIntGt Op = 37

	// Encoding: 0x26 dst:u8 x:u8 y:u8 (width=4)
	OpIntGtEq Op = 38

	// Encoding: 0x27 dst:u8 x:u8 y:u8 (width=4)
	OpIntLt Op = 39

	// Encoding: 0x28 dst:u8 x:u8 y:u8 (width=4)
	OpIntLtEq Op = 40

	// Encoding: 0x29 dst:u8 x:u8 y:u8 (width=4)
	OpIntAdd8 Op = 41

	// Encoding: 0x2a dst:u8 x:u8 y:u8 (width=4)
	OpIntAdd64 Op = 42

	// Encoding: 0x2b dst:u8 x:u8 y:u8 (width=4)
	OpIntSub8 Op = 43

	// Encoding: 0x2c dst:u8 x:u8 y:u8 (width=4)
	OpIntSub64 Op = 44

	// Encoding: 0x2d dst:u8 x:u8 y:u8 (width=4)
	OpIntMul8 Op = 45

	// Encoding: 0x2e dst:u8 x:u8 y:u8 (width=4)
	OpIntMul64 Op = 46

	// Encoding: 0x2f dst:u8 x:u8 y:u8 (width=4)
	OpIntDiv Op = 47

	// Encoding: 0x30 dst:u8 x:u8 y:u8 (width=4)
	OpIntMod Op = 48

	// Encoding: 0x31 dst:u8 x:u8 y:u8 (width=4)
	OpIntXor Op = 49

	// Encoding: 0x32 dst:u8 x:u8 y:u8 (width=4)
	OpIntOr Op = 50

	// Encoding: 0x33 dst:u8 x:u8 y:u8 (width=4)
	OpIntAnd Op = 51

	// Encoding: 0x34 dst:u8 x:u8 y:u8 (width=4)
	OpIntAndNot Op = 52

	// Encoding: 0x35 dst:u8 x:u8 y:u8 (width=4)
	OpIntLshift Op = 53

	// Encoding: 0x36 dst:u8 x:u8 y:u8 (width=4)
	OpIntRshift Op = 54

	// Encoding: 0x37 x:u8 (width=2)
	OpIntInc Op = 55

	// Encoding: 0x38 x:u8 (width=2)
	OpIntDec Op = 56

	// Encoding: 0x39 offset:i16 (width=3)
	OpJump Op = 57

	// Encoding: 0x3a offset:i16 cond:u8 (width=4)
	OpJumpZero Op = 58

	// Encoding: 0x3b offset:i16 cond:u8 (width=4)
	OpJumpNotZero Op = 59

	// Encoding: 0x3c value:u8 (width=2)
	OpJumpTable Op = 60

	// Encoding: 0x3d dst:u8 slice:u8 index:u8 offset:i16 (width=6)
	OpRangeNextScalar8 Op = 61

	// Encoding: 0x3e dst:u8 slice:u8 index:u8 offset:i16 (width=6)
	OpRangeNextScalar64 Op = 62

	// Encoding: 0x3f dst:u8 slice:u8 index:u8 offset:i16 (width=6)
	OpRangeNextStr Op = 63

	// Encoding: 0x40 dst:u8 slice:u8 index:u8 offset:i16 (width=6)
	OpRangeNextPtr Op = 64

	// Encoding: 0x41 dst:u8 fn:u16 (width=4)
	OpCall Op = 65

	// Encoding: 0x42 dst:u8 (width=2)
	OpCallRecur Op = 66

	// Encoding: 0x43 (width=1)
	OpCallRecurVoid Op = 67

	// Encoding: 0x44 fn:u16 (width=3)
	OpCallVoid Op = 68

	// Encoding: 0x45 dst:u8 fn:u16 (width=4)
	OpCallNative Op = 69

	// Encoding: 0x46 fn:u16 (width=3)
	OpCallVoidNative Op = 70

	// Encoding: 0x47 x:u8 (width=2)
	OpPushVariadicBoolArg Op = 71

	// Encoding: 0x48 x:u8 (width=2)
	OpPushVariadicFloatArg Op = 72

	// Encoding: 0x49 x:u8 (width=2)
	OpPushVariadicScalarArg Op = 73

	// Encoding: 0x4a x:u8 (width=2)
	OpPushVariadicStrArg Op = 74

	// Encoding: 0x4b x:u8 (width=2)
	OpPushVariadicInterfaceArg Op = 75

	// Encoding: 0x4c x:u8 (width=2)
	OpPushVariadicPtrArg Op = 76

	// Encoding: 0x4d (width=1)
	OpVariadicReset Op = 77

	// Encoding: 0x4e (width=1)
	OpReturnVoid Op = 78

	// Encoding: 0x4f (width=1)
	OpReturnZero Op = 79

	// Encoding: 0x50 (width=1)
	OpReturnOne Op = 80

	// Encoding: 0x51 x:u8 (width=2)
	OpReturnStr Op = 81

	// Encoding: 0x52 x:u8 (width=2)
	OpReturnScalar Op = 82

	// Encoding: 0x53 x:u8 (width=2)
	OpReturn Op = 83

	// Encoding: 0x54 x:u8 y:u8 (width=3)
	OpReturn2 Op = 84

	// Encoding: 0x55 dst:u8 x:u8 y:u8 (width=4)
	OpFloatAdd64 Op = 85

	// Encoding: 0x56 dst:u8 x:u8 y:u8 (width=4)
	OpFloatSub64 Op = 86

	// Encoding: 0x57 dst:u8 x:u8 y:u8 (width=4)
	OpFloatMul64 Op = 87

	// Encoding: 0x58 dst:u8 x:u8 y:u8 (width=4)
	OpFloatDiv64 Op = 88

	// Encoding: 0x59 dst:u8 x:u8 y:u8 (width=4)
	OpFloatGt Op = 89

	// Encoding: 0x5a dst:u8 x:u8 y:u8 (width=4)
	OpFloatGtEq Op = 90

	// Encoding: 0x5b dst:u8 x:u8 y:u8 (width=4)
	OpFloatLt Op = 91

	// Encoding: 0x5c dst:u8 x:u8 y:u8 (width=4)
	OpFloatLtEq Op = 92

	// Encoding: 0x5d dst:u8 x:u8 (width=3)
	OpFloatNeg Op = 93

	// Encoding: 0x5e dst:u8 x:u8 (width=3)
	OpConvIntToFloat Op = 94

	// Encoding: 0x5f dst:u8 x:u8 (width=3)
	OpConvFloatToInt Op = 95
)

var opcodeInfoTable = [256]OpcodeInfo{
	OpInvalid: {Width: 1},

	OpLoadScalarConst: {
		Width: 3,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "value", Kind: ArgScalarConst, Offset: 2, Flags: 0}},
	},
	OpLoadStrConst: {
		Width: 3,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "value", Kind: ArgStrConst, Offset: 2, Flags: 0}},
	},
	OpZero: {
		Width: 2,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite}},
	},
	OpMove: {
		Width: 3,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "src", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead}},
	},
	OpMove8: {
		Width: 3,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "src", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead}},
	},
	OpMoveResult2: {
		Width: 2,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite}},
	},
	OpNot: {
		Width: 3,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead}},
	},
	OpIsNil: {
		Width: 3,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead}},
	},
	OpIsNotNil: {
		Width: 3,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead}},
	},
	OpIsNilInterface: {
		Width: 3,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead}},
	},
	OpIsNotNilInterface: {
		Width: 3,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead}},
	},
	OpCap: {
		Width: 3,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "str", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead}},
	},
	OpStrSlice: {
		Width: 5,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "str", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "from", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead},
			{Name: "to", Kind: ArgSlot, Offset: 4, Flags: FlagIsRead}},
	},
	OpStrSliceFrom: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "str", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "from", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpStrSliceTo: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "str", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "to", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpStrIndex: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "str", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "index", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpSliceIndexScalar8: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "slice", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "index", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpSliceIndexScalar64: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "slice", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "index", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpSliceIndexStr: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "slice", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "index", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpSliceIndexPtr: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "slice", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "index", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpBytesSlice: {
		Width: 5,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "str", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "from", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead},
			{Name: "to", Kind: ArgSlot, Offset: 4, Flags: FlagIsRead}},
	},
	OpBytesSliceFrom: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "str", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "from", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpBytesSliceTo: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "str", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "to", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpSliceSetScalar8: {
		Width: 4,
		Flags: 0,
		Args: []Argument{
			{Name: "slice", Kind: ArgSlot, Offset: 1, Flags: FlagIsRead},
			{Name: "index", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "value", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpSliceSetScalar64: {
		Width: 4,
		Flags: 0,
		Args: []Argument{
			{Name: "slice", Kind: ArgSlot, Offset: 1, Flags: FlagIsRead},
			{Name: "index", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "value", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpSliceSetStr: {
		Width: 4,
		Flags: 0,
		Args: []Argument{
			{Name: "slice", Kind: ArgSlot, Offset: 1, Flags: FlagIsRead},
			{Name: "index", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "value", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpSliceSetPtr: {
		Width: 4,
		Flags: 0,
		Args: []Argument{
			{Name: "slice", Kind: ArgSlot, Offset: 1, Flags: FlagIsRead},
			{Name: "index", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "value", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpConcat: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "s1", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "s2", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpStrEq: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "s1", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "s2", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpStrNotEq: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "s1", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "s2", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpStrGt: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "s1", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "s2", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpStrLt: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "s1", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "s2", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntNeg: {
		Width: 3,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead}},
	},
	OpIntBitwiseNot: {
		Width: 3,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead}},
	},
	OpScalarEq: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpScalarNotEq: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntGt: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntGtEq: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntLt: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntLtEq: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntAdd8: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntAdd64: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntSub8: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntSub64: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntMul8: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntMul64: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntDiv: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntMod: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntXor: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntOr: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntAnd: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntAndNot: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntLshift: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntRshift: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpIntInc: {
		Width: 2,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "x", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite | FlagIsRead}},
	},
	OpIntDec: {
		Width: 2,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "x", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite | FlagIsRead}},
	},
	OpJump: {
		Width: 3,
		Flags: 0,
		Args: []Argument{
			{Name: "offset", Kind: ArgOffset, Offset: 1, Flags: 0}},
	},
	OpJumpZero: {
		Width: 4,
		Flags: 0,
		Args: []Argument{
			{Name: "offset", Kind: ArgOffset, Offset: 1, Flags: 0},
			{Name: "cond", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpJumpNotZero: {
		Width: 4,
		Flags: 0,
		Args: []Argument{
			{Name: "offset", Kind: ArgOffset, Offset: 1, Flags: 0},
			{Name: "cond", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpJumpTable: {
		Width: 2,
		Flags: 0,
		Args: []Argument{
			{Name: "value", Kind: ArgSlot, Offset: 1, Flags: FlagIsRead}},
	},
	OpRangeNextScalar8: {
		Width: 6,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "slice", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "index", Kind: ArgSlot, Offset: 3, Flags: FlagIsWrite | FlagIsRead},
			{Name: "offset", Kind: ArgOffset, Offset: 4, Flags: 0}},
	},
	OpRangeNextScalar64: {
		Width: 6,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "slice", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "index", Kind: ArgSlot, Offset: 3, Flags: FlagIsWrite | FlagIsRead},
			{Name: "offset", Kind: ArgOffset, Offset: 4, Flags: 0}},
	},
	OpRangeNextStr: {
		Width: 6,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "slice", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "index", Kind: ArgSlot, Offset: 3, Flags: FlagIsWrite | FlagIsRead},
			{Name: "offset", Kind: ArgOffset, Offset: 4, Flags: 0}},
	},
	OpRangeNextPtr: {
		Width: 6,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "slice", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "index", Kind: ArgSlot, Offset: 3, Flags: FlagIsWrite | FlagIsRead},
			{Name: "offset", Kind: ArgOffset, Offset: 4, Flags: 0}},
	},
	OpCall: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "fn", Kind: ArgFuncID, Offset: 2, Flags: 0}},
	},
	OpCallRecur: {
		Width: 2,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite}},
	},
	OpCallRecurVoid: {
		Width: 1,
		Flags: 0,
		Args:  []Argument{},
	},
	OpCallVoid: {
		Width: 3,
		Flags: 0,
		Args: []Argument{
			{Name: "fn", Kind: ArgFuncID, Offset: 1, Flags: 0}},
	},
	OpCallNative: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "fn", Kind: ArgNativeFuncID, Offset: 2, Flags: 0}},
	},
	OpCallVoidNative: {
		Width: 3,
		Flags: 0,
		Args: []Argument{
			{Name: "fn", Kind: ArgNativeFuncID, Offset: 1, Flags: 0}},
	},
	OpPushVariadicBoolArg: {
		Width: 2,
		Flags: 0,
		Args: []Argument{
			{Name: "x", Kind: ArgSlot, Offset: 1, Flags: FlagIsRead}},
	},
	OpPushVariadicFloatArg: {
		Width: 2,
		Flags: 0,
		Args: []Argument{
			{Name: "x", Kind: ArgSlot, Offset: 1, Flags: FlagIsRead}},
	},
	OpPushVariadicScalarArg: {
		Width: 2,
		Flags: 0,
		Args: []Argument{
			{Name: "x", Kind: ArgSlot, Offset: 1, Flags: FlagIsRead}},
	},
	OpPushVariadicStrArg: {
		Width: 2,
		Flags: 0,
		Args: []Argument{
			{Name: "x", Kind: ArgSlot, Offset: 1, Flags: FlagIsRead}},
	},
	OpPushVariadicInterfaceArg: {
		Width: 2,
		Flags: 0,
		Args: []Argument{
			{Name: "x", Kind: ArgSlot, Offset: 1, Flags: FlagIsRead}},
	},
	OpPushVariadicPtrArg: {
		Width: 2,
		Flags: 0,
		Args: []Argument{
			{Name: "x", Kind: ArgSlot, Offset: 1, Flags: FlagIsRead}},
	},
	OpVariadicReset: {
		Width: 1,
		Flags: 0,
		Args:  []Argument{},
	},
	OpReturnVoid: {
		Width: 1,
		Flags: 0,
		Args:  []Argument{},
	},
	OpReturnZero: {
		Width: 1,
		Flags: 0,
		Args:  []Argument{},
	},
	OpReturnOne: {
		Width: 1,
		Flags: 0,
		Args:  []Argument{},
	},
	OpReturnStr: {
		Width: 2,
		Flags: 0,
		Args: []Argument{
			{Name: "x", Kind: ArgSlot, Offset: 1, Flags: FlagIsRead}},
	},
	OpReturnScalar: {
		Width: 2,
		Flags: 0,
		Args: []Argument{
			{Name: "x", Kind: ArgSlot, Offset: 1, Flags: FlagIsRead}},
	},
	OpReturn: {
		Width: 2,
		Flags: 0,
		Args: []Argument{
			{Name: "x", Kind: ArgSlot, Offset: 1, Flags: FlagIsRead}},
	},
	OpReturn2: {
		Width: 3,
		Flags: 0,
		Args: []Argument{
			{Name: "x", Kind: ArgSlot, Offset: 1, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead}},
	},
	OpFloatAdd64: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpFloatSub64: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpFloatMul64: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpFloatDiv64: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpFloatGt: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpFloatGtEq: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpFloatLt: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpFloatLtEq: {
		Width: 4,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead},
			{Name: "y", Kind: ArgSlot, Offset: 3, Flags: FlagIsRead}},
	},
	OpFloatNeg: {
		Width: 3,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead}},
	},
	OpConvIntToFloat: {
		Width: 3,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead}},
	},
	OpConvFloatToInt: {
		Width: 3,
		Flags: FlagHasDst,
		Args: []Argument{
			{Name: "dst", Kind: ArgSlot, Offset: 1, Flags: FlagIsWrite},
			{Name: "x", Kind: ArgSlot, Offset: 2, Flags: FlagIsRead}},
	},
}
