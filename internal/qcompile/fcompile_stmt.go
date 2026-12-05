package qcompile

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"github.com/quasilyte/quasigo/internal/bytecode"
	"github.com/quasilyte/quasigo/internal/goutil"
	"github.com/quasilyte/quasigo/internal/ir"
)

func (cl *funcCompiler) compileStmt(stmt ast.Stmt) {
	switch stmt := stmt.(type) {
	case *ast.BlockStmt:
		cl.compileBlockStmt(stmt)

	case *ast.SwitchStmt:
		cl.compileSwitchStmt(stmt)

	case *ast.ReturnStmt:
		cl.compileReturnStmt(stmt)

	case *ast.IfStmt:
		cl.compileIfStmt(stmt)

	case *ast.AssignStmt:
		cl.compileAssignStmt(stmt)

	case *ast.DeclStmt:
		cl.compileDeclStmt(stmt)

	case *ast.IncDecStmt:
		cl.compileIncDecStmt(stmt)

	case *ast.BranchStmt:
		cl.compileBranchStmt(stmt)

	case *ast.ForStmt:
		cl.compileForStmt(stmt)

	case *ast.RangeStmt:
		cl.compileRangeStmt(stmt)

	case *ast.ExprStmt:
		cl.compileExprStmt(stmt)

	default:
		panic(cl.errorf(stmt, "can't compile %T yet", stmt))
	}
}

func (cl *funcCompiler) compileStmtList(list []ast.Stmt) {
	for i := range list {
		cl.compileStmt(list[i])
	}
}

func (cl *funcCompiler) compileBlockStmt(stmt *ast.BlockStmt) {
	cl.scope.Enter()
	cl.compileStmtList(stmt.List)
	cl.killScopeVars(cl.scope.Leave())
}

func (cl *funcCompiler) compileReturnStmt(ret *ast.ReturnStmt) {
	if cl.retType == voidType {
		cl.emitOp(bytecode.OpReturnVoid)
		return
	}

	if ret.Results == nil {
		panic(cl.errorf(ret, "'naked' return statements are not allowed"))
	}

	if cl.fnType.Results().Len() == 2 {
		cl.compileReturn2(ret)
		return
	}

	cv := cl.ctx.Types.Types[ret.Results[0]].Value
	if cv != nil {
		// Return of a constant value.
		switch cv.Kind() {
		case constant.Bool:
			cl.emitOp(pickOp(constant.BoolVal(cv), bytecode.OpReturnOne, bytecode.OpReturnZero))
			return
		case constant.Int:
			v, exact := constant.Int64Val(cv)
			if exact && v == 0 {
				cl.emitOp(bytecode.OpReturnZero)
				return
			}
			if exact && v == 1 {
				cl.emitOp(bytecode.OpReturnOne)
				return
			}
		}
	}

	typ := cl.ctx.Types.TypeOf(ret.Results[0])
	var op bytecode.Op
	switch {
	case typeIsScalar(typ):
		op = bytecode.OpReturnScalar
	case typeIsString(typ):
		op = bytecode.OpReturnStr
	default:
		op = bytecode.OpReturn
	}
	cl.beginTempBlock()
	slot := cl.compileTempExpr(ret.Results[0])
	cl.emit1(op, slot)
	cl.endTempBlock()
}

func (cl *funcCompiler) compileReturn2(ret *ast.ReturnStmt) {
	cl.beginTempBlock()
	var slot1, slot2 ir.Slot
	switch {
	case len(ret.Results) == 1:
		// `return f()`, where f() has 2 results.
		slot1 = cl.allocTemp()
		slot2 = cl.allocTemp()
		cl.CompileExpr(slot1, ret.Results[0])
		cl.emit1(bytecode.OpMoveResult2, slot2)
	default:
		slot1 = cl.compileTempExpr(ret.Results[0])
		slot2 = cl.compileTempExpr(ret.Results[1])
	}
	cl.emit2(bytecode.OpReturn2, slot1, slot2)
	cl.endTempBlock()
}

func (cl *funcCompiler) compileIfStmt(stmt *ast.IfStmt) {
	if stmt.Init == nil {
		cl.compileIfBranches(stmt)
		return
	}

	// Variables defined by the init statement are visible
	// in all branches and are dead after the whole if statement.
	cl.scope.Enter()
	cl.compileStmt(stmt.Init)
	cl.compileIfBranches(stmt)
	cl.killScopeVars(cl.scope.Leave())
}

