package combination

import (
	"testing"
)

// TokenKind の実装
type JsonTokenKind string

func (j JsonTokenKind) String() string {
	return string(j)
}

const (
	JsonNull    JsonTokenKind = "null"
	JsonBoolean JsonTokenKind = "boolean"
	JsonNumber  JsonTokenKind = "number"
	JsonString  JsonTokenKind = "string"
	JsonArray   JsonTokenKind = "array"
	JsonObject  JsonTokenKind = "object"
	JsonMember  JsonTokenKind = "member"
)

// パーサ定義
func digit() P {
	return OneOf("0123456789")
}

func escape() P {
	return StringLiteral("\\")
}

func quote() P {
	return StringLiteral("\"")
}

func unicode() P {
	return Sequece(
		StringLiteral("u"),
		digit(),
		digit(),
		digit(),
		digit(),
	)
}

func escapedChar() P {
	return Sequece(
		escape(),
		Alternative(
			StringLiteral("\""),
			StringLiteral("/"),
			StringLiteral("b"),
			StringLiteral("f"),
			StringLiteral("n"),
			StringLiteral("r"),
			StringLiteral("t"),
			unicode(),
			escape(),
		),
	)
}

func escapedLiteral() P {
	return Alternative(
		escapedChar(),
		Sequece(escape(), StringLiteral("`")),
	)
}

func unescapedChar() P {
	return OneOf("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz !#$%&'()*+,-./:;<>?@[]^_`{|}~")
}

func unescapedLiteral() P {
	return OneOf("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz !#$%&'()*+,-./:;<>?@[]^_{|}~")
}

func quotedString() P {
	return Sequece(
		quote(),
		ZeroOrMore(Alternative(unescapedChar(), escapedChar())),
		quote(),
	).As(JsonString)
}

func ws() P {
	return ZeroOrMore(OneOf(" \t\n\r"))
}

func jsonNull() P {
	return StringLiteral("null").As(JsonNull)
}

func jsonBoolean() P {
	return Alternative(
		StringLiteral("true"),
		StringLiteral("false"),
	).As(JsonBoolean)
}

func jsonNumber() P {
	return Sequece(
		Option(StringLiteral("-")),
		Alternative(
			StringLiteral("0"),
			Sequece(
				OneOf("123456789"),
				ZeroOrMore(digit()),
			),
		),
		Option(Sequece(
			StringLiteral("."),
			OneOrMore(digit()),
		)),
		Option(Sequece(
			OneOf("eE"),
			Option(OneOf("+-")),
			OneOrMore(digit()),
		)),
	).As(JsonNumber)
}

func jsonString() P {
	return Sequece(
		quote(),
		ZeroOrMore(Alternative(unescapedLiteral(), escapedLiteral())),
		quote(),
	).As(JsonString)
}

// 再帰的なJSONパーサ
func jsonValue() P {
	var jValue P

	jArray := Sequece(
		ws(),
		StringLiteral("["),
		ws(),
		Option(Sequece(
			Ref(&jValue),
			ws(),
			ZeroOrMore(Sequece(
				StringLiteral(","),
				ws(),
				Ref(&jValue),
				ws(),
			)),
		)),
		StringLiteral("]"),
		ws(),
	).As(JsonArray)

	member := Sequece(
		quotedString(),
		ws(),
		StringLiteral(":"),
		ws(),
		Ref(&jValue),
	).As(JsonMember)

	jObject := Sequece(
		ws(),
		StringLiteral("{"),
		ws(),
		Option(Sequece(
			member,
			ws(),
			ZeroOrMore(Sequece(
				StringLiteral(","),
				ws(),
				member,
				ws(),
			)),
		)),
		StringLiteral("}"),
		ws(),
	).As(JsonObject)

	jValue = Alternative(
		jArray,
		jsonBoolean(),
		jsonNull(),
		jsonNumber(),
		jObject,
		jsonString(),
	)

	return jValue
}

func TestJsonArray(t *testing.T) {
	parser := jsonValue()

	tests := []struct {
		name     string
		input    string
		wantOk   bool
		wantKind TokenKind
	}{
		{"empty array", "[]", true, JsonArray},
		{"array with spaces", " [ ] ", true, JsonArray},
		{"single element", "[1]", true, JsonArray},
		{"multiple elements", "[1,2,3]", true, JsonArray},
		{"nested array", "[[1,2],[3,4]]", true, JsonArray},
		{"mixed types", "[1,\"hello\",true,null]", true, JsonArray},
		{"with spaces", "[ 1 , 2 , 3 ]", true, JsonArray},
		{"invalid - no closing", "[1,2", false, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parser.Parse(tt.input)
			if tt.wantOk {
				if result == nil {
					t.Error("expected success, got nil")
					return
				}
				if len(result.Raw) == 0 {
					t.Errorf("expected non-empty result")
				}
				if result.Kind != tt.wantKind {
					t.Errorf("got kind %v, want %v", result.Kind, tt.wantKind)
				}
			} else {
				if result != nil && result.Raw == tt.input {
					t.Errorf("expected failure, got %v", result)
				}
			}
		})
	}
}

