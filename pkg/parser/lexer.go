package parser

//go:generate ragel -Z -G2 machine.rl

import (
	"fmt"
	"go/token"
	"os"
)

type lexerToken struct{ Sym, Pos, End, Prev int }

type LexResult struct {
	File     *token.File
	Data     []byte
	Tokens   []lexerToken
	Comments []lexerToken
}

var fileset = token.NewFileSet()

func newLexResult(path string, size int) *LexResult {
	if path == "" {
		path = "(string)"
	}
	return &LexResult{File: fileset.AddFile(path, -1, size)}
}

func (r *LexResult) At(offset int) string {
	p := r.File.Position(r.File.Pos(offset))
	return fmt.Sprintf("%s:%d:%d: ", p.Filename, p.Line, p.Column)
}

func (r *LexResult) TokenBytes(i int) []byte {
	tok := r.Tokens[i]
	return r.Data[tok.Pos:tok.End]
}

func (r *LexResult) TokenString(i int) string {
	return string(r.TokenBytes(i))
}

func (r *LexResult) Last() string {
	tok := r.Tokens[len(r.Tokens)-1]
	return r.At(tok.Pos) + symString(tok.Sym)
}

func (r *LexResult) Errorf(format string, a ...interface{}) error {
	return fmt.Errorf("%s "+format, append([]interface{}{r.Last()}, a...))
}

func symString(sym int) string {
	if sym >= yyPrivate-1 && sym < yyPrivate+len(yyToknames) {
		return yyToknames[sym-yyPrivate+1]
	}
	return fmt.Sprintf("'%c'", sym)
}

func (tok lexerToken) String() string {
	return fmt.Sprintf("%d-%d:%s", tok.Pos, tok.End, symString(tok.Sym))
}

func lex(data []byte, path string) (r *LexResult, err error) {
	r = newLexResult(path, len(data))
	err = lexData(data, r)
	return
}

func lexFile(path string) (r *LexResult, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return lex(data, path)
}

type Backrefs [][2]int

func (stack *Backrefs) Push(i, fin int) {
	*stack = append(*stack, [2]int{i, fin})
}

func (stack *Backrefs) Pop() (i, fin int) {
	backref := (*stack)[len(*stack)-1]
	*stack = (*stack)[:len(*stack)-1]
	return backref[0], backref[1]
}
