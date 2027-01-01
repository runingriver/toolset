package timestamp

import (
	"fmt"
	"strings"
	"time"
)

// strftime 保留旧 Workflow 的 Python strftime 配置语法。
func strftime(value time.Time, format string) (string, error) {
	var output strings.Builder
	for index := 0; index < len(format); index++ {
		if format[index] != '%' {
			output.WriteByte(format[index])
			continue
		}
		index++
		if index >= len(format) {
			return "", fmt.Errorf("末尾存在不完整的 %% 指令")
		}
		directive := format[index]
		switch directive {
		case '%':
			output.WriteByte('%')
		case 'Y':
			output.WriteString(value.Format("2006"))
		case 'm':
			output.WriteString(value.Format("01"))
		case 'd':
			output.WriteString(value.Format("02"))
		case 'H':
			output.WriteString(value.Format("15"))
		case 'M':
			output.WriteString(value.Format("04"))
		case 'S':
			output.WriteString(value.Format("05"))
		case 'f':
			output.WriteString(fmt.Sprintf("%06d", value.Nanosecond()/int(time.Microsecond)))
		case 'z':
			output.WriteString(value.Format("-0700"))
		case 'Z':
			output.WriteString(value.Format("MST"))
		default:
			return "", fmt.Errorf("不支持格式指令 %%%c", directive)
		}
	}
	return output.String(), nil
}
