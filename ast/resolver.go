package ast

import (
	"errors"

	"github.com/AlanLuu/lox/ast/classtype"
	"github.com/AlanLuu/lox/ast/functiontype"
	"github.com/AlanLuu/lox/list"
	"github.com/AlanLuu/lox/loxerror"
	"github.com/AlanLuu/lox/token"
)

type Resolver struct {
	Interpreter     *Interpreter
	Scopes          list.List[map[string]bool]
	CurrentFunction functiontype.FunctionType
	CurrentClass    classtype.ClassType
}

func NewResolver(interpreter *Interpreter) *Resolver {
	return &Resolver{
		Interpreter:     interpreter,
		Scopes:          list.NewList[map[string]bool](),
		CurrentFunction: functiontype.NONE,
		CurrentClass:    classtype.NONE,
	}
}

func (r *Resolver) beginScope() {
	r.Scopes.Add(make(map[string]bool))
}

func (r *Resolver) declare(name *token.Token) error {
	if r.Scopes.IsEmpty() {
		return nil
	}
	scope := r.Scopes.Peek()
	if _, ok := scope[name.Lexeme]; ok {
		return loxerror.RuntimeError(name, "Already a variable with this name in this scope.")
	}
	scope[name.Lexeme] = false
	return nil
}

func (r *Resolver) define(name *token.Token) {
	if r.Scopes.IsEmpty() {
		return
	}
	scope := r.Scopes.Peek()
	scope[name.Lexeme] = true
}

func (r *Resolver) endScope() {
	r.Scopes.Pop()
}

func (r *Resolver) Resolve(statements list.List[Stmt]) error {
	for _, stmt := range statements {
		resolveErr := r.resolveStmt(stmt)
		if resolveErr != nil {
			return resolveErr
		}
	}
	return nil
}

func (r *Resolver) resolveExpr(expr Expr) error {
	switch expr := expr.(type) {
	case Assign:
		return r.visitAssignExpr(expr)
	case CompoundAssign:
		return r.visitCompoundAssignExpr(expr)
	case Binary:
		return r.visitBinaryExpr(expr)
	case BigNum:
		return nil
	case Call:
		return r.visitCallExpr(expr)
	case Dict:
		return r.visitDictExpr(expr)
	case FunctionExpr:
		return r.visitFunctionExpr(expr)
	case Get:
		return r.visitGetExpr(expr)
	case Grouping:
		return r.visitGroupingExpr(expr)
	case Index:
		return r.visitIndexExpr(expr)
	case Increment:
		return r.visitIncrementExpr(expr)
	case List:
		return r.visitListExpr(expr)
	case Literal:
		return nil
	case Logical:
		return r.visitLogicalExpr(expr)
	case Range:
		return r.visitRangeExpr(expr)
	case Set:
		return r.visitSetExpr(expr)
	case CompoundSet:
		return r.visitCompoundSetExpr(expr)
	case CompoundSetObject:
		return r.visitCompoundSetObjectExpr(expr)
	case SetObject:
		return r.visitSetExpr(expr.Set)
	case Spread:
		return r.visitSpreadExpr(expr)
	case String:
		return nil
	case Super:
		return r.visitSuperExpr(expr)
	case Ternary:
		return r.visitTernaryExpr(expr)
	case This:
		return r.visitThisExpr(expr)
	case Unary:
		return r.visitUnaryExpr(expr)
	case Variable:
		return r.visitVariableExpr(expr)
	case nil:
		return nil
	}
	return errors.New("unknown expression found in resolver")
}

