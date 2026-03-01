package dsl

import (
	"fmt"
	"sort"
	"strings"

	"github.com/logstream/logstream/internal/parser"
)

// ---- Lexer ----

type tokenType int

const (
	tokenEOF    tokenType = iota
	tokenIdent            // identifier or keyword (AND, OR, count, by, field names)
	tokenString           // quoted string literal
	tokenEq               // =
	tokenTilde            // ~
	tokenPipe             // |
)

type token struct {
	typ tokenType
	val string
	pos int
}

type lexer struct {
	input string
	pos   int
}

func lex(input string) ([]token, error) {
	l := &lexer{input: input}
	return l.tokenize()
}

func (l *lexer) tokenize() ([]token, error) {
	var tokens []token
	for l.pos < len(l.input) {
		ch := l.input[l.pos]

		// skip whitespace
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			l.pos++
			continue
		}

		switch ch {
		case '=':
			tokens = append(tokens, token{typ: tokenEq, val: "=", pos: l.pos})
			l.pos++
		case '~':
			tokens = append(tokens, token{typ: tokenTilde, val: "~", pos: l.pos})
			l.pos++
		case '|':
			tokens = append(tokens, token{typ: tokenPipe, val: "|", pos: l.pos})
			l.pos++
		case '"':
			start := l.pos
			l.pos++ // skip opening quote
			var sb strings.Builder
			for l.pos < len(l.input) && l.input[l.pos] != '"' {
				if l.input[l.pos] == '\\' && l.pos+1 < len(l.input) {
					l.pos++ // skip backslash
					sb.WriteByte(l.input[l.pos])
					l.pos++
					continue
				}
				sb.WriteByte(l.input[l.pos])
				l.pos++
			}
			if l.pos >= len(l.input) {
				return nil, fmt.Errorf("unterminated string at position %d", start)
			}
			l.pos++ // skip closing quote
			tokens = append(tokens, token{typ: tokenString, val: sb.String(), pos: start})
		default:
			if isIdentStart(ch) {
				start := l.pos
				for l.pos < len(l.input) && isIdentContinue(l.input[l.pos]) {
					l.pos++
				}
				tokens = append(tokens, token{typ: tokenIdent, val: l.input[start:l.pos], pos: start})
			} else {
				return nil, fmt.Errorf("unexpected character '%c' at position %d", ch, l.pos)
			}
		}
	}
	tokens = append(tokens, token{typ: tokenEOF, pos: l.pos})
	return tokens, nil
}

func isIdentStart(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_' || ch == '@'
}

func isIdentContinue(ch byte) bool {
	return isIdentStart(ch) || (ch >= '0' && ch <= '9') || ch == '-' || ch == '.'
}

// ---- AST ----

type nodeKind int

const (
	kindLeaf nodeKind = iota
	kindAnd
	kindOr
)

type filterNode struct {
	kind nodeKind

	// leaf fields
	field string
	op    string // "=" or "~"
	value string

	// compound fields
	left  *filterNode
	right *filterNode
}

// FilterExpr is a parsed filter expression.
type FilterExpr struct {
	root *filterNode
}

// AggregateResult holds a count for a single field value group.
type AggregateResult struct {
	Field string
	Value string
	Count int
}

// Query is a parsed DSL query with an optional aggregation clause.
// Expr holds the filter expression (nil means match all).
// GroupBy holds the aggregation field (empty means no aggregation).
type Query struct {
	Expr    *FilterExpr // nil means match all; corresponds to "Filter" in spec
	GroupBy string      // empty means no aggregation
}

// ---- Parser ----

type dslParser struct {
	tokens []token
	pos    int
}

func (p *dslParser) peek() token {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos]
	}
	return token{typ: tokenEOF}
}

func (p *dslParser) next() token {
	t := p.peek()
	p.pos++
	return t
}

// Parse parses a DSL query string into a Query.
// Returns error with position info on invalid syntax.
func Parse(query string) (*Query, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return &Query{}, nil
	}

	tokens, err := lex(query)
	if err != nil {
		return nil, err
	}

	p := &dslParser{tokens: tokens}
	return p.parseQuery()
}

func (p *dslParser) parseQuery() (*Query, error) {
	q := &Query{}

	tok := p.peek()
	if tok.typ == tokenEOF {
		return q, nil
	}

	// Check for pipe immediately (no filter, just aggregation)
	if tok.typ == tokenPipe {
		p.next()
		groupBy, err := p.parseCountBy()
		if err != nil {
			return nil, err
		}
		q.GroupBy = groupBy
		return q, nil
	}

	// Parse filter expression
	filterExpr, err := p.parseFilterExpr()
	if err != nil {
		return nil, err
	}
	q.Expr = filterExpr

	// Optional pipe + aggregation
	if p.peek().typ == tokenPipe {
		p.next() // consume pipe
		groupBy, err := p.parseCountBy()
		if err != nil {
			return nil, err
		}
		q.GroupBy = groupBy
	}

	// Should be at EOF
	if p.peek().typ != tokenEOF {
		t := p.peek()
		return nil, fmt.Errorf("unexpected token %q at position %d", t.val, t.pos)
	}

	return q, nil
}

