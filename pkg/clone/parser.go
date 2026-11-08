package clone

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ParseDirectory recursively scans the target directory and extracts candidate CodeBlocks.
func ParseDirectory(opts DetectionOptions) ([]*CodeBlock, *token.FileSet, error) {
	fset := token.NewFileSet()
	var blocks []*CodeBlock

	cleanRoot := filepath.Clean(opts.Path)
	info, err := os.Stat(cleanRoot)
	if err != nil {
		return nil, nil, fmt.Errorf("unable to access path %q: %w", cleanRoot, err)
	}

	if !info.IsDir() {
		// Single file scan
		if strings.HasSuffix(cleanRoot, ".go") {
			fileBlocks, err := parseFile(cleanRoot, fset, opts)
			if err != nil {
				return nil, nil, err
			}
			return fileBlocks, fset, nil
		}
		return nil, nil, fmt.Errorf("path %q is not a Go source file or directory", cleanRoot)
	}

	err = filepath.WalkDir(cleanRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		name := d.Name()
		if d.IsDir() {
			// Skip standard non-source or metadata directories
			if name == ".git" || name == "vendor" || name == "node_modules" || name == ".agents" || name == ".orchestrator" {
				return filepath.SkipDir
			}
			return nil
		}

		if !strings.HasSuffix(name, ".go") {
			return nil
		}

		if opts.IgnoreTests && strings.HasSuffix(name, "_test.go") {
			return nil
		}

		fileBlocks, parseErr := parseFile(path, fset, opts)
		if parseErr != nil {
			// In case of syntax errors in a single file, skip file or record error
			return nil
		}
		blocks = append(blocks, fileBlocks...)
		return nil
	})

	if err != nil {
		return nil, nil, fmt.Errorf("error walking path %q: %w", cleanRoot, err)
	}

	return blocks, fset, nil
}

// ParseSource parses Go source code from memory and extracts candidate CodeBlocks.
func ParseSource(filename string, src []byte, opts DetectionOptions) ([]*CodeBlock, *token.FileSet, error) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, nil, fmt.Errorf("syntax error in %s: %w", filename, err)
	}

	blocks := extractBlocksFromFile(node, filename, src, fset, opts)
	return blocks, fset, nil
}

func parseFile(filePath string, fset *token.FileSet, opts DetectionOptions) ([]*CodeBlock, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file %s: %w", filePath, err)
	}

	node, err := parser.ParseFile(fset, filePath, content, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse file %s: %w", filePath, err)
	}

	return extractBlocksFromFile(node, filePath, content, fset, opts), nil
}

func extractBlocksFromFile(file *ast.File, filePath string, src []byte, fset *token.FileSet, opts DetectionOptions) []*CodeBlock {
	var blocks []*CodeBlock
	lines := bytes.Split(src, []byte("\n"))

	for _, decl := range file.Decls {
		funcDecl, ok := decl.(*ast.FuncDecl)
		if !ok || funcDecl.Body == nil {
			continue
		}

		startPos := fset.Position(funcDecl.Pos())
		endPos := fset.Position(funcDecl.End())
		lineCount := endPos.Line - startPos.Line + 1

		if lineCount < opts.MinLines {
			continue
		}

		normalizer := NewNormalizer()
		exactToks, normToks, nodeCount := normalizer.Normalize(funcDecl)

		if nodeCount < opts.MinNodes {
			continue
		}

		exactHash := HashTokens(exactToks)
		normHash := HashTokens(normToks)

		// Extract snippet
		snippet := extractSnippet(lines, startPos.Line, endPos.Line)

		// Build descriptive name
		name := funcDecl.Name.Name
		sig := buildSignature(funcDecl)
		if funcDecl.Recv != nil && len(funcDecl.Recv.List) > 0 {
			recvType := extractTypeString(funcDecl.Recv.List[0].Type)
			name = fmt.Sprintf("(%s).%s", recvType, name)
		}

		blockID := fmt.Sprintf("%s:%d:%d:%s", filePath, startPos.Line, endPos.Line, name)

		block := &CodeBlock{
			ID:               blockID,
			FilePath:         filePath,
			Name:             name,
			Signature:        sig,
			StartLine:        startPos.Line,
			EndLine:          endPos.Line,
			LineCount:        lineCount,
			NodeCount:        nodeCount,
			ExactTokens:      exactToks,
			NormalizedTokens: normToks,
			ExactHash:        exactHash,
			NormalizedHash:   normHash,
			SourceSnippet:    snippet,
			ASTNode:          funcDecl,
		}

		blocks = append(blocks, block)

		// Optionally extract inner complex control blocks
		if opts.DetectBlocks {
			innerBlocks := extractInnerBlocks(funcDecl.Body, filePath, lines, fset, opts, name)
			blocks = append(blocks, innerBlocks...)
		}
	}

	return blocks
}

