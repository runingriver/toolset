// Package alfred 定义 Alfred Script Filter 的输入输出模型。
package alfred

import (
	"encoding/json"
	"io"
)

// Item 是 Alfred Script Filter 的一条候选结果。
type Item struct {
	Title     string            `json:"title"`
	Subtitle  string            `json:"subtitle,omitempty"`
	Arg       string            `json:"arg,omitempty"`
	Valid     bool              `json:"valid"`
	UID       string            `json:"uid,omitempty"`
	Icon      *Icon             `json:"icon,omitempty"`
	Variables map[string]string `json:"variables,omitempty"`
}

// Icon 指向 Workflow 包内的结果图标。
type Icon struct {
	Path string `json:"path"`
}

// Feedback 是 Alfred Script Filter 约定的顶层 JSON 对象。
type Feedback struct {
	Items []Item `json:"items"`
}

// Write 将候选结果编码到 Alfred 读取的标准输出。
func Write(w io.Writer, items []Item) error {
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(Feedback{Items: items})
}

// ErrorItem 创建不可执行的错误结果。
func ErrorItem(title, detail string) Item {
	return Item{
		Title:    title,
		Subtitle: detail,
		Valid:    false,
	}
}
