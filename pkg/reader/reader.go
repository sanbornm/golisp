package reader

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"lispgo/pkg/types"
)

// Reader holds the state for parsing.
type Reader struct {
	tokens []token
	pos    int
}

type token struct {
	typ tokenType
	val string
}

type tokenType int

const (
	tokLParen tokenType = iota
	tokRParen
	tokLBracket
	tokRBracket
	tokLBrace
	tokRBrace
	tokQuote
	tokBacktick
	tokTilde
	tokTildeAt
	tokString
	tokNumber
	tokSymbol
	tokKeyword
	tokEOF
)

// ReadStr parses a string into a Value AST.
func ReadStr(input string) (types.Value, error) {
	tokens, err := tokenize(input)
	if err != nil {
		return nil, err
	}
	if len(tokens) == 0 {
		return nil, nil
	}
	r := &Reader{tokens: tokens, pos: 0}
	return r.readForm()
}

// ReadAll parses a string into multiple top-level forms.
func ReadAll(input string) ([]types.Value, error) {
	tokens, err := tokenize(input)
	if err != nil {
		return nil, err
	}
	r := &Reader{tokens: tokens, pos: 0}
	var forms []types.Value
	for r.pos < len(r.tokens) && r.peek().typ != tokEOF {
		form, err := r.readForm()
		if err != nil {
			return nil, err
		}
		if form != nil {
			forms = append(forms, form)
		}
	}
	return forms, nil
}

func (r *Reader) peek() token {
	if r.pos >= len(r.tokens) {
		return token{typ: tokEOF}
	}
	return r.tokens[r.pos]
}

func (r *Reader) next() token {
	t := r.peek()
	r.pos++
	return t
}

func (r *Reader) readForm() (types.Value, error) {
	t := r.peek()
	switch t.typ {
	case tokEOF:
		return nil, nil
	case tokLParen:
		return r.readList()
	case tokLBracket:
		return r.readVector()
	case tokLBrace:
		return r.readHashMap()
	case tokQuote:
		r.next()
		form, err := r.readForm()
		if err != nil {
			return nil, err
		}
		return types.NewList(types.Symbol{Name: "quote"}, form), nil
	case tokBacktick:
		r.next()
		form, err := r.readForm()
		if err != nil {
			return nil, err
		}
		return types.NewList(types.Symbol{Name: "quasiquote"}, form), nil
	case tokTilde:
		r.next()
		form, err := r.readForm()
		if err != nil {
			return nil, err
		}
		return types.NewList(types.Symbol{Name: "unquote"}, form), nil
	case tokTildeAt:
		r.next()
		form, err := r.readForm()
		if err != nil {
			return nil, err
		}
		return types.NewList(types.Symbol{Name: "splice-unquote"}, form), nil
	default:
		return r.readAtom()
	}
}

func (r *Reader) readList() (types.Value, error) {
	r.next() // consume '('
	var items []types.Value
	for {
		if r.peek().typ == tokEOF {
			return nil, fmt.Errorf("unexpected EOF, expected ')'")
		}
		if r.peek().typ == tokRParen {
			r.next()
			return types.NewList(items...), nil
		}
		form, err := r.readForm()
		if err != nil {
			return nil, err
		}
		items = append(items, form)
	}
}

func (r *Reader) readVector() (types.Value, error) {
	r.next() // consume '['
	var items []types.Value
	for {
		if r.peek().typ == tokEOF {
			return nil, fmt.Errorf("unexpected EOF, expected ']'")
		}
		if r.peek().typ == tokRBracket {
			r.next()
			return types.NewVector(items...), nil
		}
		form, err := r.readForm()
		if err != nil {
			return nil, err
		}
		items = append(items, form)
	}
}

func (r *Reader) readHashMap() (types.Value, error) {
	r.next() // consume '{'
	hm := types.NewHashMap()
	for {
		if r.peek().typ == tokEOF {
			return nil, fmt.Errorf("unexpected EOF, expected '}'")
		}
		if r.peek().typ == tokRBrace {
			r.next()
			return hm, nil
		}
		key, err := r.readForm()
		if err != nil {
			return nil, err
		}
		if r.peek().typ == tokEOF || r.peek().typ == tokRBrace {
			return nil, fmt.Errorf("map literal must have even number of elements")
		}
		val, err := r.readForm()
		if err != nil {
			return nil, err
		}
		hm = hm.Set(key, val)
	}
}

