package analyzer

import (
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

const (
	name = "nilnil"
	doc  = "Checks that there is no simultaneous return of `nil` error and an invalid value."

	nilNilReportMsg       = "return both a `nil` error and an invalid value: use a sentinel error instead"
	notNilNotNilReportMsg = "return both a non-nil error and a valid value: use separate returns instead"
)

// New returns new nilnil analyzer.
func New() *analysis.Analyzer {
	n := newNilNil()

	a := &analysis.Analyzer{
		Name:     name,
		Doc:      doc,
		Run:      n.run,
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
	a.Flags.Var(&n.checkedTypes, "checked-types", "comma separated list of return types to check")
	a.Flags.BoolVar(&n.detectOpposite, "detect-opposite", false,
		"in addition, to detect opposite situation (simultaneous return of non-nil error and valid value)")
	a.Flags.BoolVar(&n.onlyTwo, "only-two", true,
		"to check functions with only two return values")

	return a
}

type nilNil struct {
	checkedTypes   checkedTypes
	detectOpposite bool
	onlyTwo        bool
}

func newNilNil() *nilNil {
	return &nilNil{
		checkedTypes:   newDefaultCheckedTypes(),
		detectOpposite: false,
		onlyTwo:        true,
	}
}

func (n *nilNil) run(pass *analysis.Pass) (any, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	for cursor := range insp.Root().Preorder((*ast.ReturnStmt)(nil)) {
		v := cursor.Node().(*ast.ReturnStmt)
		if len(v.Results) < 2 || (n.onlyTwo && len(v.Results) != 2) {
			continue
		}

		sig := enclosingSignature(pass, cursor)
		if sig == nil || sig.Results().Len() != len(v.Results) {
			continue
		}

		lastIdx := len(v.Results) - 1
		errType := sig.Results().At(lastIdx).Type()
		if !types.Implements(errType, errorIface) || !types.AssignableTo(types.Typ[types.UntypedNil], errType) {
			continue
		}

		errIsNil := isNil(pass, v.Results[lastIdx], errType)
		for i := range lastIdx {
			retVal := v.Results[i]
			valType := sig.Results().At(i).Type()
			zv, ok := n.isDangerNilType(valType)
			if !ok {
				continue
			}

			invalid := (zv == zeroValueNil && isNil(pass, retVal, valType)) ||
				(zv == zeroValueZero && isZero(pass, retVal))

			if invalid && errIsNil {
				pass.Reportf(v.Pos(), nilNilReportMsg)
				break
			}

			if n.detectOpposite && !invalid && !errIsNil {
				pass.Reportf(v.Pos(), notNilNotNilReportMsg)
				break
			}
		}
	}

	return nil, nil //nolint:nilnil // Integration interface of analysis.Analyzer.
}

func enclosingSignature(pass *analysis.Pass, cursor inspector.Cursor) *types.Signature {
	for parent := range cursor.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		switch v := parent.Node().(type) {
		case *ast.FuncDecl:
			if fn, ok := pass.TypesInfo.Defs[v.Name].(*types.Func); ok {
				return fn.Signature()
			}
		case *ast.FuncLit:
			sig, _ := pass.TypesInfo.TypeOf(v).(*types.Signature)
			return sig
		}
		return nil
	}
	return nil
}

type zeroValue int

const (
	zeroValueNil = iota + 1
	zeroValueZero
)

func (n *nilNil) isDangerNilType(t types.Type) (zeroValue, bool) {
	if param, ok := types.Unalias(t).(*types.TypeParam); ok {
		return n.dangerTypeParam(param)
	}

	switch v := t.Underlying().(type) {
	case *types.Pointer:
		return zeroValueNil, n.checkedTypes.Contains(ptrType)

	case *types.Signature:
		return zeroValueNil, n.checkedTypes.Contains(funcType)

	case *types.Interface:
		return zeroValueNil, n.checkedTypes.Contains(ifaceType)

	case *types.Map:
		return zeroValueNil, n.checkedTypes.Contains(mapType)

	case *types.Chan:
		return zeroValueNil, n.checkedTypes.Contains(chanType)

	case *types.Basic:
		if v.Kind() == types.Uintptr {
			return zeroValueZero, n.checkedTypes.Contains(uintptrType)
		}
		if v.Kind() == types.UnsafePointer {
			return zeroValueNil, n.checkedTypes.Contains(unsafeptrType)
		}
	}
	return 0, false
}

func (n *nilNil) dangerTypeParam(param *types.TypeParam) (zeroValue, bool) {
	var nilTerms, zeroTerms []*types.Term
	for _, term := range typeSetBound(param.Constraint()) {
		if zv, ok := n.isDangerNilType(term.Type()); ok {
			if zv == zeroValueNil {
				nilTerms = append(nilTerms, term)
			} else {
				zeroTerms = append(zeroTerms, term)
			}
		}
	}
	// Use go/types to account for intersections, including comparable constraints.
	if satisfiesTerms(param, nilTerms) {
		return zeroValueNil, true
	}
	if satisfiesTerms(param, zeroTerms) {
		return zeroValueZero, true
	}
	return 0, false
}

// typeSetBound finds a finite superset of the structural terms of a constraint.
// Any finite embedded type bounds an intersection. A union needs a bound for every term.
func typeSetBound(t types.Type) []*types.Term {
	switch u := t.Underlying().(type) {
	case *types.Interface:
		for embedded := range u.EmbeddedTypes() {
			if terms := typeSetBound(embedded); len(terms) > 0 {
				return terms
			}
		}
	case *types.Union:
		var terms []*types.Term
		for term := range u.Terms() {
			if types.IsInterface(term.Type()) {
				bound := typeSetBound(term.Type())
				if len(bound) == 0 {
					return nil
				}
				terms = append(terms, bound...)
			} else {
				terms = append(terms, term)
			}
		}
		return terms
	default:
		return []*types.Term{types.NewTerm(false, t)}
	}
	return nil
}

func satisfiesTerms(param *types.TypeParam, terms []*types.Term) bool {
	if len(terms) == 0 {
		return false
	}
	constraint := types.NewInterfaceType(nil, []types.Type{types.NewUnion(terms)}).Complete()
	return types.Satisfies(param, constraint)
}

var errorIface = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

func isNil(pass *analysis.Pass, e ast.Expr, target types.Type) bool {
	e = ast.Unparen(e)
	tv := pass.TypesInfo.Types[e]
	if tv.IsNil() {
		return true
	}
	if tv.Type == nil || !types.AssignableTo(types.Typ[types.UntypedNil], tv.Type) {
		return false
	}

	// An interface containing a typed nil concrete value is non-nil.
	if isRuntimeInterface(target) && !isRuntimeInterface(tv.Type) {
		return false
	}

	if arg := conversionArg(pass, e); arg != nil {
		return isNil(pass, arg, tv.Type)
	}
	return false
}

func isRuntimeInterface(t types.Type) bool {
	_, param := types.Unalias(t).(*types.TypeParam)
	return !param && types.IsInterface(t)
}

func isZero(pass *analysis.Pass, e ast.Expr) bool {
	e = ast.Unparen(e)
	tv := pass.TypesInfo.Types[e]
	if tv.Value != nil {
		return constant.Sign(tv.Value) == 0
	}

	// A conversion involving a type parameter may be non-constant even when its argument is zero.
	if tv.Type != nil && types.AssignableTo(types.Typ[types.UntypedInt], tv.Type) {
		if arg := conversionArg(pass, e); arg != nil {
			return isZero(pass, arg)
		}
	}
	return false
}

func conversionArg(pass *analysis.Pass, e ast.Expr) ast.Expr {
	if call, ok := e.(*ast.CallExpr); ok && len(call.Args) == 1 && pass.TypesInfo.Types[call.Fun].IsType() {
		return call.Args[0]
	}
	return nil
}
