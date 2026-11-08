package clone

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/token"
	"strings"
)

// builtInIdentifiers contains Go built-in types, constants, and built-in functions
// that retain their semantic identity even in normalized representations.
var builtInIdentifiers = map[string]bool{
	"bool": true, "byte": true, "complex64": true, "complex128": true,
	"error": true, "float32": true, "float64": true, "int": true,
	"int8": true, "int16": true, "int32": true, "int64": true,
	"rune": true, "string": true, "uint": true, "uint8": true,
	"uint16": true, "uint32": true, "uint64": true, "uintptr": true,
	"true": true, "false": true, "iota": true, "nil": true,
	"append": true, "cap": true, "close": true, "complex": true,
	"copy": true, "delete": true, "imag": true, "len": true,
	"make": true, "new": true, "panic": true, "print": true,
	"println": true, "real": true, "recover": true, "any": true,
	"comparable": true,
}

// Normalizer traverses an AST subtree and extracts exact and normalized token streams.
type Normalizer struct {
	exactTokens      []string
	normalizedTokens []string
	identMap         map[string]string
	nextIdentID      int
	nodeCount        int
}

// NewNormalizer creates a new AST Normalizer instance.
func NewNormalizer() *Normalizer {
	return &Normalizer{
		exactTokens:      make([]string, 0, 128),
		normalizedTokens: make([]string, 0, 128),
		identMap:         make(map[string]string),
		nextIdentID:      0,
		nodeCount:        0,
	}
}

// Normalize processes an AST node and returns exact tokens, normalized tokens,
// and node count.
func (n *Normalizer) Normalize(node ast.Node) (exactTokens []string, normTokens []string, nodeCount int) {
	n.walk(node)
	return n.exactTokens, n.normalizedTokens, n.nodeCount
}

// HashTokens computes a SHA256 hex digest of a token stream.
func HashTokens(tokens []string) string {
	hasher := sha256.New()
	for _, tok := range tokens {
		hasher.Write([]byte(tok))
		hasher.Write([]byte{'\n'})
	}
	return hex.EncodeToString(hasher.Sum(nil))
}

func (n *Normalizer) emit(exactTok, normTok string) {
	n.exactTokens = append(n.exactTokens, exactTok)
	n.normalizedTokens = append(n.normalizedTokens, normTok)
}

func (n *Normalizer) emitSame(tok string) {
	n.exactTokens = append(n.exactTokens, tok)
	n.normalizedTokens = append(n.normalizedTokens, tok)
}

func (n *Normalizer) normalizeIdent(name string) string {
	if builtInIdentifiers[name] {
		return "BUILTIN:" + name
	}
	if norm, exists := n.identMap[name]; exists {
		return norm
	}
	norm := fmt.Sprintf("$v%d", n.nextIdentID)
	n.nextIdentID++
	n.identMap[name] = norm
	return norm
}