func extractInnerBlocks(body *ast.BlockStmt, filePath string, lines [][]byte, fset *token.FileSet, opts DetectionOptions, parentName string) []*CodeBlock {
	var inner []*CodeBlock

	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil || n == body {
			return true
		}

		var blockStmt *ast.BlockStmt
		var blockLabel string

		switch x := n.(type) {
		case *ast.IfStmt:
			blockStmt = x.Body
			blockLabel = "if-block"
		case *ast.ForStmt:
			blockStmt = x.Body
			blockLabel = "for-block"
		case *ast.RangeStmt:
			blockStmt = x.Body
			blockLabel = "range-block"
		}

		if blockStmt == nil {
			return true
		}

		startPos := fset.Position(n.Pos())
		endPos := fset.Position(n.End())
		lineCount := endPos.Line - startPos.Line + 1

		if lineCount < opts.MinLines {
			return false
		}

		norm := NewNormalizer()
		exactToks, normToks, nodeCount := norm.Normalize(n)

		if nodeCount < opts.MinNodes {
			return false
		}

		name := fmt.Sprintf("%s:%s", parentName, blockLabel)
		blockID := fmt.Sprintf("%s:%d:%d:%s", filePath, startPos.Line, endPos.Line, name)
		snippet := extractSnippet(lines, startPos.Line, endPos.Line)

		inner = append(inner, &CodeBlock{
			ID:               blockID,
			FilePath:         filePath,
			Name:             name,
			Signature:        blockLabel,
			StartLine:        startPos.Line,
			EndLine:          endPos.Line,
			LineCount:        lineCount,
			NodeCount:        nodeCount,
			ExactTokens:      exactToks,
			NormalizedTokens: normToks,
			ExactHash:        HashTokens(exactToks),
			NormalizedHash:   HashTokens(normToks),
			SourceSnippet:    snippet,
			ASTNode:          n,
		})

		return false // don't deeply recurse within inner blocks to prevent duplicate cascading reports
	})

	return inner
}

func extractSnippet(lines [][]byte, startLine, endLine int) string {
	if startLine < 1 {
		startLine = 1
	}
	if endLine > len(lines) {
		endLine = len(lines)
	}
	if startLine > endLine {
		return ""
	}

	var buf strings.Builder
	for i := startLine - 1; i < endLine; i++ {
		buf.Write(lines[i])
		if i < endLine-1 {
			buf.WriteByte('\n')
		}
	}
	return buf.String()
}

func buildSignature(fn *ast.FuncDecl) string {
	var b strings.Builder
	b.WriteString("func ")
	if fn.Recv != nil && len(fn.Recv.List) > 0 {
		b.WriteString("(")
		b.WriteString(extractTypeString(fn.Recv.List[0].Type))
		b.WriteString(") ")
	}
	b.WriteString(fn.Name.Name)
	b.WriteString("(")
	if fn.Type.Params != nil {
		for i, p := range fn.Type.Params.List {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(extractTypeString(p.Type))
		}
	}
	b.WriteString(")")
	if fn.Type.Results != nil {
		b.WriteString(" ")
		if len(fn.Type.Results.List) > 1 {
			b.WriteString("(")
		}
		for i, r := range fn.Type.Results.List {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(extractTypeString(r.Type))
		}
		if len(fn.Type.Results.List) > 1 {
			b.WriteString(")")
		}
	}
	return b.String()
}

func extractTypeString(expr ast.Expr) string {
	if expr == nil {
		return ""
	}
	switch x := expr.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.StarExpr:
		return "*" + extractTypeString(x.X)
	case *ast.SelectorExpr:
		return extractTypeString(x.X) + "." + x.Sel.Name
	case *ast.ArrayType:
		return "[]" + extractTypeString(x.Elt)
	case *ast.MapType:
		return "map[" + extractTypeString(x.Key) + "]" + extractTypeString(x.Value)
	default:
		return "any"
	}
}
