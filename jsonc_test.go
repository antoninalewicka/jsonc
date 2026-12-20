package jsonc_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/antoninalewicka/jsonc"
)

func TestToJSON(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
		valid bool
	}{
		{
			name:  "empty input",
			input: "",
			want:  "",
		},
		{
			name:  "plain json unchanged",
			input: `{"name":"mcplint","enabled":true,"items":[1,2,3]}`,
			want:  `{"name":"mcplint","enabled":true,"items":[1,2,3]}`,
			valid: true,
		},
		{
			name:  "line comments with LF and EOF",
			input: "{\n  // leading comment\n  \"a\": 1 // inline\n}// eof",
			want:  "{\n  \n  \"a\": 1 \n}",
			valid: true,
		},
		{
			name:  "line comment preserves CRLF",
			input: "{\r\n  // comment\r\n  \"a\": 1\r\n}",
			want:  "{\r\n  \r\n  \"a\": 1\r\n}",
			valid: true,
		},
		{
			name:  "block comments preserve newlines",
			input: "/* header\nline 2 */{\n  \"a\": /* inline */ 1\n}",
			want:  "\n{\n  \"a\":  1\n}",
			valid: true,
		},
		{
			name:  "slash star slash does not self-close",
			input: "/*/ still comment */{\"a\":1}",
			want:  "{\"a\":1}",
			valid: true,
		},
		{
			name:  "unterminated block comment preserves newlines",
			input: "{\"a\":1}/*\nline2\n",
			want:  "{\"a\":1}\n\n",
			valid: true,
		},
		{
			name:  "trailing commas in object and array",
			input: "{\n  \"a\": [1, 2,],\n  \"b\": {\"c\": 3,},\n}",
			want:  "{\n  \"a\": [1, 2],\n  \"b\": {\"c\": 3}\n}",
			valid: true,
		},
		{
			name:  "trailing comma separated by comments and newlines",
			input: "{\n  \"a\": 1, // comment\n  /* block\n  comment */\n}",
			want:  "{\n  \"a\": 1 \n  \n\n}",
			valid: true,
		},
		{
			name:  "strings with URLs comments commas and escapes stay intact",
			input: `{"url":"https://example.com/*x*/","q":"a\"//b\\","tc":",}"}`,
			want:  `{"url":"https://example.com/*x*/","q":"a\"//b\\","tc":",}"}`,
			valid: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(tc.input)
			orig := bytes.Clone(src)

			got := jsonc.ToJSON(src)

			if !bytes.Equal(src, orig) {
				t.Fatalf("input slice was mutated: got %q, want %q", src, orig)
			}
			if string(got) != tc.want {
				t.Fatalf("ToJSON() = %q, want %q", got, tc.want)
			}
			if bytes.Count(got, []byte("\n")) != bytes.Count(src, []byte("\n")) {
				t.Fatalf("newline count changed: got %d, want %d", bytes.Count(got, []byte("\n")), bytes.Count(src, []byte("\n")))
			}
			if tc.valid && !json.Valid(got) {
				t.Fatalf("result is not valid JSON: %q", got)
			}
		})
	}
}
