// Package workflow 根据工具 Registry 生成 Alfred Workflow 的 info.plist。
package workflow

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/runingriver/toolset/tools/alfred-super-tools/internal/framework"
)

const (
	workflowName    = "超级效率"
	workflowBundle  = "com.hzz.alfred.super-tools"
	workflowVersion = "0.1.0"
)

type plistWriter struct {
	writer io.Writer
	err    error
}

func Generate(writer io.Writer, registry *framework.Registry) error {
	tools := registry.Tools()
	if len(tools) == 0 {
		return fmt.Errorf("至少需要注册一个工具")
	}
	variables, secrets, err := collectVariables(tools)
	if err != nil {
		return err
	}

	plist := &plistWriter{writer: writer}
	plist.raw("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	plist.raw("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	plist.raw("<plist version=\"1.0\">\n<dict>\n")
	plist.keyString("bundleid", workflowBundle)
	plist.keyString("category", "Tools")

	plist.key("connections")
	plist.raw("<dict>\n")
	clipboardUID := stableUID("output:clipboard")
	for _, tool := range tools {
		uid := stableUID("tool:" + tool.Spec().Name)
		plist.key(uid)
		plist.raw("<array><dict>\n")
		plist.keyString("destinationuid", clipboardUID)
		plist.keyInteger("modifiers", 0)
		plist.keyString("modifiersubtext", "")
		plist.keyBool("vitoclose", false)
		plist.raw("</dict></array>\n")
	}
	plist.raw("</dict>\n")

	plist.keyString("createdby", "hzz")
	plist.keyString("description", "使用 Go 实现的可扩展 Alfred 工具集合")
	plist.keyBool("disabled", false)
	plist.keyString("name", workflowName)
	plist.key("objects")
	plist.raw("<array>\n")
	for _, tool := range tools {
		writeToolObject(plist, tool.Spec())
	}
	writeClipboardObject(plist, clipboardUID)
	plist.raw("</array>\n")

	plist.keyString("readme", "使用 otp 生成 TOTP 验证码，使用 ts 转换时间。详细配置见项目 README。")
	plist.key("uidata")
	plist.raw("<dict>\n")
	for index, tool := range tools {
		plist.key(stableUID("tool:" + tool.Spec().Name))
		plist.raw("<dict>")
		plist.keyInteger("xpos", 0)
		plist.keyInteger("ypos", index*140)
		plist.raw("</dict>\n")
	}
	plist.key(clipboardUID)
	plist.raw("<dict>")
	plist.keyInteger("xpos", 420)
	plist.keyInteger("ypos", (len(tools)-1)*70)
	plist.raw("</dict>\n</dict>\n")

	plist.key("variables")
	plist.raw("<dict>\n")
	for _, variable := range variables {
		plist.keyString(variable.Name, variable.Default)
	}
	plist.raw("</dict>\n")
	plist.key("variablesdontexport")
	plist.raw("<array>")
	for _, name := range secrets {
		plist.string(name)
	}
	plist.raw("</array>\n")
	plist.keyString("version", workflowVersion)
	plist.keyString("webaddress", "https://github.com/runingriver/toolset")
	plist.raw("</dict>\n</plist>\n")
	return plist.err
}

func writeToolObject(plist *plistWriter, spec framework.Spec) {
	plist.raw("<dict>\n")
	plist.key("config")
	plist.raw("<dict>\n")
	plist.keyInteger("argumenttrimmode", 0)
	plist.keyString("keyword", spec.Keyword)
	plist.keyInteger("escaping", 126)
	plist.keyInteger("scriptargtype", 0)
	plist.keyBool("queuedelayimmediatelyinitially", false)
	plist.keyInteger("queuedelaymode", 0)
	plist.keyBool("argumenttreatemptyqueryasnil", true)
	if spec.ArgumentMode == framework.NoArgument {
		plist.keyInteger("argumenttype", 2)
	} else {
		plist.keyInteger("argumenttype", 1)
	}
	script := "./run.sh " + spec.Name
	if spec.ArgumentMode != framework.NoArgument {
		script += " \"{query}\""
	}
	plist.keyString("script", script)
	plist.keyInteger("queuemode", 2)
	plist.keyBool("alfredfiltersresults", false)
	plist.keyInteger("alfredfiltersresultsmatchmode", 0)
	plist.keyString("runningsubtext", spec.RunningSubtitle)
	plist.keyString("title", spec.Title)
	plist.keyString("subtext", spec.Subtitle)
	plist.keyInteger("type", 0)
	plist.keyString("scriptfile", "")
	plist.keyInteger("queuedelaycustom", 3)
	plist.keyBool("withspace", spec.ArgumentMode != framework.NoArgument)
	plist.raw("</dict>\n")
	plist.keyString("uid", stableUID("tool:"+spec.Name))
	plist.keyString("type", "alfred.workflow.input.scriptfilter")
	plist.keyInteger("version", 3)
	plist.raw("</dict>\n")
}

func writeClipboardObject(plist *plistWriter, uid string) {
	plist.raw("<dict>\n")
	plist.key("config")
	plist.raw("<dict>\n")
	plist.keyBool("ignoredynamicplaceholders", false)
	plist.keyBool("transient", false)
	plist.keyString("clipboardtext", "{query}")
	plist.keyBool("autopaste", false)
	plist.raw("</dict>\n")
	plist.keyString("uid", uid)
	plist.keyString("type", "alfred.workflow.output.clipboard")
	plist.keyInteger("version", 3)
	plist.raw("</dict>\n")
}

func collectVariables(tools []framework.Tool) ([]framework.Variable, []string, error) {
	byName := make(map[string]framework.Variable)
	for _, tool := range tools {
		for _, variable := range tool.Spec().Variables {
			if variable.Name == "" {
				return nil, nil, fmt.Errorf("工具 %q 声明了空变量名", tool.Spec().Name)
			}
			if existing, ok := byName[variable.Name]; ok && existing != variable {
				return nil, nil, fmt.Errorf("环境变量 %q 的声明冲突", variable.Name)
			}
			byName[variable.Name] = variable
		}
	}
	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Strings(names)
	variables := make([]framework.Variable, 0, len(names))
	secrets := make([]string, 0)
	for _, name := range names {
		variable := byName[name]
		variables = append(variables, variable)
		if variable.Secret {
			secrets = append(secrets, name)
		}
	}
	return variables, secrets, nil
}

func stableUID(seed string) string {
	sum := sha256.Sum256([]byte(seed))
	hexValue := strings.ToUpper(hex.EncodeToString(sum[:16]))
	return fmt.Sprintf("%s-%s-%s-%s-%s", hexValue[0:8], hexValue[8:12], hexValue[12:16], hexValue[16:20], hexValue[20:32])
}

func (plist *plistWriter) raw(value string) {
	if plist.err != nil {
		return
	}
	_, plist.err = io.WriteString(plist.writer, value)
}

func (plist *plistWriter) key(value string) {
	plist.raw("<key>" + escape(value) + "</key>")
}

func (plist *plistWriter) string(value string) {
	plist.raw("<string>" + escape(value) + "</string>")
}

func (plist *plistWriter) keyString(key, value string) {
	plist.key(key)
	plist.string(value)
	plist.raw("\n")
}

func (plist *plistWriter) keyInteger(key string, value int) {
	plist.key(key)
	plist.raw(fmt.Sprintf("<integer>%d</integer>\n", value))
}

func (plist *plistWriter) keyBool(key string, value bool) {
	plist.key(key)
	if value {
		plist.raw("<true/>\n")
	} else {
		plist.raw("<false/>\n")
	}
}

func escape(value string) string {
	var output strings.Builder
	_ = xml.EscapeText(&output, []byte(value))
	return output.String()
}
