// Package jsonc converts JSON with Comments (JSONC) into standard JSON.
package jsonc

import "encoding/json"

// Unmarshal converts JSONC data to standard JSON and unmarshals it into v.
func Unmarshal(data []byte, v any) error {
	return json.Unmarshal(ToJSON(data), v)
}

// Valid reports whether data is valid JSONC.
func Valid(data []byte) bool {
	return json.Valid(ToJSON(data))
}

// ToJSON strips an optional leading UTF-8 BOM, line comments, block comments,
// and trailing commas from JSONC input while preserving all newline characters
// and leaving string literals intact.
func ToJSON(src []byte) []byte {
	return strip(make([]byte, 0, len(src)), src)
}

// ToJSONInPlace behaves like ToJSON but writes the result into src in place
// with zero allocations, returning the resulting subslice of src.
func ToJSONInPlace(src []byte) []byte {
	return strip(src[:0], src)
}

func strip(dst, src []byte) []byte {
	i := 0
	if len(src) >= 3 && src[0] == 0xEF && src[1] == 0xBB && src[2] == 0xBF {
		i = 3
	}
	for i < len(src) {
		switch src[i] {
		case '"':
			dst = append(dst, '"')
			i++
			for i < len(src) {
				b := src[i]
				dst = append(dst, b)
				i++
				if b == '\\' && i < len(src) {
					dst = append(dst, src[i])
					i++
					continue
				}
				if b == '"' {
					break
				}
			}
		case '/':
			if i+1 < len(src) && src[i+1] == '/' {
				i += 2
				for i < len(src) && src[i] != '\n' && !isCRLF(src, i) {
					i++
				}
				continue
			}
			if i+1 < len(src) && src[i+1] == '*' {
				i += 2
				for i < len(src) {
					if src[i] == '*' && i+1 < len(src) && src[i+1] == '/' {
						i += 2
						break
					}
					if src[i] == '\n' || isCRLF(src, i) {
						dst = append(dst, src[i])
					}
					i++
				}
				continue
			}
			dst = append(dst, '/')
			i++
		case ',':
			if isTrailingComma(src, i+1) {
				i++
				continue
			}
			dst = append(dst, ',')
			i++
		default:
			dst = append(dst, src[i])
			i++
		}
	}
	return dst
}

func isCRLF(src []byte, i int) bool {
	return src[i] == '\r' && i+1 < len(src) && src[i+1] == '\n'
}

func isTrailingComma(src []byte, i int) bool {
	for i < len(src) {
		switch src[i] {
		case ' ', '\t', '\r', '\n':
			i++
		case '/':
			if i+1 >= len(src) {
				return false
			}
			switch src[i+1] {
			case '/':
				i += 2
				for i < len(src) && src[i] != '\n' {
					i++
				}
			case '*':
				i += 2
				for i < len(src) {
					if src[i] == '*' && i+1 < len(src) && src[i+1] == '/' {
						i += 2
						break
					}
					i++
				}
			default:
				return false
			}
		case '}', ']':
			return true
		default:
			return false
		}
	}
	return false
}