func (cl *funcCompiler) compileIfBranches(stmt *ast.IfStmt) {
	if stmt.Else == nil {
		labelEnd := cl.newLabel()
		{
			cl.beginTempBlock()
			condslot := cl.compileTempExpr(stmt.Cond)
			cl.emitCondJump(condslot, bytecode.OpJumpZero, labelEnd)
			cl.endTempBlock()
		}
		cl.compileStmt(stmt.Body)
		cl.bindLabel(labelEnd)
		return
	}

	labelEnd := cl.newLabel()
	labelElse := cl.newLabel()
	{
		cl.beginTempBlock()
		condslot := cl.compileTempExpr(stmt.Cond)
		cl.emitCondJump(condslot, bytecode.OpJumpZero, labelElse)
		cl.endTempBlock()
	}
	cl.compileStmt(stmt.Body)
	if !cl.isUncondJump(cl.lastOp()) {
		cl.emitJump(labelEnd)
	}
	cl.bindLabel(labelElse)
	cl.compileStmt(stmt.Else)
	cl.bindLabel(labelEnd)
}

func (cl *funcCompiler) compileAssignOp(op bytecode.Op, assign *ast.AssignStmt) {
	lhs := assign.Lhs[0].(*ast.Ident)
	rhs := assign.Rhs[0]
	dstslot := cl.getNamedSlot(lhs, lhs.Name)
	{
		cl.beginTempBlock()
		rhsslot := cl.compileTempExpr(rhs)
		cl.emit3(op, dstslot, dstslot, rhsslot)
		cl.endTempBlock()
	}
}

func (cl *funcCompiler) compileAssignIndex(e *ast.IndexExpr, assign *ast.AssignStmt) {
	if len(assign.Lhs) != 1 {
		panic(cl.errorf(assign, "only single lhs operand is allowed in index assignments"))
	}
	if assign.Tok != token.ASSIGN {
		panic(cl.errorf(assign, "only = index assignments are supported"))
	}
	typ := cl.ctx.Types.TypeOf(e.X)
	if !typeIsSlice(typ) {
		panic(cl.errorf(assign, "only slices support index assignments"))
	}
	elemType := typ.Underlying().(*types.Slice).Elem()
	var op bytecode.Op
	switch {
	case typeIsInt(elemType), typeIsFloat(elemType):
		op = bytecode.OpSliceSetScalar64
	case typeIsBool(elemType), typeIsByte(elemType):
		op = bytecode.OpSliceSetScalar8
	case typeIsString(elemType):
		op = bytecode.OpSliceSetStr
	case typeIsPtr(elemType):
		op = bytecode.OpSliceSetPtr
	default:
		panic(cl.errorf(assign, "can't assign %s element type", elemType))
	}
	cl.beginTempBlock()
	valueslot := cl.compileTempExpr(assign.Rhs[0])
	xslot := cl.compileTempExpr(e.X)
	indexslot := cl.compileTempExpr(e.Index)
	cl.emit3(op, xslot, indexslot, valueslot)
	cl.endTempBlock()
}

