package production

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ErrNoJSON 表示模型输出里没有可解析的 JSON 值。
var ErrNoJSON = errors.New("模型没有返回可解析的 JSON")

const (
	// maxJSONScanBytes 限制扫描规模：单集分镜的正常输出在几十 KB，超过说明模型已经跑偏。
	maxJSONScanBytes = 4 << 20
	// maxJSONScanStarts 限制候选起点数，避免异常输入把逐起点重扫放大成平方级开销。
	maxJSONScanStarts = 256
)

// ExtractJSONObject 从模型输出里取出那段完整、合法的 JSON 文档。
// 模型常把 JSON 包在 ```json 代码块里，前后再写几句说明，所以围栏位置不可靠：
// 这里按括号配对找最外层候选，字符串里的括号与转义不算结构，并要求候选之后不再有结构化内容。
// 只做确定性修复（字符串里的裸控制字符、多余的尾逗号）；输出里出现第二段完整 JSON 时
// 不猜哪一段才是本集的，直接报错，避免静默丢掉内容。
func ExtractJSONObject(raw string) (string, error) {
	value, err := extractJSONDocument(raw)
	if err == nil {
		return value, nil
	}
	if repaired, ok := repairJSONDocument(raw); ok {
		return repaired, nil
	}
	return "", err
}

func extractJSONDocument(raw string) (string, error) {
	if len(raw) > maxJSONScanBytes {
		return "", fmt.Errorf("%w：模型输出 %d 字节，超过可扫描上限", ErrNoJSON, len(raw))
	}
	type candidate struct {
		value string
		at    int
		clean bool
	}
	var found []candidate
	truncated, truncatedAt := false, -1
	broken, brokenAt := "", -1
	for i, starts := 0, 0; i < len(raw) && starts < maxJSONScanStarts; i++ {
		if raw[i] != '{' && raw[i] != '[' {
			continue
		}
		starts++
		value, end, closed := scanJSONValue(raw, i)
		if !closed {
			truncated = true
			if truncatedAt < 0 {
				truncatedAt = i
			}
			continue
		}
		// 未闭合文档内部的片段不能当作整份 JSON：输出被截断时这里全是残片。
		if truncatedAt >= 0 && i > truncatedAt {
			continue
		}
		at := i
		// 只把最外层候选当成候选文档，嵌套对象不是独立的整份 JSON。
		i = end - 1
		if !json.Valid([]byte(value)) {
			if brokenAt < 0 {
				broken, brokenAt = value, at
			}
			continue
		}
		found = append(found, candidate{value: value, at: at, clean: !strings.ContainsAny(raw[end:], "{}[]")})
	}
	switch {
	case len(found) == 1 && found[0].clean:
		return found[0].value, nil
	case len(found) > 1:
		return "", fmt.Errorf("%w：输出里出现了 %d 段完整 JSON（第一段在第 %d 字节），无法确定哪一段是本集内容", ErrNoJSON, len(found), found[0].at+1)
	case truncated:
		return "", fmt.Errorf("%w：JSON 结构没有完整闭合（常见于输出被上限截断，或字符串内含裸换行），共 %d 字节", ErrNoJSON, len(raw))
	case len(found) == 1:
		return "", fmt.Errorf("%w：第 %d 字节起的 JSON 之后还有另一段结构化内容（疑似重复输出或残缺片段）", ErrNoJSON, found[0].at+1)
	case brokenAt >= 0:
		return "", fmt.Errorf("%w：第 %d 字节起的 JSON 不合法，%s", ErrNoJSON, brokenAt+1, describeJSONDefect(broken))
	default:
		return "", ErrNoJSON
	}
}

// scanJSONValue 从 start（必须是 { 或 [）起按括号配对扫出一个候选值。
// 字符串里的括号与转义不算结构；字符串里出现裸换行说明这段候选已经损坏。
// 返回候选文本、候选结束后的第一个字节下标（即右括号之后）。
func scanJSONValue(raw string, start int) (string, int, bool) {
	closer := byte('}')
	if raw[start] == '[' {
		closer = ']'
	}
	depth, inString, escaped := 0, false, false
	for i := start; i < len(raw); i++ {
		c := raw[i]
		if inString {
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '\n' || c == '\r':
				return "", start, false
			case c == '"':
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case '{', '[':
			depth++
		case '}', ']':
			depth--
			if depth == 0 {
				if c != closer {
					return "", start, false
				}
				return raw[start : i+1], i + 1, true
			}
		}
	}
	return "", start, false
}