func (r *Resolver) resolveStmt(stmt Stmt) error {
	switch stmt := stmt.(type) {
	case Assert:
		return r.visitAssertStmt(stmt)
	case Block:
		return r.visitBlockStmt(stmt)
	case Break, Continue:
		return nil
	case Class:
		return r.visitClassStmt(stmt)
	case DoWhile:
		return r.visitDoWhileStmt(stmt)
	case Enum:
		return r.visitEnumStmt(stmt)
	case For:
		return r.visitForStmt(stmt)
	case ForEach:
		return r.visitForEachStmt(stmt)
	case Function:
		return r.visitFunctionStmt(stmt)
	case Expression:
		return r.visitExpressionStmt(stmt)
	case If:
		return r.visitIfStmt(stmt)
	case Import:
		return nil
	case Include:
		return r.visitIncludeStmt(stmt)
	case Loop:
		return r.visitLoopStmt(stmt)
	case Print:
		return r.visitPrintStmt(stmt)
	case Repeat:
		return r.visitRepeatStmt(stmt)
	case Return:
		return r.visitReturnStmt(stmt)
	case Switch:
		return r.visitSwitchStmt(stmt)
	case Throw:
		return r.visitThrowStmt(stmt)
	case TryCatchFinally:
		return r.visitTryCatchFinallyStmt(stmt)
	case Var:
		return r.visitVarStmt(stmt)
	case While:
		return r.visitWhileStmt(stmt)
	case nil:
		return nil
	}
	return errors.New("unknown statement found in resolver")
}

func (r *Resolver) resolveFunction(fnExpr FunctionExpr, fnType functiontype.FunctionType) error {
	enclosingFunction := r.CurrentFunction
	r.CurrentFunction = fnType
	defer func() {
		r.CurrentFunction = enclosingFunction
	}()

	r.beginScope()
	defer r.endScope()
	for _, param := range fnExpr.Params {
		declareErr := r.declare(param)
		if declareErr != nil {
			return declareErr
		}
		r.define(param)
	}
	return r.Resolve(fnExpr.Body)
}

func (r *Resolver) resolveLocal(expr Expr, name *token.Token) {
	for i := len(r.Scopes) - 1; i >= 0; i-- {
		scope := r.Scopes[i]
		if _, ok := scope[name.Lexeme]; ok {
			r.Interpreter.Resolve(expr, len(r.Scopes)-1-i)
			return
		}
	}
}

func (r *Resolver) visitAssertStmt(stmt Assert) error {
	return r.resolveExpr(stmt.Value)
}

func (r *Resolver) visitAssignExpr(expr Assign) error {
	resolveErr := r.resolveExpr(expr.Value)
	if resolveErr != nil {
		return resolveErr
	}
	r.resolveLocal(expr, expr.Name)
	return nil
}

func (r *Resolver) visitCompoundAssignExpr(expr CompoundAssign) error {
	resolveErr := r.resolveExpr(expr.Value)
	if resolveErr != nil {
		return resolveErr
	}
	r.resolveLocal(expr, expr.Name)
	return nil
}

func (r *Resolver) visitBinaryExpr(expr Binary) error {
	resolveErr := r.resolveExpr(expr.Left)
	if resolveErr != nil {
		return resolveErr
	}
	return r.resolveExpr(expr.Right)
}

func (r *Resolver) visitBlockStmt(stmt Block) error {
	r.beginScope()
	defer r.endScope()
	return r.Resolve(stmt.Statements)
}

func (r *Resolver) visitCallExpr(expr Call) error {
	resolveErr := r.resolveExpr(expr.Callee)
	if resolveErr != nil {
		return resolveErr
	}
	for _, argument := range expr.Arguments {
		resolveErr = r.resolveExpr(argument)
		if resolveErr != nil {
			return resolveErr
		}
	}
	return nil
}

func (r *Resolver) visitDictExpr(expr Dict) error {
	for _, entry := range expr.Entries {
		resolveErr := r.resolveExpr(entry)
		if resolveErr != nil {
			return resolveErr
		}
	}
	return nil
}

