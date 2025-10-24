package combination

import (
	"strings"
)

type Parser func(input string) *Token

type P struct {
	parser Parser
	kind   TokenKind
}

func StringLiteral(strLit string) P {
	return P{
		parser: func(input string) *Token {
			if strings.HasPrefix(input, strLit) {
				return &Token{
					Raw: strLit,
				}
			}
			return nil
		},
	}
}

func OneOf(chars string) P {
	return P{
		parser: func(input string) *Token {
			if len(input) == 0 {
				return nil
			}
			for _, c := range chars {
				if rune(input[0]) == c {
					return &Token{
						Raw: string(input[0]),
					}
				}
			}
			return nil
		},
	}
}

func Alternative(parsers ...P) P {
	return P{
		parser: func(input string) *Token {
			for _, p := range parsers {
				token := p.parser(input)
				if token != nil {
					// kindが設定されている場合は上書き
					if p.kind != nil {
						token.Kind = p.kind
					}
					return token
				}
			}
			return nil
		},
	}
}

func Option(parser P) P {
	return P{
		parser: func(input string) *Token {
			token := parser.parser(input)
			if token != nil {
				return token
			}
			// 成功しなくても空文字列のトークンを返す
			return &Token{Raw: ""}
		},
	}
}

func ZeroOrMore(parser P) P {
	return P{
		parser: func(input string) *Token {
			str := ""
			curt := input
			for {
				token := parser.parser(curt)
				if token == nil {
					break
				}
				str += token.Raw
				curt = curt[len(token.Raw):]
			}
			return &Token{Raw: str}
		},
	}
}

func OneOrMore(parser P) P {
	return P{
		parser: func(input string) *Token {
			// 最初の1回は必須
			token := parser.parser(input)
			if token == nil {
				return nil
			}
			str := token.Raw
			curt := input[len(token.Raw):]

			// 2回目以降は任意
			for {
				token := parser.parser(curt)
				if token == nil {
					break
				}
				str += token.Raw
				curt = curt[len(token.Raw):]
			}
			return &Token{Raw: str}
		},
	}
}

func Ref(parser *P) P {
	return P{
		parser: func(input string) *Token {
			if parser == nil || parser.parser == nil {
				return nil
			}
			token := parser.parser(input)
			if token != nil && parser.kind != nil {
				token.Kind = parser.kind
			}
			return token
		},
	}
}

func Sequece(parsers ...P) P {
	return P{
		parser: func(input string) *Token {
			str := ""
			for _, p := range parsers {
				token := p.parser(input)
				if token == nil {
					return nil
				}
				str += token.Raw
				input = input[len(token.Raw):]
			}
			return &Token{Raw: str}
		},
	}
}

func (p P) Parse(input string) *Token {
	token := p.parser(input)
	// パース成功時にkindを設定
	if token != nil && p.kind != nil {
		token.Kind = p.kind
	}
	return token
}

func (p P) As(kind TokenKind) P {
	p.kind = kind
	return p
}