func (cl *funcCompiler) compileAssignStmt(assign *ast.AssignStmt) {
	if len(assign.Rhs) != 1 {
		panic(cl.errorf(assign, "only single right operand is allowed in assignments"))
	}
	if indexing, ok := assign.Lhs[0].(*ast.IndexExpr); ok {
		cl.compileAssignIndex(indexing, assign)
		return
	}
	for _, lhs := range assign.Lhs {
		_, ok := lhs.(*ast.Ident)
		if !ok {
			panic(cl.errorf(lhs, "can assign only to simple variables"))
		}
	}
	if len(assign.Lhs) > 2 {
		panic(cl.errorf(assign, "at most 2 value results are supported"))
	}

	if len(assign.Lhs) == 1 {
		op := bytecode.OpInvalid
		typ := cl.ctx.Types.TypeOf(assign.Rhs[0])
		switch assign.Tok {
		case token.MUL_ASSIGN:
			op = pickOp(typeIsByte(typ), bytecode.OpIntMul8, bytecode.OpIntMul64)
		case token.XOR_ASSIGN:
			op = bytecode.OpIntXor
		case token.OR_ASSIGN:
			op = bytecode.OpIntOr
		case token.AND_ASSIGN:
			op = bytecode.OpIntAnd
		case token.AND_NOT_ASSIGN:
			op = bytecode.OpIntAndNot
		case token.ADD_ASSIGN:
			switch {
			case typeIsString(typ):
				op = bytecode.OpConcat
			case typeIsByte(typ):
				op = bytecode.OpIntAdd8
			case typeIsFloat(typ):
				op = bytecode.OpFloatAdd64
			default:
				op = bytecode.OpIntAdd64
			}
		case token.SUB_ASSIGN:
			switch {
			case typeIsByte(typ):
				op = bytecode.OpIntSub8
			case typeIsFloat(typ):
				op = bytecode.OpFloatSub64
			default:
				op = bytecode.OpIntSub64
			}
		}
		if op != bytecode.OpInvalid {
			cl.compileAssignOp(op, assign)
			return
		}
	}

	if len(assign.Lhs) == 2 {
		cl.compileAssign2(assign)
		return
	}

	dst1 := assign.Lhs[0].(*ast.Ident)
	rhs := assign.Rhs[0]
	var lhs1slot ir.Slot
	switch assign.Tok {
	case token.ASSIGN, token.DEFINE:
		lhs1slot = cl.prepareAssignVar(dst1, dst1.Name, assign.Tok == token.DEFINE)
	default:
		panic(cl.errorf(assign, "can't compile %s assign op", assign.Tok))
	}
	cl.compileRootExpr(lhs1slot, rhs)
	cl.bindVar(lhs1slot, dst1.Name)
}

func (cl *funcCompiler) compileAssign2(assign *ast.AssignStmt) {
	// The first result is stored by the call instruction itself,
	// the second one is moved from the result register right after that.
	// A blank identifier discards the corresponding result.

	call, ok := goutil.Unparen(assign.Rhs[0]).(*ast.CallExpr)
	if !ok {
		panic(cl.errorf(assign.Rhs[0], "can only assign 2 values from a func call"))
	}
	if assign.Tok != token.ASSIGN && assign.Tok != token.DEFINE {
		panic(cl.errorf(assign, "can't compile %s assign op", assign.Tok))
	}

	var dst [2]ir.Slot
	for i, lhs := range assign.Lhs {
		ident := lhs.(*ast.Ident)
		if ident.Name == "_" {
			dst[i] = voidSlot
			continue
		}
		dst[i] = cl.prepareAssignVar(ident, ident.Name, assign.Tok == token.DEFINE)
	}

	// With a voidSlot dst the call is compiled as a CallVoid-like op,
	// it still sets the result registers.
	cl.compileRootExpr(dst[0], call)
	if dst[1] != voidSlot {
		cl.emit1(bytecode.OpMoveResult2, dst[1])
	}
	for i, lhs := range assign.Lhs {
		cl.bindVar(dst[i], lhs.(*ast.Ident).Name)
	}
}

func (cl *funcCompiler) compileDeclStmt(stmt *ast.DeclStmt) {
	decl, ok := stmt.Decl.(*ast.GenDecl)
	if !ok || decl.Tok != token.VAR || decl.Lparen.IsValid() || len(decl.Specs) != 1 {
		panic(cl.errorf(stmt, "only single-variable zero-value var declarations are supported"))
	}

	spec, ok := decl.Specs[0].(*ast.ValueSpec)
	if !ok || len(spec.Names) != 1 || len(spec.Values) != 0 || spec.Type == nil {
		panic(cl.errorf(stmt, "only single-variable zero-value var declarations are supported"))
	}

	name := spec.Names[0]
	if name.Name == "_" {
		panic(cl.errorf(name, "blank variable declarations are illegal"))
	}

	typ := cl.ctx.Types.TypeOf(name)
	if !cl.isSupportedType(typ) {
		panic(cl.errorUnsupportedType(name, typ, "variable"))
	}

	slot := cl.allocTemp()
	cl.scope.PushVar(name.Name)
	cl.emit1(bytecode.OpZero, slot)
}