func (r *Resolver) visitClassStmt(stmt Class) error {
	enclosingClass := r.CurrentClass
	r.CurrentClass = classtype.CLASS
	defer func() {
		r.CurrentClass = enclosingClass
	}()

	declareErr := r.declare(stmt.Name)
	if declareErr != nil {
		return declareErr
	}

	r.define(stmt.Name)
	if stmt.SuperClass != nil {
		if stmt.Name.Lexeme == stmt.SuperClass.Name.Lexeme {
			return loxerror.RuntimeError(stmt.SuperClass.Name, "A class can't inherit from itself.")
		}
		r.CurrentClass = classtype.SUBCLASS
		resolveErr := r.resolveExpr(*stmt.SuperClass)
		if resolveErr != nil {
			return resolveErr
		}
		r.beginScope()
		r.Scopes.Peek()["super"] = true
	}
	r.beginScope()
	r.Scopes.Peek()["this"] = true
	for _, method := range stmt.Methods {
		declaration := functiontype.METHOD
		if method.Name.Lexeme == "init" {
			declaration = functiontype.INITIALIZER
		}
		resolveErr := r.resolveFunction(method.Function, declaration)
		if resolveErr != nil {
			return resolveErr
		}
	}
	for _, method := range stmt.ClassMethods {
		resolveErr := r.resolveFunction(method.Function, functiontype.METHOD)
		if resolveErr != nil {
			return resolveErr
		}
	}
	for _, field := range stmt.ClassFields {
		resolveErr := r.resolveExpr(field)
		if resolveErr != nil {
			return resolveErr
		}
	}
	for _, field := range stmt.InstanceFields {
		resolveErr := r.resolveExpr(field)
		if resolveErr != nil {
			return resolveErr
		}
	}

	r.endScope()
	if stmt.SuperClass != nil {
		r.endScope()
	}
	return nil
}

func (r *Resolver) visitDoWhileStmt(stmt DoWhile) error {
	resolveErr := r.resolveExpr(stmt.Condition)
	if resolveErr != nil {
		return resolveErr
	}
	return r.resolveStmt(stmt.Body)
}

func (r *Resolver) visitEnumStmt(stmt Enum) error {
	declareErr := r.declare(stmt.Name)
	if declareErr != nil {
		return declareErr
	}
	r.define(stmt.Name)
	return nil
}

func (r *Resolver) visitExpressionStmt(stmt Expression) error {
	return r.resolveExpr(stmt.Expression)
}

func (r *Resolver) visitForStmt(stmt For) error {
	r.beginScope()
	defer r.endScope()
	resolveErr := r.resolveStmt(stmt.Initializer)
	if resolveErr != nil {
		return resolveErr
	}
	resolveErr = r.resolveExpr(stmt.Condition)
	if resolveErr != nil {
		return resolveErr
	}
	resolveErr = r.resolveExpr(stmt.Increment)
	if resolveErr != nil {
		return resolveErr
	}
	return r.resolveStmt(stmt.Body)
}

func (r *Resolver) visitForEachStmt(stmt ForEach) error {
	resolveErr := r.resolveExpr(stmt.Iterable)
	if resolveErr != nil {
		return resolveErr
	}

	r.beginScope()
	defer r.endScope()

	declareErr := r.declare(stmt.VariableName)
	if declareErr != nil {
		return declareErr
	}
	r.define(stmt.VariableName)

	visitVariableNameErr := r.visitVariableExpr(Variable{stmt.VariableName})
	if visitVariableNameErr != nil {
		return visitVariableNameErr
	}

	switch body := stmt.Body.(type) {
	case Block:
		return r.Resolve(body.Statements)
	default:
		return r.resolveStmt(body)
	}
}

func (r *Resolver) visitFunctionExpr(expr FunctionExpr) error {
	return r.resolveFunction(expr, functiontype.FUNCTION)
}

func (r *Resolver) visitFunctionStmt(stmt Function) error {
	declareErr := r.declare(stmt.Name)
	if declareErr != nil {
		return declareErr
	}
	r.define(stmt.Name)
	return r.resolveFunction(stmt.Function, functiontype.FUNCTION)
}

func (r *Resolver) visitGetExpr(expr Get) error {
	return r.resolveExpr(expr.Object)
}

func (r *Resolver) visitGroupingExpr(expr Grouping) error {
	return r.resolveExpr(expr.Expression)
}

func (r *Resolver) visitIncludeStmt(stmt Include) error {
	return r.resolveExpr(stmt.ImportFile)
}