func TestJsonObject(t *testing.T) {
	parser := jsonValue()

	tests := []struct {
		name     string
		input    string
		wantOk   bool
		wantKind TokenKind
	}{
		{"empty object", "{}", true, JsonObject},
		{"object with spaces", " { } ", true, JsonObject},
		{"single property", `{"key":"value"}`, true, JsonObject},
		{"multiple properties", `{"a":1,"b":2}`, true, JsonObject},
		{"nested object", `{"outer":{"inner":1}}`, true, JsonObject},
		{"mixed types", `{"num":42,"str":"hello","bool":true,"null":null}`, true, JsonObject},
		{"with spaces", `{ "key" : "value" }`, true, JsonObject},
		{"array in object", `{"arr":[1,2,3]}`, true, JsonObject},
		{"invalid - no closing", `{"key":"value"`, false, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parser.Parse(tt.input)
			if tt.wantOk {
				if result == nil {
					t.Error("expected success, got nil")
					return
				}
				if len(result.Raw) == 0 {
					t.Errorf("expected non-empty result")
				}
				if result.Kind != tt.wantKind {
					t.Errorf("got kind %v, want %v", result.Kind, tt.wantKind)
				}
			} else {
				if result != nil && result.Raw == tt.input {
					t.Errorf("expected failure, got %v", result)
				}
			}
		})
	}
}

func TestComplexJson(t *testing.T) {
	parser := jsonValue()

	tests := []struct {
		name     string
		input    string
		wantOk   bool
		wantKind TokenKind
	}{
		{
			"complex nested structure",
			`{"users":[{"name":"Alice","age":30},{"name":"Bob","age":25}],"total":2}`,
			true,
			JsonObject,
		},
		{
			"deeply nested",
			`{"a":{"b":{"c":{"d":{"e":1}}}}}`,
			true,
			JsonObject,
		},
		{
			"array of objects",
			`[{"x":1},{"y":2},{"z":3}]`,
			true,
			JsonArray,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parser.Parse(tt.input)
			if tt.wantOk {
				if result == nil {
					t.Error("expected success, got nil")
					return
				}
				if result.Raw != tt.input {
					t.Errorf("got %q, want %q", result.Raw, tt.input)
				}
				if result.Kind != tt.wantKind {
					t.Errorf("got kind %v, want %v", result.Kind, tt.wantKind)
				}
			}
		})
	}
}

func TestQuotedString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantOk   bool
		wantRaw  string
		wantKind TokenKind
	}{
		{"simple string", `"hello"`, true, `"hello"`, JsonString},
		{"with spaces", `"hello world"`, true, `"hello world"`, JsonString},
		{"with numbers", `"test123"`, true, `"test123"`, JsonString},
		{"with escaped quote", `"hello\"world"`, true, `"hello\"world"`, JsonString},
		{"with escaped backslash", `"hello\\world"`, true, `"hello\\world"`, JsonString},
		{"empty string", `""`, true, `""`, JsonString},
		{"no closing quote", `"hello`, false, "", nil},
	}

	parser := quotedString()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parser.Parse(tt.input)
			if tt.wantOk {
				if result == nil {
					t.Errorf("expected success, got nil")
					return
				}
				if result.Raw != tt.wantRaw {
					t.Errorf("got %q, want %q", result.Raw, tt.wantRaw)
				}
				if result.Kind != tt.wantKind {
					t.Errorf("got kind %v, want %v", result.Kind, tt.wantKind)
				}
			} else {
				if result != nil && result.Raw == tt.wantRaw {
					t.Errorf("expected failure, got %v", result)
				}
			}
		})
	}
}

func TestJsonNull(t *testing.T) {
	parser := jsonNull()
	result := parser.Parse("null")

	if result == nil {
		t.Fatal("expected success, got nil")
	}

	if result.Raw != "null" {
		t.Errorf("got raw %q, want %q", result.Raw, "null")
	}

	if result.Kind != JsonNull {
		t.Errorf("got kind %v, want %v", result.Kind, JsonNull)
	}
}

func TestJsonBoolean(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantRaw string
	}{
		{"true", "true", "true"},
		{"false", "false", "false"},
	}

	parser := jsonBoolean()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parser.Parse(tt.input)
			if result == nil {
				t.Fatal("expected success, got nil")
			}

			if result.Raw != tt.wantRaw {
				t.Errorf("got raw %q, want %q", result.Raw, tt.wantRaw)
			}

			if result.Kind != JsonBoolean {
				t.Errorf("got kind %v, want %v", result.Kind, JsonBoolean)
			}
		})
	}
}

func TestJsonNumber(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantRaw string
	}{
		{"integer", "42", "42"},
		{"negative", "-123", "-123"},
		{"decimal", "3.14", "3.14"},
		{"exponent", "1e10", "1e10"},
		{"negative exponent", "5E-3", "5E-3"},
	}

	parser := jsonNumber()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parser.Parse(tt.input)
			if result == nil {
				t.Fatal("expected success, got nil")
			}

			if result.Raw != tt.wantRaw {
				t.Errorf("got raw %q, want %q", result.Raw, tt.wantRaw)
			}

			if result.Kind != JsonNumber {
				t.Errorf("got kind %v, want %v", result.Kind, JsonNumber)
			}
		})
	}
}