func (r *Reader) readAtom() (types.Value, error) {
	t := r.next()
	switch t.typ {
	case tokNumber:
		if strings.Contains(t.val, ".") {
			f, err := strconv.ParseFloat(t.val, 64)
			if err != nil {
				return nil, fmt.Errorf("invalid float: %s", t.val)
			}
			return types.Float{Val: f}, nil
		}
		i, err := strconv.ParseInt(t.val, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid integer: %s", t.val)
		}
		return types.Int{Val: i}, nil
	case tokString:
		return types.String{Val: t.val}, nil
	case tokKeyword:
		return types.Keyword{Name: t.val}, nil
	case tokSymbol:
		switch t.val {
		case "nil":
			return types.NIL, nil
		case "true":
			return types.TRUE, nil
		case "false":
			return types.FALSE, nil
		default:
			return types.Symbol{Name: t.val}, nil
		}
	default:
		return nil, fmt.Errorf("unexpected token: %v", t.val)
	}
}

// tokenize splits input into tokens.
func tokenize(input string) ([]token, error) {
	var tokens []token
	i := 0
	runes := []rune(input)
	n := len(runes)

	for i < n {
		ch := runes[i]

		// Skip whitespace and commas (commas are whitespace in Clojure)
		if unicode.IsSpace(ch) || ch == ',' {
			i++
			continue
		}

		// Skip line comments
		if ch == ';' {
			for i < n && runes[i] != '\n' {
				i++
			}
			continue
		}

		switch ch {
		case '(':
			tokens = append(tokens, token{tokLParen, "("})
			i++
		case ')':
			tokens = append(tokens, token{tokRParen, ")"})
			i++
		case '[':
			tokens = append(tokens, token{tokLBracket, "["})
			i++
		case ']':
			tokens = append(tokens, token{tokRBracket, "]"})
			i++
		case '{':
			tokens = append(tokens, token{tokLBrace, "{"})
			i++
		case '}':
			tokens = append(tokens, token{tokRBrace, "}"})
			i++
		case '\'':
			tokens = append(tokens, token{tokQuote, "'"})
			i++
		case '`':
			tokens = append(tokens, token{tokBacktick, "`"})
			i++
		case '~':
			if i+1 < n && runes[i+1] == '@' {
				tokens = append(tokens, token{tokTildeAt, "~@"})
				i += 2
			} else {
				tokens = append(tokens, token{tokTilde, "~"})
				i++
			}
		case '"':
			str, newI, err := readString(runes, i)
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, token{tokString, str})
			i = newI
		case ':':
			i++ // skip ':'
			start := i
			for i < n && isSymbolChar(runes[i]) {
				i++
			}
			if i == start {
				return nil, fmt.Errorf("expected keyword name after ':'")
			}
			tokens = append(tokens, token{tokKeyword, string(runes[start:i])})
		default:
			// Number or symbol
			if isDigit(ch) || (ch == '-' && i+1 < n && isDigit(runes[i+1])) {
				start := i
				if ch == '-' {
					i++
				}
				for i < n && isDigit(runes[i]) {
					i++
				}
				if i < n && runes[i] == '.' {
					i++
					for i < n && isDigit(runes[i]) {
						i++
					}
				}
				tokens = append(tokens, token{tokNumber, string(runes[start:i])})
			} else if isSymbolStart(ch) {
				start := i
				for i < n && isSymbolChar(runes[i]) {
					i++
				}
				tokens = append(tokens, token{tokSymbol, string(runes[start:i])})
			} else {
				return nil, fmt.Errorf("unexpected character: %c", ch)
			}
		}
	}

	return tokens, nil
}

func readString(runes []rune, start int) (string, int, error) {
	i := start + 1 // skip opening '"'
	var buf strings.Builder
	n := len(runes)
	for i < n {
		ch := runes[i]
		if ch == '\\' {
			i++
			if i >= n {
				return "", 0, fmt.Errorf("unexpected EOF in string escape")
			}
			switch runes[i] {
			case 'n':
				buf.WriteRune('\n')
			case 't':
				buf.WriteRune('\t')
			case '"':
				buf.WriteRune('"')
			case '\\':
				buf.WriteRune('\\')
			case 'r':
				buf.WriteRune('\r')
			default:
				buf.WriteRune('\\')
				buf.WriteRune(runes[i])
			}
			i++
		} else if ch == '"' {
			i++ // skip closing '"'
			return buf.String(), i, nil
		} else {
			buf.WriteRune(ch)
			i++
		}
	}
	return "", 0, fmt.Errorf("unexpected EOF, expected closing '\"'")
}

func isDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}

func isSymbolStart(ch rune) bool {
	if unicode.IsLetter(ch) {
		return true
	}
	switch ch {
	case '+', '-', '*', '/', '=', '<', '>', '!', '?', '_', '&', '.', '%':
		return true
	}
	return false
}

func isSymbolChar(ch rune) bool {
	if isSymbolStart(ch) || isDigit(ch) {
		return true
	}
	switch ch {
	case '/', '#', '@':
		return true
	}
	return false
}