func (r *Resolver) visitIndexExpr(expr Index) error {
	resolveErr := r.resolveExpr(expr.IndexElement)
	if resolveErr != nil {
		return resolveErr
	}
	resolveErr = r.resolveExpr(expr.Index)
	if resolveErr != nil {
		return resolveErr
	}
	return r.resolveExpr(expr.IndexEnd)
}

func (r *Resolver) visitIncrementExpr(expr Increment) error {
	resolveErr := r.resolveExpr(expr.Target)
	if resolveErr != nil {
		return resolveErr
	}
	if variable, ok := expr.Target.(Variable); ok {
		r.resolveLocal(Assign{Name: variable.Name}, variable.Name)
	}
	return nil
}

func (r *Resolver) visitListExpr(expr List) error {
	for _, element := range expr.Elements {
		resolveErr := r.resolveExpr(element)
		if resolveErr != nil {
			return resolveErr
		}
	}
	return nil
}

func (r *Resolver) visitLoopStmt(stmt Loop) error {
	return r.resolveStmt(stmt.LoopBlock)
}

func (r *Resolver) visitIfStmt(stmt If) error {
	resolveErr := r.resolveExpr(stmt.Condition)
	if resolveErr != nil {
		return resolveErr
	}
	resolveErr = r.resolveStmt(stmt.ThenBranch)
	if resolveErr != nil {
		return resolveErr
	}
	if stmt.ElseBranch != nil {
		resolveErr = r.resolveStmt(stmt.ElseBranch)
		if resolveErr != nil {
			return resolveErr
		}
	}
	return nil
}

func (r *Resolver) visitLogicalExpr(expr Logical) error {
	resolveErr := r.resolveExpr(expr.Left)
	if resolveErr != nil {
		return resolveErr
	}
	return r.resolveExpr(expr.Right)
}

func (r *Resolver) visitPrintStmt(stmt Print) error {
	return r.resolveExpr(stmt.Expression)
}

func (r *Resolver) visitRangeExpr(expr Range) error {
	resolveErr := r.resolveExpr(expr.Start)
	if resolveErr != nil {
		return resolveErr
	}
	resolveErr = r.resolveExpr(expr.Stop)
	if resolveErr != nil {
		return resolveErr
	}
	return r.resolveExpr(expr.Step)
}

func (r *Resolver) visitRepeatStmt(stmt Repeat) error {
	resolveErr := r.resolveExpr(stmt.Expression)
	if resolveErr != nil {
		return resolveErr
	}
	return r.resolveStmt(stmt.Body)
}

func (r *Resolver) visitReturnStmt(stmt Return) error {
	if r.CurrentFunction == functiontype.NONE {
		return loxerror.RuntimeError(stmt.Keyword, "Can't return from top-level code.")
	}
	if stmt.Value != nil {
		if r.CurrentFunction == functiontype.INITIALIZER {
			return loxerror.RuntimeError(stmt.Keyword, "Can't return a value from an initializer.")
		}
		return r.resolveExpr(stmt.Value)
	}
	return nil
}

func (r *Resolver) visitSwitchStmt(stmt Switch) error {
	r.beginScope()
	defer r.endScope()
	resolveErr := r.resolveExpr(stmt.Expr)
	if resolveErr != nil {
		return resolveErr
	}
	for _, c := range stmt.Cases {
		resolveErr = r.resolveExpr(c.Expr)
		if resolveErr != nil {
			return resolveErr
		}
		for _, s := range c.Statements {
			resolveErr = r.resolveStmt(s)
			if resolveErr != nil {
				return resolveErr
			}
		}
	}
	for _, s := range stmt.Default {
		resolveErr = r.resolveStmt(s)
		if resolveErr != nil {
			return resolveErr
		}
	}
	return nil
}

func (r *Resolver) visitSetExpr(expr Set) error {
	resolveErr := r.resolveExpr(expr.Value)
	if resolveErr != nil {
		return resolveErr
	}
	return r.resolveExpr(expr.Object)
}

