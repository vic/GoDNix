package compiler

import (
	"fmt"
	"strconv"

	"github.com/vic/godnet/pkg/lambda"
	"github.com/vic/godnix/pkg/parser"
)

// Translator converts Nix AST to Lambda calculus terms
type Translator struct {
	parser *parser.Parser
}

// NewTranslator creates a new Nix to Lambda translator
func NewTranslator(p *parser.Parser) *Translator {
	return &Translator{parser: p}
}

// Translate converts the parsed Nix AST to a Lambda term
func (t *Translator) Translate() (lambda.Term, error) {
	if t.parser.Result == nil {
		return nil, fmt.Errorf("no parse result available")
	}
	return t.translateNode(t.parser.Result)
}

func (t *Translator) translateNode(n *parser.Node) (lambda.Term, error) {
	switch n.Type {
	case parser.IntNode:
		return t.translateInt(n)
	case parser.IDNode:
		return t.translateID(n)
	case parser.FunctionNode:
		return t.translateFunction(n)
	case parser.LetNode:
		return t.translateLet(n)
	case parser.ApplyNode:
		return t.translateApply(n)
	case parser.ParensNode:
		return t.translateParens(n)
	default:
		if n.Type >= parser.OpNode {
			return t.translateOp(n)
		}
		return nil, fmt.Errorf("unsupported node type: %s", n.Type)
	}
}

func (t *Translator) translateInt(n *parser.Node) (lambda.Term, error) {
	if len(n.Tokens) == 0 {
		return nil, fmt.Errorf("int node has no tokens")
	}

	intStr := t.parser.TokenString(n.Tokens[0])
	val, err := strconv.ParseInt(intStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid integer: %s", intStr)
	}

	// Encode integer as Church numeral
	return t.encodeChurchNumeral(int(val)), nil
}

func (t *Translator) translateID(n *parser.Node) (lambda.Term, error) {
	if len(n.Tokens) == 0 {
		return nil, fmt.Errorf("id node has no tokens")
	}

	name := t.parser.TokenString(n.Tokens[0])
	return lambda.Var{Name: name}, nil
}

func (t *Translator) translateFunction(n *parser.Node) (lambda.Term, error) {
	if len(n.Nodes) < 2 {
		return nil, fmt.Errorf("function node needs at least 2 child nodes")
	}

	// First node is the argument pattern
	argNode := n.Nodes[0]
	bodyNode := n.Nodes[1]

	var argName string

	// Handle different argument patterns
	switch argNode.Type {
	case parser.IDNode:
		// Direct identifier: x: body
		argName = t.parser.TokenString(argNode.Tokens[0])

	case parser.ArgNode:
		// Wrapped in ArgNode
		if len(argNode.Nodes) == 0 || argNode.Nodes[0].Type != parser.IDNode {
			return nil, fmt.Errorf("function argument must be an identifier")
		}
		argName = t.parser.TokenString(argNode.Nodes[0].Tokens[0])

	default:
		return nil, fmt.Errorf("unsupported function argument type: %s", argNode.Type)
	}

	body, err := t.translateNode(bodyNode)
	if err != nil {
		return nil, err
	}

	return lambda.Abs{Arg: argName, Body: body}, nil
}

