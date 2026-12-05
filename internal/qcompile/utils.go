package qcompile

import (
	"encoding/binary"
	"go/ast"
	"go/constant"
	"go/types"

	"github.com/quasilyte/quasigo/internal/bytecode"
)

// isSameExpr is a simple form of expressions comparison operation.
// It's faster than astequal.Expr and it ignores some complicated expressions.
// We use it in the contexts where we don't need precise matching.
func isSameExpr(x, y ast.Expr) bool {
	switch x := x.(type) {
	case *ast.Ident:
		y, ok := y.(*ast.Ident)
		return ok && x.Name == y.Name
	case *ast.SelectorExpr:
		y, ok := y.(*ast.SelectorExpr)
		return ok && x.Sel.Name == y.Sel.Name && isSameExpr(x.X, y.X)
	default:
		return false
	}
}

func intValueOf(info *types.Info, e ast.Expr) (int64, bool) {
	cv := info.Types[e].Value
	if cv == nil || cv.Kind() != constant.Int {
		return 0, false
	}
	v, exact := constant.Int64Val(cv)
	if !exact {
		return 0, false
	}
	return v, true
}

func pickOp(cond bool, ifTrue, otherwise bytecode.Op) bytecode.Op {
	if cond {
		return ifTrue
	}
	return otherwise
}

func put16(code []byte, pos, value int) {
	binary.LittleEndian.PutUint16(code[pos:], uint16(value))
}

func typeIsScalar(typ types.Type) bool {
	basic, ok := typ.Underlying().(*types.Basic)
	if !ok {
		return false
	}
	switch basic.Kind() {
	case types.Int, types.UntypedInt, types.Bool, types.UntypedBool, types.Uint8, types.Float64, types.UntypedFloat:
		return true
	default:
		return false
	}
}

func typeIsBool(typ types.Type) bool {
	basic, ok := typ.Underlying().(*types.Basic)
	if !ok {
		return false
	}
	return basic.Info()&types.IsBoolean != 0
}

func typeIsByte(typ types.Type) bool {
	basic, ok := typ.Underlying().(*types.Basic)
	if !ok {
		return false
	}
	return basic.Kind() == types.Uint8
}

func typeIsFloat(typ types.Type) bool {
	basic, ok := typ.Underlying().(*types.Basic)
	return ok && (basic.Kind() == types.Float64 || basic.Kind() == types.UntypedFloat)
}

func typeIsInt(typ types.Type) bool {
	basic, ok := typ.Underlying().(*types.Basic)
	if !ok {
		return false
	}
	switch basic.Kind() {
	case types.Int, types.UntypedInt:
		return true
	default:
		return false
	}
}

func typeIsInterface(typ types.Type) bool {
	_, ok := typ.Underlying().(*types.Interface)
	return ok
}

func typeIsUntypedNil(typ types.Type) bool {
	basic, ok := typ.(*types.Basic)
	return ok && basic.Kind() == types.UntypedNil
}

func typeIsPtr(typ types.Type) bool {
	_, ok := typ.Underlying().(*types.Pointer)
	return ok
}

func typeIsSlice(typ types.Type) bool {
	_, ok := typ.Underlying().(*types.Slice)
	return ok
}

func typeIsByteSlice(typ types.Type) bool {
	slice, ok := typ.Underlying().(*types.Slice)
	return ok && typeIsByte(slice.Elem())
}

func sliceIndexOp(elemType types.Type) bytecode.Op {
	switch {
	case typeIsInt(elemType), typeIsFloat(elemType):
		return bytecode.OpSliceIndexScalar64
	case typeIsBool(elemType), typeIsByte(elemType):
		return bytecode.OpSliceIndexScalar8
	case typeIsString(elemType):
		return bytecode.OpSliceIndexStr
	case typeIsPtr(elemType):
		return bytecode.OpSliceIndexPtr
	default:
		return bytecode.OpInvalid
	}
}

func sliceRangeNextOp(indexOp bytecode.Op) bytecode.Op {
	switch indexOp {
	case bytecode.OpSliceIndexScalar8:
		return bytecode.OpRangeNextScalar8
	case bytecode.OpSliceIndexScalar64:
		return bytecode.OpRangeNextScalar64
	case bytecode.OpSliceIndexStr:
		return bytecode.OpRangeNextStr
	case bytecode.OpSliceIndexPtr:
		return bytecode.OpRangeNextPtr
	default:
		panic("unexpected slice index op")
	}
}

func typeIsString(typ types.Type) bool {
	basic, ok := typ.Underlying().(*types.Basic)
	if !ok {
		return false
	}
	return basic.Info()&types.IsString != 0
}

// typeArgString returns a canonical type arg spelling that is used
// inside the generic native func instantiation names, like `If[int]`.
//
// Aliases are resolved, so byte is uint8, rune is int32 and any
// is the same as interface{}. Named types are fully qualified,
// like `github.com/user/pkgname.TypeName`.
//
// Only a small subset of types is supported for now.
func typeArgString(typ types.Type) (string, bool) {
	switch typ := types.Unalias(typ).(type) {
	case *types.Basic:
		return types.Typ[typ.Kind()].String(), true
	case *types.Pointer:
		elem, ok := typeArgString(typ.Elem())
		return "*" + elem, ok
	case *types.Slice:
		elem, ok := typeArgString(typ.Elem())
		return "[]" + elem, ok
	case *types.Interface:
		return "any", typ.Empty()
	case *types.Named:
		if typ.TypeArgs().Len() != 0 {
			return "", false
		}
		obj := typ.Obj()
		if obj.Pkg() == nil {
			return obj.Name(), true // A predeclared type, like error
		}
		return obj.Pkg().Path() + "." + obj.Name(), true
	default:
		return "", false
	}
}

func identName(n ast.Expr) string {
	id, ok := n.(*ast.Ident)
	if ok {
		return id.Name
	}
	return ""
}
