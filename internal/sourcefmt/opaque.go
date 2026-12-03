package sourcefmt

import (
	"fmt"
	"strings"
)

const backtick = 0x60

func skipOpaque(source string, pos, templates int) (end int, opaque bool, err error) {
	switch source[pos] {
	case '\'', '"':
		end, err := quoted(source, pos)
		return end, true, err
	case backtick:
		end, err := template(source, pos, templates+1)
		return end, true, err
	case '/':
		rest := source[pos:]
		if strings.HasPrefix(rest, "//") {
			if end := strings.IndexByte(rest, '\n'); end >= 0 {
				return pos + end, true, nil
			}
			return len(source), true, nil
		}
		if strings.HasPrefix(rest, "/*") {
			if end := strings.Index(rest[2:], "*/"); end >= 0 {
				return pos + end + 4, true, nil
			}
			return 0, true, fmt.Errorf("unterminated comment at byte %d", pos)
		}
	}
	return pos, false, nil
}

func quoted(source string, start int) (int, error) {
	for pos := start + 1; pos < len(source) && !newline(source[pos]); pos++ {
		if source[pos] == source[start] {
			return pos + 1, nil
		}
		if source[pos] == '\\' {
			pos++
			if pos == len(source) || newline(source[pos]) {
				break
			}
		}
	}
	return 0, fmt.Errorf("unterminated string at byte %d", start)
}

func template(source string, start, nesting int) (int, error) {
	if nesting > 32 {
		return 0, fmt.Errorf("template nesting exceeds 32")
	}
	for pos := start + 1; pos < len(source); {
		switch {
		case source[pos] == backtick:
			return pos + 1, nil
		case source[pos] == '\\':
			pos += 2
		case strings.HasPrefix(source[pos:], "${"):
			end, err := interpolation(source, pos+2, nesting)
			if err != nil {
				return 0, err
			}
			pos = end
		default:
			pos++
		}
	}
	return 0, fmt.Errorf("unterminated template at byte %d", start)
}

func interpolation(source string, start, nesting int) (int, error) {
	braces := 0
	for pos := start; pos < len(source); {
		end, opaque, err := skipOpaque(source, pos, nesting)
		if err != nil {
			return 0, err
		}
		if opaque {
			pos = end
			continue
		}
		switch source[pos] {
		case '{':
			braces++
		case '}':
			if braces == 0 {
				return pos + 1, nil
			}
			braces--
		}
		pos++
	}
	return 0, fmt.Errorf("unterminated template interpolation at byte %d", start)
}