func (t *Translator) translateLet(n *parser.Node) (lambda.Term, error) {
	if len(n.Nodes) < 2 {
		return nil, fmt.Errorf("let node needs at least 2 child nodes")
	}

	// First node is bindings, last node is body
	bindsNode := n.Nodes[0]
	bodyNode := n.Nodes[len(n.Nodes)-1]

	if bindsNode.Type != parser.BindsNode {
		return nil, fmt.Errorf("expected binds node, got %s", bindsNode.Type)
	}

	body, err := t.translateNode(bodyNode)
	if err != nil {
		return nil, err
	}

	// Process bindings in reverse order (desugar from inside out)
	for i := len(bindsNode.Nodes) - 1; i >= 0; i-- {
		bindNode := bindsNode.Nodes[i]
		if bindNode.Type != parser.BindNode {
			continue
		}

		if len(bindNode.Nodes) < 2 {
			return nil, fmt.Errorf("bind node needs at least 2 child nodes")
		}

		// First child is attrpath (name), second is value
		attrPath := bindNode.Nodes[0]
		if attrPath.Type != parser.AttrPathNode || len(attrPath.Nodes) == 0 {
			return nil, fmt.Errorf("invalid bind attrpath")
		}

		nameNode := attrPath.Nodes[0]
		if nameNode.Type != parser.IDNode {
			return nil, fmt.Errorf("bind name must be an identifier")
		}

		name := t.parser.TokenString(nameNode.Tokens[0])

		val, err := t.translateNode(bindNode.Nodes[1])
		if err != nil {
			return nil, err
		}

		// Desugar: let x = v in body -> (λx. body) v
		body = lambda.App{
			Fun: lambda.Abs{Arg: name, Body: body},
			Arg: val,
		}
	}

	return body, nil
}

func (t *Translator) translateApply(n *parser.Node) (lambda.Term, error) {
	if len(n.Nodes) < 2 {
		return nil, fmt.Errorf("apply node needs at least 2 child nodes")
	}

	fun, err := t.translateNode(n.Nodes[0])
	if err != nil {
		return nil, err
	}

	arg, err := t.translateNode(n.Nodes[1])
	if err != nil {
		return nil, err
	}

	return lambda.App{Fun: fun, Arg: arg}, nil
}

func (t *Translator) translateParens(n *parser.Node) (lambda.Term, error) {
	if len(n.Nodes) == 0 {
		return nil, fmt.Errorf("parens node has no child")
	}
	return t.translateNode(n.Nodes[0])
}

func (t *Translator) translateOp(n *parser.Node) (lambda.Term, error) {
	opType := n.Type - parser.OpNode

	// For now, only support + operator
	if opType != '+' {
		return nil, fmt.Errorf("unsupported operator: %s", n.Type)
	}

	if len(n.Nodes) < 2 {
		return nil, fmt.Errorf("binary operator needs 2 operands")
	}

	left, err := t.translateNode(n.Nodes[0])
	if err != nil {
		return nil, err
	}

	right, err := t.translateNode(n.Nodes[1])
	if err != nil {
		return nil, err
	}

	// Translate + using Church numeral addition
	// add = λm. λn. λf. λx. m f (n f x)
	return t.createAddition(left, right), nil
}

// encodeChurchNumeral creates a Church numeral for the given integer
// n = λf. λx. f (f (... (f x) ...))  [n times]
func (t *Translator) encodeChurchNumeral(n int) lambda.Term {
	if n < 0 {
		// For simplicity, treat negative numbers as 0
		n = 0
	}

	// λf. λx. f^n x
	var body lambda.Term = lambda.Var{Name: "x"}
	for i := 0; i < n; i++ {
		body = lambda.App{
			Fun: lambda.Var{Name: "f"},
			Arg: body,
		}
	}

	return lambda.Abs{
		Arg: "f",
		Body: lambda.Abs{
			Arg:  "x",
			Body: body,
		},
	}
}

// createAddition creates Church numeral addition: m + n
// add = λm. λn. λf. λx. m f (n f x)
func (t *Translator) createAddition(m, n lambda.Term) lambda.Term {
	// (λm. λn. λf. λx. m f (n f x)) m n
	addLambda := lambda.Abs{
		Arg: "m",
		Body: lambda.Abs{
			Arg: "n",
			Body: lambda.Abs{
				Arg: "f",
				Body: lambda.Abs{
					Arg: "x",
					Body: lambda.App{
						Fun: lambda.App{
							Fun: lambda.Var{Name: "m"},
							Arg: lambda.Var{Name: "f"},
						},
						Arg: lambda.App{
							Fun: lambda.App{
								Fun: lambda.Var{Name: "n"},
								Arg: lambda.Var{Name: "f"},
							},
							Arg: lambda.Var{Name: "x"},
						},
					},
				},
			},
		},
	}

	return lambda.App{
		Fun: lambda.App{
			Fun: addLambda,
			Arg: m,
		},
		Arg: n,
	}
}
