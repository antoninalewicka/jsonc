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
		{
			name:  "standalone slash outside string is preserved",
			input: `{"a": 1/2}`,
			want:  `{"a": 1/2}`,
		},
		{
			name:  "comma followed by slash at EOF is preserved",
			input: `[1,/`,
			want:  `[1,/`,
		},
		{
			name:  "comma followed by non-comment slash is preserved",
			input: `[1,/2]`,
			want:  `[1,/2]`,
		},
		{
			name:  "comma before unterminated comment at EOF is preserved",
			input: "[1, /* unterminated\n",
			want:  "[1, \n",
		},
		{
			name:  "leading UTF-8 BOM is stripped",
			input: "\xef\xbb\xbf{\n  // comment\n  \"a\": 1,\n}",
			want:  "{\n  \n  \"a\": 1\n}",
			valid: true,
		},
		{
			name:  "UTF-8 BOM only returns empty output",
			input: "\xef\xbb\xbf",
			want:  "",
		},
		{
			name:  "UTF-8 BOM inside string literal is preserved",
			input: "{\"bom\":\"\xef\xbb\xbf\"}",
			want:  "{\"bom\":\"\xef\xbb\xbf\"}",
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

			inPlace := jsonc.ToJSONInPlace(bytes.Clone(src))
			if !bytes.Equal(inPlace, got) {
				t.Fatalf("ToJSONInPlace() = %q, want %q", inPlace, got)
			}
		})
	}
}

func TestToJSONNilInput(t *testing.T) {
	if got := jsonc.ToJSON(nil); len(got) != 0 {
		t.Fatalf("ToJSON(nil) = %q, want empty slice", got)
	}
	if got := jsonc.ToJSONInPlace(nil); len(got) != 0 {
		t.Fatalf("ToJSONInPlace(nil) = %q, want empty slice", got)
	}
}

func TestToJSONInPlaceZeroAllocs(t *testing.T) {
	src := []byte("\xef\xbb\xbf{\n  // comment\n  \"url\": \"https://example.com\", /* ok */\n  \"enabled\": true,\n}")
	buf := make([]byte, len(src))

	allocs := testing.AllocsPerRun(100, func() {
		copy(buf, src)
		_ = jsonc.ToJSONInPlace(buf)
	})
	if allocs != 0 {
		t.Fatalf("ToJSONInPlace() allocated %v times, want 0", allocs)
	}
}

func TestUnmarshal(t *testing.T) {
	type config struct {
		URL     string `json:"url"`
		Enabled bool   `json:"enabled"`
	}

	input := []byte("\xef\xbb\xbf{\n  // server URL\n  \"url\": \"https://example.com/mcp\",\n  /* enable */\n  \"enabled\": true,\n}")

	var got config
	if err := jsonc.Unmarshal(input, &got); err != nil {
		t.Fatalf("Unmarshal() unexpected error: %v", err)
	}
	if got.URL != "https://example.com/mcp" || !got.Enabled {
		t.Fatalf("Unmarshal() = %+v, want {URL:https://example.com/mcp Enabled:true}", got)
	}

	if err := jsonc.Unmarshal([]byte(`{"url": }`), &got); err == nil {
		t.Fatal("Unmarshal() expected error for invalid JSONC, got nil")
	}
}

func TestValid(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "valid JSONC", input: "{\n  // comment\n  \"a\": [1, 2,],\n}", want: true},
		{name: "valid JSONC with BOM", input: "\xef\xbb\xbf{\"a\": 1,}", want: true},
		{name: "empty input", input: "", want: false},
		{name: "invalid syntax", input: `{"a": }`, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := jsonc.Valid([]byte(tc.input)); got != tc.want {
				t.Fatalf("Valid(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

func FuzzToJSON(f *testing.F) {
	seeds := []string{
		"",
		`{"a": 1,}`,
		"{\n// comment\n\"url\": \"https://example.com\", /* multi\nline */\n\"arr\": [1, 2, ],\n}",
		"/*/ comment */{\"x\": \"a\\\"//b\"}",
		"\"unterminated\\",
		"{\"a\": 1}/* unterminated\n",
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}

	f.Fuzz(func(t *testing.T, src []byte) {
		orig := bytes.Clone(src)
		got := jsonc.ToJSON(src)

		if !bytes.Equal(src, orig) {
			t.Fatal("input slice was mutated")
		}
		if bytes.Count(got, []byte("\n")) != bytes.Count(src, []byte("\n")) {
			t.Fatalf("newline count changed: got %d, want %d", bytes.Count(got, []byte("\n")), bytes.Count(src, []byte("\n")))
		}
		if json.Valid(got) && !bytes.Equal(jsonc.ToJSON(got), got) {
			t.Fatalf("ToJSON is not idempotent on valid JSON: %q", got)
		}
		if inPlace := jsonc.ToJSONInPlace(bytes.Clone(src)); !bytes.Equal(inPlace, got) {
			t.Fatalf("ToJSONInPlace() = %q, want %q", inPlace, got)
		}
	})
}

var benchInput = []byte(`{
  // MCP server configuration
  "mcpServers": {
    "docs": {
      "url": "https://example.com/mcp", // inline comment
      /* multi-line
         description */
      "args": ["--strict", "--format=json",],
    },
  },
}`)

func BenchmarkToJSON(b *testing.B) {
	b.SetBytes(int64(len(benchInput)))
	b.ReportAllocs()
	for b.Loop() {
		_ = jsonc.ToJSON(benchInput)
	}
}

func BenchmarkToJSONInPlace(b *testing.B) {
	buf := make([]byte, len(benchInput))
	b.SetBytes(int64(len(benchInput)))
	b.ReportAllocs()
	for b.Loop() {
		copy(buf, benchInput)
		_ = jsonc.ToJSONInPlace(buf)
	}
}