func (p *dslParser) parseCountBy() (string, error) {
	// Expect: count by <field>
	countTok := p.next()
	if countTok.typ != tokenIdent || !strings.EqualFold(countTok.val, "count") {
		return "", fmt.Errorf("expected 'count' at position %d, got %q", countTok.pos, countTok.val)
	}

	byTok := p.next()
	if byTok.typ != tokenIdent || !strings.EqualFold(byTok.val, "by") {
		return "", fmt.Errorf("expected 'by' at position %d, got %q", byTok.pos, byTok.val)
	}

	fieldTok := p.next()
	if fieldTok.typ != tokenIdent {
		return "", fmt.Errorf("expected field name at position %d, got %q", fieldTok.pos, fieldTok.val)
	}

	return fieldTok.val, nil
}

func (p *dslParser) parseFilterExpr() (*FilterExpr, error) {
	node, err := p.parseCondition()
	if err != nil {
		return nil, err
	}

	for {
		tok := p.peek()
		if tok.typ != tokenIdent {
			break
		}
		upper := strings.ToUpper(tok.val)
		if upper != "AND" && upper != "OR" {
			break
		}
		p.next() // consume AND/OR

		right, err := p.parseCondition()
		if err != nil {
			return nil, err
		}

		kind := kindAnd
		if upper == "OR" {
			kind = kindOr
		}
		node = &filterNode{
			kind:  kind,
			left:  node,
			right: right,
		}
	}

	return &FilterExpr{root: node}, nil
}

func (p *dslParser) parseCondition() (*filterNode, error) {
	// Expect: field op value
	fieldTok := p.next()
	if fieldTok.typ != tokenIdent {
		return nil, fmt.Errorf("expected field name at position %d, got %q", fieldTok.pos, fieldTok.val)
	}

	opTok := p.next()
	if opTok.typ != tokenEq && opTok.typ != tokenTilde {
		return nil, fmt.Errorf("expected '=' or '~' at position %d, got %q", opTok.pos, opTok.val)
	}

	valTok := p.next()
	if valTok.typ != tokenIdent && valTok.typ != tokenString {
		return nil, fmt.Errorf("expected value at position %d, got %q", valTok.pos, valTok.val)
	}

	return &filterNode{
		kind:  kindLeaf,
		field: strings.ToLower(fieldTok.val),
		op:    opTok.val,
		value: valTok.val,
	}, nil
}

// ---- Evaluator ----

func getFieldValue(field string, r parser.LogRecord) string {
	switch field {
	case "level":
		return strings.ToLower(string(r.Level))
	case "service":
		return r.Service
	case "host":
		return r.Host
	case "message":
		return r.Message
	default:
		if r.Fields != nil {
			return r.Fields[field]
		}
		return ""
	}
}

func evalNode(node *filterNode, r parser.LogRecord) bool {
	switch node.kind {
	case kindLeaf:
		fieldVal := getFieldValue(node.field, r)
		switch node.op {
		case "=":
			return strings.EqualFold(fieldVal, node.value)
		case "~":
			return strings.Contains(strings.ToLower(fieldVal), strings.ToLower(node.value))
		}
		return false
	case kindAnd:
		return evalNode(node.left, r) && evalNode(node.right, r)
	case kindOr:
		return evalNode(node.left, r) || evalNode(node.right, r)
	}
	return false
}

// Filter applies the query's filter expression to records and returns matching records.
// If q.Expr is nil, all records are returned.
func (q *Query) Filter(records []parser.LogRecord) []parser.LogRecord {
	if q.Expr == nil {
		return records
	}
	var result []parser.LogRecord
	for _, r := range records {
		if evalNode(q.Expr.root, r) {
			result = append(result, r)
		}
	}
	return result
}

// Aggregate applies the query's filter and then groups results by the GroupBy field.
// Returns nil if q.GroupBy is empty.
// Results are sorted descending by Count.
func (q *Query) Aggregate(records []parser.LogRecord) []AggregateResult {
	if q.GroupBy == "" {
		return nil
	}

	filtered := q.Filter(records)
	counts := make(map[string]int)
	for _, r := range filtered {
		val := getFieldValue(q.GroupBy, r)
		counts[val]++
	}

	results := make([]AggregateResult, 0, len(counts))
	for val, count := range counts {
		results = append(results, AggregateResult{
			Field: q.GroupBy,
			Value: val,
			Count: count,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Count != results[j].Count {
			return results[i].Count > results[j].Count
		}
		return results[i].Value < results[j].Value
	})

	return results
}
