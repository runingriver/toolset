package utils

import "strings"

// EscapeLike 转义 SQLite LIKE 模式中的通配符和转义符本身。
func EscapeLike(value string, escChar rune) string {
	esc := string(escChar)
	repr := strings.NewReplacer(
		"%", esc+"%",
		"_", esc+"_",
		esc, esc+esc,
	)
	return repr.Replace(value)
}
