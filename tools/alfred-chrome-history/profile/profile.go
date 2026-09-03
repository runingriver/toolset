package profile

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/runingriver/toolset/tools/alfred-chrome-history/utils"
)

const chromeConfigPath = "~/Library/Application Support/Google/Chrome"

// GetProfilePath 接受 Profile 名称或绝对路径。包含目录分隔符的相对路径容易
// 因 Alfred 与终端工作目录不同而产生歧义，因此明确拒绝。
func GetProfilePath(profile string) (string, error) {
	profile = strings.TrimSpace(profile)
	if profile == "" {
		profile = "Default"
	}

	var path string
	switch {
	case strings.HasPrefix(profile, "~"), filepath.IsAbs(profile):
		path = profile
	case strings.Contains(profile, "/"):
		return "", fmt.Errorf("Profile 路径必须是绝对路径：%s", profile)
	default:
		path = filepath.Join(chromeConfigPath, profile)
	}

	expanded, err := utils.ExpandTilde(path)
	if err != nil {
		return "", err
	}
	return filepath.Clean(expanded), nil
}
