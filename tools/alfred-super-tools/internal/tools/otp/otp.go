// Package otp 实现基于 RFC 6238 的 TOTP 生成工具。
package otp

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"strings"
	"unicode"

	"github.com/runingriver/toolset/tools/alfred-super-tools/internal/alfred"
	"github.com/runingriver/toolset/tools/alfred-super-tools/internal/framework"
)

const (
	secretEnvironment = "OTP_SECRET"
	totpPeriodSeconds = int64(30)
	codeDigits        = 6
)

type Tool struct{}

func New() Tool {
	return Tool{}
}

func (Tool) Spec() framework.Spec {
	return framework.Spec{
		Name:            "otp",
		Keyword:         "otp",
		Title:           "超级效率｜生成 TOTP 验证码",
		Subtitle:        "按下回车复制验证码",
		RunningSubtitle: "正在生成验证码…",
		Icon:            "icons/otp.png",
		ArgumentMode:    framework.NoArgument,
		Variables: []framework.Variable{
			{Name: secretEnvironment, Secret: true},
		},
	}
}

func (Tool) Run(ctx context.Context, runtime framework.Runtime, _ string) ([]alfred.Item, error) {
	configuration := strings.TrimSpace(runtime.Getenv(secretEnvironment))
	if configuration == "" {
		return []alfred.Item{alfred.ErrorItem(
			"❔ 未配置 OTP 账户",
			"请在 Alfred 环境变量 OTP_SECRET 中按 key:secret,key:secret 配置",
		)}, nil
	}

	now := runtime.Now()
	remaining := totpPeriodSeconds - modulo(now.Unix(), totpPeriodSeconds)
	seenKeys := make(map[string]struct{})
	entries := strings.Split(configuration, ",")
	items := make([]alfred.Item, 0, len(entries))

	for index, rawEntry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		key, secret, parseErr := parseEntry(rawEntry)
		if key == "" {
			key = fmt.Sprintf("配置项 %d", index+1)
		}
		if parseErr == nil {
			if _, exists := seenKeys[key]; exists {
				parseErr = fmt.Errorf("key 重复")
			} else {
				seenKeys[key] = struct{}{}
			}
		}
		if parseErr != nil {
			items = append(items, invalidItem(key, parseErr.Error()))
			continue
		}

		code, err := generate(secret, now.Unix())
		if err != nil {
			items = append(items, invalidItem(key, err.Error()))
			continue
		}
		items = append(items, alfred.Item{
			Title:    fmt.Sprintf("🔑 %s: %s", key, code),
			Subtitle: fmt.Sprintf("TOTP 有效期 30 秒，剩余 %d 秒；按下回车复制验证码", remaining),
			Arg:      code,
			Valid:    true,
			UID:      "otp-" + key,
		})
	}
	return items, nil
}

func parseEntry(raw string) (key string, secret string, err error) {
	entry := strings.TrimSpace(raw)
	if entry == "" {
		return "", "", fmt.Errorf("配置为空")
	}
	key, secret, found := strings.Cut(entry, ":")
	key = strings.TrimSpace(key)
	secret = strings.TrimSpace(secret)
	if !found {
		return "", "", fmt.Errorf("格式错误，应为 key:secret")
	}
	if key == "" {
		return "", "", fmt.Errorf("key 不能为空")
	}
	if strings.ContainsAny(key, ":,") {
		return key, "", fmt.Errorf("key 不能包含冒号或逗号")
	}
	if strings.IndexFunc(key, unicode.IsControl) >= 0 {
		return "", "", fmt.Errorf("key 不能包含控制字符")
	}
	if secret == "" {
		return key, "", fmt.Errorf("Secret 不能为空")
	}
	return key, secret, nil
}

func generate(secret string, unixSeconds int64) (string, error) {
	normalized := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return unicode.ToUpper(r)
	}, secret)
	normalized = strings.TrimRight(normalized, "=")
	decoded, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(normalized)
	if err != nil || len(decoded) == 0 {
		return "", fmt.Errorf("Secret 不是合法的 Base32")
	}

	counter := uint64(unixSeconds / totpPeriodSeconds)
	message := make([]byte, 8)
	binary.BigEndian.PutUint64(message, counter)
	hash := hmac.New(sha1.New, decoded)
	_, _ = hash.Write(message)
	digest := hash.Sum(nil)
	offset := digest[len(digest)-1] & 0x0f
	value := binary.BigEndian.Uint32(digest[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%0*d", codeDigits, value%1_000_000), nil
}

func invalidItem(key, reason string) alfred.Item {
	return alfred.ErrorItem(
		fmt.Sprintf("❌ %s: %s", key, reason),
		"请修改 Alfred 环境变量 OTP_SECRET；Secret 不会被输出或记录",
	)
}

func modulo(value, divisor int64) int64 {
	result := value % divisor
	if result < 0 {
		result += divisor
	}
	return result
}