func (cl *funcCompiler) compileIncDecStmt(stmt *ast.IncDecStmt) {
	varname, ok := stmt.X.(*ast.Ident)
	if !ok {
		panic(cl.errorf(stmt.X, "can assign only to simple variables"))
	}
	dst := cl.getNamedSlot(varname, varname.String())
	if stmt.Tok == token.INC {
		cl.emit1(bytecode.OpIntInc, dst)
	} else {
		cl.emit1(bytecode.OpIntDec, dst)
	}
}

func (cl *funcCompiler) compileBranchStmt(branch *ast.BranchStmt) {
	if branch.Label != nil {
		panic(cl.errorf(branch.Label, "can't compile %s with a label", branch.Tok))
	}

	switch branch.Tok {
	case token.BREAK:
		cl.emitJump(cl.breakTarget)
	case token.CONTINUE:
		cl.emitJump(cl.continueTarget)
	default:
		panic(cl.errorf(branch, "can't compile %s yet", branch.Tok))
	}
}

func (cl *funcCompiler) compileForStmt(stmt *ast.ForStmt) {
	cl.hasLoops = true

	labelBreak := cl.newLabel()
	labelContinue := cl.newLabel()
	prevBreakTarget := cl.breakTarget
	prevContinueTarget := cl.continueTarget
	cl.breakTarget = labelBreak
	cl.continueTarget = labelContinue

	switch {
	case stmt.Cond != nil && stmt.Init == nil && stmt.Post == nil:
		// `for <cond> { ... }`
		labelBody := cl.newLabel()
		cl.emitJump(labelContinue)
		cl.bindLabel(labelBody)
		cl.compileStmt(stmt.Body)
		cl.bindLabel(labelContinue)
		{
			cl.beginTempBlock()
			condslot := cl.compileTempExpr(stmt.Cond)
			cl.emitCondJump(condslot, bytecode.OpJumpNotZero, labelBody)
			cl.endTempBlock()
		}
		cl.bindLabel(labelBreak)

	case stmt.Cond == nil && stmt.Init == nil && stmt.Post == nil:
		// `for { ... }`
		cl.bindLabel(labelContinue)
		cl.compileStmt(stmt.Body)
		cl.emitJump(labelContinue)
		cl.bindLabel(labelBreak)

	default:
		// `for <init>; <cond>; <post> { ... }`
		labelStart := cl.newLabel()
		labelBody := cl.newLabel()
		cl.scope.Enter()
		if stmt.Init != nil {
			cl.compileStmt(stmt.Init)
		}
		if stmt.Cond != nil {
			cl.emitJump(labelStart)
		}
		cl.bindLabel(labelBody)
		cl.compileStmt(stmt.Body)
		cl.bindLabel(labelContinue)
		if stmt.Post != nil {
			cl.compileStmt(stmt.Post)
		}
		cl.bindLabel(labelStart)
		if stmt.Cond != nil {
			cl.beginTempBlock()
			condslot := cl.compileTempExpr(stmt.Cond)
			cl.emitCondJump(condslot, bytecode.OpJumpNotZero, labelBody)
			cl.endTempBlock()
		} else {
			cl.emitJump(labelBody)
		}
		cl.bindLabel(labelBreak)
		cl.killScopeVars(cl.scope.Leave())
	}

	cl.breakTarget = prevBreakTarget
	cl.continueTarget = prevContinueTarget
}

