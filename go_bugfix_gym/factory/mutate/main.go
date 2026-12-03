// Command mutate injects one small bug into a Go source file.
//
//	mutate list  <file.go>           print every mutation site as JSON
//	mutate apply <file.go> <site-id>  print the file with that one mutation applied
//
// Sites are numbered in a fixed walk order of the syntax tree, so the same
// file always yields the same ids. "apply" re-walks the tree and changes only
// the node whose id matches, then prints the file with go/format.
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"strconv"
)

// Site is one place a mutation can be applied.
type Site struct {
	ID          int    `json:"id"`
	Operator    string `json:"operator"`
	Line        int    `json:"line"`
	Original    string `json:"original"`
	Replacement string `json:"replacement"`
}

// Each operator swaps one token for a plausible wrong one: the kind of slip
// a human makes (off-by-one boundary, wrong sign, forgotten call).
var comparisonFlips = map[token.Token]token.Token{
	token.LSS: token.LEQ, token.LEQ: token.LSS,
	token.GTR: token.GEQ, token.GEQ: token.GTR,
	token.EQL: token.NEQ, token.NEQ: token.EQL,
}

var arithmeticSwaps = map[token.Token]token.Token{
	token.ADD: token.SUB, token.SUB: token.ADD,
	token.MUL: token.QUO, token.QUO: token.MUL,
}

// walker visits every candidate node in a fixed order. With targetID < 0 it
// only records sites; otherwise it mutates the node whose id == targetID.
type walker struct {
	fileSet  *token.FileSet
	sites    []Site
	targetID int
	applied  bool
}

func (walker *walker) nextSite(operator string, position token.Pos, original, replacement string) bool {
	site := Site{
		ID:          len(walker.sites),
		Operator:    operator,
		Line:        walker.fileSet.Position(position).Line,
		Original:    original,
		Replacement: replacement,
	}
	walker.sites = append(walker.sites, site)
	return site.ID == walker.targetID
}

func (walker *walker) visit(node ast.Node) bool {
	switch typed := node.(type) {
	case *ast.BinaryExpr:
		// flip_comparison: < becomes <=, == becomes !=, ...
		if flipped, ok := comparisonFlips[typed.Op]; ok {
			if walker.nextSite("flip_comparison", typed.OpPos, typed.Op.String(), flipped.String()) {
				typed.Op = flipped
				walker.applied = true
			}
		}
		// swap_arithmetic: + becomes -, * becomes /
		if swapped, ok := arithmeticSwaps[typed.Op]; ok {
			if walker.nextSite("swap_arithmetic", typed.OpPos, typed.Op.String(), swapped.String()) {
				typed.Op = swapped
				walker.applied = true
			}
		}
	case *ast.IfStmt:
		// negate_condition: if x { ... } becomes if !(x) { ... }
		if walker.nextSite("negate_condition", typed.If, "if cond", "if !(cond)") {
			typed.Cond = &ast.UnaryExpr{Op: token.NOT, X: &ast.ParenExpr{X: typed.Cond}}
			walker.applied = true
		}
	case *ast.BasicLit:
		// off_by_one: integer literal n becomes n+1
		if typed.Kind == token.INT {
			value, err := strconv.Atoi(typed.Value)
			if err == nil {
				replacement := strconv.Itoa(value + 1)
				if walker.nextSite("off_by_one", typed.ValuePos, typed.Value, replacement) {
					typed.Value = replacement
					walker.applied = true
				}
			}
		}
	case *ast.BlockStmt:
		// delete_call: drop a statement that is only a function call,
		// e.g. a forgotten cache.recency.MoveToFront(node).
		kept := typed.List[:0:0]
		for _, statement := range typed.List {
			expressionStatement, isExpression := statement.(*ast.ExprStmt)
			_, isCall := func() (*ast.CallExpr, bool) {
				if !isExpression {
					return nil, false
				}
				call, ok := expressionStatement.X.(*ast.CallExpr)
				return call, ok
			}()
			if isCall && walker.nextSite("delete_call", statement.Pos(), "call statement", "(deleted)") {
				walker.applied = true
				continue
			}
			kept = append(kept, statement)
		}
		typed.List = kept
	}
	return true
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: mutate list <file.go> | mutate apply <file.go> <site-id>")
		os.Exit(2)
	}
	command, path := os.Args[1], os.Args[2]

	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, path, nil, parser.ParseComments)
	if err != nil {
		fmt.Fprintln(os.Stderr, "parse:", err)
		os.Exit(1)
	}

	walker := &walker{fileSet: fileSet, targetID: -1}
	if command == "apply" {
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "apply needs a site id")
			os.Exit(2)
		}
		walker.targetID, err = strconv.Atoi(os.Args[3])
		if err != nil {
			fmt.Fprintln(os.Stderr, "bad site id:", err)
			os.Exit(2)
		}
	}
	ast.Inspect(file, walker.visit)

	switch command {
	case "list":
		encoded, _ := json.Marshal(walker.sites)
		fmt.Println(string(encoded))
	case "apply":
		if !walker.applied {
			fmt.Fprintf(os.Stderr, "no site with id %d (file has %d sites)\n", walker.targetID, len(walker.sites))
			os.Exit(1)
		}
		if err := format.Node(os.Stdout, fileSet, file); err != nil {
			fmt.Fprintln(os.Stderr, "format:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command", command)
		os.Exit(2)
	}
}
