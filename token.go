package combination

type TokenKind interface {
	String() string
}

type Token struct {
	Raw  string
	Kind TokenKind
}