func (r *Resolver) visitCompoundSetExpr(expr CompoundSet) error {
	resolveErr := r.resolveExpr(expr.Object)
	if resolveErr != nil {
		return resolveErr
	}
	return r.resolveExpr(expr.Value)
}

func (r *Resolver) visitCompoundSetObjectExpr(expr CompoundSetObject) error {
	resolveErr := r.resolveExpr(expr.Object)
	if resolveErr != nil {
		return resolveErr
	}
	return r.resolveExpr(expr.Value)
}

func (r *Resolver) visitSpreadExpr(expr Spread) error {
	return r.resolveExpr(expr.Iterable)
}

func (r *Resolver) visitSuperExpr(expr Super) error {
	if r.CurrentClass == classtype.NONE {
		return loxerror.RuntimeError(expr.Keyword, "Can't use 'super' outside of a class.")
	} else if r.CurrentClass != classtype.SUBCLASS {
		return loxerror.RuntimeError(expr.Keyword, "Can't use 'super' in a class with no superclass.")
	}
	r.resolveLocal(expr, expr.Keyword)
	return nil
}

func (r *Resolver) visitThrowStmt(stmt Throw) error {
	return r.resolveExpr(stmt.Value)
}

func (r *Resolver) visitTernaryExpr(expr Ternary) error {
	resolveErr := r.resolveExpr(expr.Condition)
	if resolveErr != nil {
		return resolveErr
	}
	resolveErr = r.resolveExpr(expr.TrueExpr)
	if resolveErr != nil {
		return resolveErr
	}
	return r.resolveExpr(expr.FalseExpr)
}

func (r *Resolver) visitThisExpr(expr This) error {
	if r.CurrentClass == classtype.NONE {
		return loxerror.RuntimeError(expr.Keyword, "Can't use 'this' outside of a class.")
	}
	r.resolveLocal(expr, expr.Keyword)
	return nil
}

func (r *Resolver) visitTryCatchFinallyStmt(stmt TryCatchFinally) error {
	resolveErr := r.resolveStmt(stmt.TryBlock)
	if resolveErr != nil {
		return resolveErr
	}

	if stmt.CatchBlock != nil {
		r.beginScope()
		if stmt.CatchName != nil {
			declareErr := r.declare(stmt.CatchName)
			if declareErr != nil {
				return declareErr
			}
			r.define(stmt.CatchName)
			visitCatchNameErr := r.visitVariableExpr(Variable{stmt.CatchName})
			if visitCatchNameErr != nil {
				return visitCatchNameErr
			}
		}
		resolveErr = r.Resolve(stmt.CatchBlock.(Block).Statements)
		if resolveErr != nil {
			return resolveErr
		}
		r.endScope()
	}
	if stmt.FinallyBlock != nil {
		resolveErr = r.resolveStmt(stmt.FinallyBlock)
		if resolveErr != nil {
			return resolveErr
		}
	}

	return nil
}

func (r *Resolver) visitUnaryExpr(expr Unary) error {
	return r.resolveExpr(expr.Right)
}

func (r *Resolver) visitVarStmt(stmt Var) error {
	declareErr := r.declare(stmt.Name)
	if declareErr != nil {
		return declareErr
	}
	if stmt.Initializer != nil {
		resolveErr := r.resolveExpr(stmt.Initializer)
		if resolveErr != nil {
			return resolveErr
		}
	}
	r.define(stmt.Name)
	return nil
}

func (r *Resolver) visitVariableExpr(expr Variable) error {
	if !r.Scopes.IsEmpty() {
		scopes := r.Scopes.Peek()
		value, ok := scopes[expr.Name.Lexeme]
		if ok && !value {
			return loxerror.RuntimeError(expr.Name, "Can't read local variable in its own initializer.")
		}
	}
	r.resolveLocal(expr, expr.Name)
	return nil
}

func (r *Resolver) visitWhileStmt(stmt While) error {
	resolveErr := r.resolveExpr(stmt.Condition)
	if resolveErr != nil {
		return resolveErr
	}
	return r.resolveStmt(stmt.Body)
}
