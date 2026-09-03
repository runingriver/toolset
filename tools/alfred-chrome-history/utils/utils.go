package utils

import (
	"fmt"
	"os"
	"os/user"
	"strings"
)

// ExpandTilde 展开 ~ 和 ~user，且不依赖 Alfred 不会加载的 shell 启动文件。
func ExpandTilde(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("路径不能为空")
	}
	if path[0] != '~' {
		return path, nil
	}

	separator := strings.IndexAny(path, "/\\")
	var head, tail string
	if separator == -1 {
		head = path
	} else {
		head, tail = path[:separator], path[separator:]
	}

	if head == "~" {
		home, err := os.UserHomeDir()
		if err != nil {
			return path, err
		}
		return home + tail, nil
	}
	account, err := user.Lookup(head[1:])
	if err != nil {
		return path, err
	}
	return account.HomeDir + tail, nil
}