// describeJSONDefect 给出候选里第一个语法错误的位置和原文，便于判断模型到底写错了什么。
func describeJSONDefect(candidate string) string {
	var probe any
	var syntax *json.SyntaxError
	if err := json.Unmarshal([]byte(candidate), &probe); !errors.As(err, &syntax) {
		return "解析器没有给出具体位置"
	}
	return fmt.Sprintf("第 %d 字节附近为 %q", syntax.Offset, snippet(candidate, int(syntax.Offset)-1, 24))
}

func snippet(text string, at, radius int) string {
	if at < 0 {
		at = 0
	}
	if at > len(text) {
		at = len(text)
	}
	from, to := max(at-radius, 0), min(at+radius, len(text))
	return strings.ToValidUTF8(text[from:to], "")
}

// repairJSONDocument 修复模型最常见的三类分隔符错误：
// 字符串里未转义的半角引号（模型常把强调词写成 "美白牙膏"）、字符串里的裸换行/制表符、多余的尾逗号。
// 只做确定性改写，改完仍要整份通过 json.Valid，否则把原始错误交回调用方。
func repairJSONDocument(raw string) (string, bool) {
	repaired := dropTrailingCommas(escapeRawControlInStrings(escapeStrayQuotesInStrings(raw)))
	if repaired == raw {
		return "", false
	}
	value, err := extractJSONDocument(repaired)
	if err != nil {
		return "", false
	}
	return value, true
}

// escapeStrayQuotesInStrings 把字符串值内部未转义的半角引号改成 \"。
// 判据是局部的：字符串里遇到的引号，只有后面跟着 , } ] : 或文本结束时才算合法的字符串结束，
// 否则它就是正文里的强调引号（"手从琳琅满目的"美白牙膏"架上抽出一盒"）。
// 改坏的候选过不了 json.Valid，由调用方丢弃。
func escapeStrayQuotesInStrings(raw string) string {
	var b strings.Builder
	b.Grow(len(raw) + 16)
	inString, escaped, changed := false, false, false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if !inString {
			if c == '"' {
				inString = true
			}
			b.WriteByte(c)
			continue
		}
		switch {
		case escaped:
			escaped = false
			b.WriteByte(c)
		case c == '\\':
			escaped = true
			b.WriteByte(c)
		case c == '"':
			if next := nextSignificantByte(raw, i+1); next == 0 || strings.IndexByte(",}]:", next) >= 0 {
				inString = false
				b.WriteByte(c)
				continue
			}
			b.WriteString(`\"`)
			changed = true
		default:
			b.WriteByte(c)
		}
	}
	if !changed {
		return raw
	}
	return b.String()
}

func nextSignificantByte(raw string, from int) byte {
	for i := from; i < len(raw); i++ {
		switch raw[i] {
		case ' ', '\t', '\r', '\n':
			continue
		}
		return raw[i]
	}
	return 0
}

func escapeRawControlInStrings(raw string) string {
	if !strings.ContainsAny(raw, "\n\r\t") {
		return raw
	}
	var b strings.Builder
	b.Grow(len(raw) + 16)
	inString, escaped := false, false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if !inString {
			if c == '"' {
				inString = true
			}
			b.WriteByte(c)
			continue
		}
		switch {
		case escaped:
			escaped = false
			b.WriteByte(c)
		case c == '\\':
			escaped = true
			b.WriteByte(c)
		case c == '"':
			inString = false
			b.WriteByte(c)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\r':
			b.WriteString(`\r`)
		case c == '\t':
			b.WriteString(`\t`)
		case c < 0x20:
			fmt.Fprintf(&b, `\u%04x`, c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func dropTrailingCommas(raw string) string {
	var b strings.Builder
	b.Grow(len(raw))
	inString, escaped := false, false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if inString {
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
			b.WriteByte(c)
			continue
		}
		switch c {
		case '"':
			inString = true
		case ',':
			next := i + 1
			for next < len(raw) && strings.ContainsRune(" \t\r\n", rune(raw[next])) {
				next++
			}
			if next < len(raw) && (raw[next] == '}' || raw[next] == ']') {
				continue
			}
		}
		b.WriteByte(c)
	}
	return b.String()
}