func (n *Normalizer) walk(node ast.Node) {
	if node == nil {
		return
	}
	n.nodeCount++

	switch x := node.(type) {
	case *ast.FuncDecl:
		n.emitSame("FUNC")
		if x.Recv != nil {
			n.emitSame("RECV")
			n.walk(x.Recv)
		}
		if x.Name != nil {
			n.emit("ID:"+x.Name.Name, n.normalizeIdent(x.Name.Name))
		}
		if x.Type != nil {
			n.walk(x.Type)
		}
		if x.Body != nil {
			n.walk(x.Body)
		}

	case *ast.FuncType:
		n.emitSame("FUNCTYPE")
		if x.TypeParams != nil {
			n.emitSame("TYPEPARAMS")
			n.walk(x.TypeParams)
		}
		if x.Params != nil {
			n.emitSame("PARAMS")
			n.walk(x.Params)
		}
		if x.Results != nil {
			n.emitSame("RESULTS")
			n.walk(x.Results)
		}

	case *ast.FieldList:
		n.emitSame("(")
		for _, field := range x.List {
			n.walk(field)
		}
		n.emitSame(")")

	case *ast.Field:
		n.emitSame("FIELD")
		for _, name := range x.Names {
			n.walk(name)
		}
		if x.Type != nil {
			n.walk(x.Type)
		}

	case *ast.BlockStmt:
		n.emitSame("{")
		for _, stmt := range x.List {
			n.walk(stmt)
		}
		n.emitSame("}")

	case *ast.DeclStmt:
		n.walk(x.Decl)

	case *ast.GenDecl:
		n.emitSame("GENDECL:" + x.Tok.String())
		for _, spec := range x.Specs {
			n.walk(spec)
		}

	case *ast.ValueSpec:
		n.emitSame("VALUESPEC")
		for _, name := range x.Names {
			n.walk(name)
		}
		if x.Type != nil {
			n.walk(x.Type)
		}
		for _, val := range x.Values {
			n.walk(val)
		}

	case *ast.TypeSpec:
		n.emitSame("TYPESPEC")
		n.walk(x.Name)
		n.walk(x.Type)

	case *ast.AssignStmt:
		n.emitSame("ASSIGN:" + x.Tok.String())
		n.emitSame("LHS")
		for _, expr := range x.Lhs {
			n.walk(expr)
		}
		n.emitSame("RHS")
		for _, expr := range x.Rhs {
			n.walk(expr)
		}

	case *ast.IfStmt:
		n.emitSame("IF")
		if x.Init != nil {
			n.emitSame("INIT")
			n.walk(x.Init)
		}
		n.emitSame("COND")
		n.walk(x.Cond)
		n.emitSame("THEN")
		n.walk(x.Body)
		if x.Else != nil {
			n.emitSame("ELSE")
			n.walk(x.Else)
		}

	case *ast.ForStmt:
		n.emitSame("FOR")
		if x.Init != nil {
			n.emitSame("INIT")
			n.walk(x.Init)
		}
		if x.Cond != nil {
			n.emitSame("COND")
			n.walk(x.Cond)
		}
		if x.Post != nil {
			n.emitSame("POST")
			n.walk(x.Post)
		}
		n.walk(x.Body)

	case *ast.RangeStmt:
		n.emitSame("RANGE:" + x.Tok.String())
		if x.Key != nil {
			n.emitSame("KEY")
			n.walk(x.Key)
		}
		if x.Value != nil {
			n.emitSame("VAL")
			n.walk(x.Value)
		}
		n.emitSame("X")
		n.walk(x.X)
		n.walk(x.Body)

	case *ast.SwitchStmt:
		n.emitSame("SWITCH")
		if x.Init != nil {
			n.walk(x.Init)
		}
		if x.Tag != nil {
			n.walk(x.Tag)
		}
		n.walk(x.Body)

	case *ast.TypeSwitchStmt:
		n.emitSame("TYPESWITCH")
		if x.Init != nil {
			n.walk(x.Init)
		}
		n.walk(x.Assign)
		n.walk(x.Body)

	case *ast.CaseClause:
		if len(x.List) > 0 {
			n.emitSame("CASE")
			for _, expr := range x.List {
				n.walk(expr)
			}
		} else {
			n.emitSame("DEFAULT")
		}
		n.emitSame("BODY")
		for _, stmt := range x.Body {
			n.walk(stmt)
		}

	case *ast.ReturnStmt:
		n.emitSame("RETURN")
		for _, result := range x.Results {
			n.walk(result)
		}

	case *ast.BranchStmt:
		n.emitSame("BRANCH:" + x.Tok.String())
		if x.Label != nil {
			n.walk(x.Label)
		}

	case *ast.IncDecStmt:
		n.emitSame("INCDEC:" + x.Tok.String())
		n.walk(x.X)

	case *ast.ExprStmt:
		n.emitSame("EXPRSTMT")
		n.walk(x.X)

	case *ast.DeferStmt:
		n.emitSame("DEFER")
		n.walk(x.Call)

	case *ast.GoStmt:
		n.emitSame("GO")
		n.walk(x.Call)

	case *ast.SendStmt:
		n.emitSame("SEND")
		n.walk(x.Chan)
		n.walk(x.Value)

	case *ast.SelectStmt:
		n.emitSame("SELECT")
		n.walk(x.Body)

	case *ast.CommClause:
		if x.Comm != nil {
			n.emitSame("COMM")
			n.walk(x.Comm)
		} else {
			n.emitSame("DEFAULT_COMM")
		}
		for _, stmt := range x.Body {
			n.walk(stmt)
		}

	case *ast.Ident:
		norm := n.normalizeIdent(x.Name)
		n.emit("ID:"+x.Name, norm)

	case *ast.BasicLit:
		exact := fmt.Sprintf("LIT:%s:%s", x.Kind.String(), x.Value)
		norm := fmt.Sprintf("LIT:%s", x.Kind.String())
		n.emit(exact, norm)

	case *ast.CompositeLit:
		n.emitSame("COMPLIT")
		if x.Type != nil {
			n.walk(x.Type)
		}
		n.emitSame("{")
		for _, elt := range x.Elts {
			n.walk(elt)
		}
		n.emitSame("}")

	case *ast.KeyValueExpr:
		n.emitSame("KEYVAL")
		n.walk(x.Key)
		n.walk(x.Value)

	case *ast.CallExpr:
		n.emitSame("CALL")
		n.walk(x.Fun)
		n.emitSame("(")
		for _, arg := range x.Args {
			n.walk(arg)
		}
		if x.Ellipsis != token.NoPos {
			n.emitSame("...")
		}
		n.emitSame(")")

	case *ast.SelectorExpr:
		n.emitSame("SEL")
		n.walk(x.X)
		n.walk(x.Sel)

	case *ast.IndexExpr:
		n.emitSame("INDEX")
		n.walk(x.X)
		n.walk(x.Index)

	case *ast.IndexListExpr:
		n.emitSame("INDEXLIST")
		n.walk(x.X)
		for _, idx := range x.Indices {
			n.walk(idx)
		}

	case *ast.SliceExpr:
		n.emitSame("SLICE")
		n.walk(x.X)
		if x.Low != nil {
			n.walk(x.Low)
		}
		if x.High != nil {
			n.walk(x.High)
		}
		if x.Max != nil {
			n.walk(x.Max)
		}

	case *ast.TypeAssertExpr:
		n.emitSame("TYPEASSERT")
		n.walk(x.X)
		if x.Type != nil {
			n.walk(x.Type)
		}

	case *ast.UnaryExpr:
		n.emitSame("UNOP:" + x.Op.String())
		n.walk(x.X)

	case *ast.BinaryExpr:
		n.emitSame("BINOP:" + x.Op.String())
		n.walk(x.X)
		n.walk(x.Y)

	case *ast.ParenExpr:
		n.emitSame("PAREN")
		n.walk(x.X)

	case *ast.StarExpr:
		n.emitSame("STAR")
		n.walk(x.X)

	case *ast.ArrayType:
		n.emitSame("ARRAY")
		if x.Len != nil {
			n.walk(x.Len)
		}
		n.walk(x.Elt)

	case *ast.MapType:
		n.emitSame("MAP")
		n.walk(x.Key)
		n.walk(x.Value)

	case *ast.ChanType:
		n.emitSame("CHAN:" + fmt.Sprintf("%d", x.Dir))
		n.walk(x.Value)

	case *ast.InterfaceType:
		n.emitSame("INTERFACE")
		if x.Methods != nil {
			n.walk(x.Methods)
		}

	case *ast.StructType:
		n.emitSame("STRUCT")
		if x.Fields != nil {
			n.walk(x.Fields)
		}

	case *ast.FuncLit:
		n.emitSame("FUNCLIT")
		n.walk(x.Type)
		n.walk(x.Body)

	default:
		// For unhandled specific AST nodes, emit node type token to preserve tree footprint
		typeName := fmt.Sprintf("AST:%T", node)
		n.emitSame(typeName)
	}
}

// TokenString formats tokens into a space-separated string for inspection or debugging.
func TokenString(tokens []string) string {
	return strings.Join(tokens, " ")
}