func (cl *funcCompiler) compileRangeStmt(stmt *ast.RangeStmt) {
	cl.hasLoops = true

	rangeType := cl.ctx.Types.TypeOf(stmt.X)
	sliceType, ok := rangeType.Underlying().(*types.Slice)
	if !ok {
		panic(cl.errorf(stmt.X, "can't range over %s: only slices are supported", rangeType))
	}

	indexOp := sliceIndexOp(sliceType.Elem())
	if indexOp == bytecode.OpInvalid {
		panic(cl.errorf(stmt.X, "can't range over slices with %s elements", sliceType.Elem()))
	}

	cl.scope.Enter()

	// Evaluate the range expression before declaring the range variables.
	sliceSlot := cl.allocScopeTemp("auto$rangeslice")
	cl.compileRootExpr(sliceSlot, stmt.X)

	var indexDst ir.Slot
	var valueDst ir.Slot
	if stmt.Key != nil {
		key, ok := stmt.Key.(*ast.Ident)
		if !ok {
			panic(cl.errorf(stmt.Key, "range loop variables must be identifiers"))
		}
		if key.Name != "_" {
			indexDst = cl.prepareRangeVar(key, stmt.Tok)
		}
	}
	if stmt.Value != nil {
		value, ok := stmt.Value.(*ast.Ident)
		if !ok {
			panic(cl.errorf(stmt.Value, "range loop variables must be identifiers"))
		}
		if value.Name != "_" {
			valueDst = cl.prepareRangeVar(value, stmt.Tok)
		}
	}

	indexSlot := cl.allocScopeTemp("auto$rangeidx")
	cl.emit1(bytecode.OpZero, indexSlot)

	labelBreak := cl.newLabel()
	labelContinue := cl.newLabel()
	prevBreakTarget := cl.breakTarget
	prevContinueTarget := cl.continueTarget
	cl.breakTarget = labelBreak
	cl.continueTarget = labelContinue

	// TODO: could use a slightly different compilation
	// which would support all kinds of range loops provided
	// we can either prove index var is readonly or we
	// forbid writing to it.

	if indexDst.IsInvalid() && !valueDst.IsInvalid() {
		// An optimized for-range over values loop.
		labelBody := cl.newLabel()
		cl.emitJump(labelContinue)
		cl.bindLabel(labelBody)
		cl.compileStmt(stmt.Body)
		cl.bindLabel(labelContinue)
		cl.emit(ir.Inst{
			Op:   sliceRangeNextOp(indexOp),
			Arg0: valueDst.ToInstArg(),
			Arg1: sliceSlot.ToInstArg(),
			Arg2: indexSlot.ToInstArg(),
			Arg3: ir.InstArg(labelBody.id),
		})
	} else {
		var condSlot ir.Slot
		if stmt.Tok == token.DEFINE {
			condSlot = valueDst
		}
		if condSlot.IsInvalid() {
			condSlot = cl.allocScopeTemp("auto$cond")
		}
		labelBody := cl.newLabel()
		labelTest := cl.newLabel()
		cl.emitJump(labelTest)
		cl.bindLabel(labelBody)

		if !indexDst.IsInvalid() {
			cl.emit2(bytecode.OpMove, indexDst, indexSlot)
		}
		if !valueDst.IsInvalid() {
			cl.emit3(indexOp, valueDst, sliceSlot, indexSlot)
		}

		cl.compileStmt(stmt.Body)
		cl.bindLabel(labelContinue)
		cl.emit1(bytecode.OpIntInc, indexSlot)
		cl.bindLabel(labelTest)
		cl.emit3(bytecode.OpIntLt, condSlot, indexSlot, sliceSlot)
		cl.emitCondJump(condSlot, bytecode.OpJumpNotZero, labelBody)
	}
	cl.bindLabel(labelBreak)

	cl.breakTarget = prevBreakTarget
	cl.continueTarget = prevContinueTarget
	cl.killScopeVars(cl.scope.Leave())
}

func (cl *funcCompiler) prepareRangeVar(ident *ast.Ident, tok token.Token) ir.Slot {
	switch tok {
	case token.DEFINE:
		slot := cl.prepareAssignVar(ident, ident.Name, true)
		cl.bindVar(slot, ident.Name)
		return slot
	case token.ASSIGN:
		return cl.getNamedSlot(ident, ident.Name)
	default:
		panic(cl.errorf(ident, "invalid range assignment"))
	}
}

// allocScopeTemp creates an internal slot whose lifetime is the current scope.
// Unlike a regular temporary, it survives temporary blocks inside loop bodies.
func (cl *funcCompiler) allocScopeTemp(name string) ir.Slot {
	slot := cl.allocTemp()
	cl.scope.PushVar(name)
	return slot

}

func (cl *funcCompiler) compileExprStmt(stmt *ast.ExprStmt) {
	if call, ok := stmt.X.(*ast.CallExpr); ok {
		// The results of a non-void func are discarded.
		cl.compileRootExpr(voidSlot, call)
		return
	}

	panic(cl.errorf(stmt.X, "can't compile this expr stmt yet: %T", stmt.X))
}
