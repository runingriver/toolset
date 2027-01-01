// Package timestamp 实现时间字符串、时间戳和时间偏移的双向转换。
package timestamp

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/runingriver/toolset/tools/alfred-super-tools/internal/alfred"
	"github.com/runingriver/toolset/tools/alfred-super-tools/internal/framework"
)

const (
	formatEnvironment   = "SUPER_TIMESTAMP_FORMAT"
	timezoneEnvironment = "SUPER_TIMESTAMP_TIMEZONE"
	defaultFormat       = "%Y-%m-%d %H:%M:%S"
	defaultTimezones    = "EST,UTC,Asia/Shanghai"
)

type Tool struct{}

func New() Tool {
	return Tool{}
}

func (Tool) Spec() framework.Spec {
	return framework.Spec{
		Name:            "ts",
		Keyword:         "ts",
		Title:           "超级效率｜时间戳转换",
		Subtitle:        "输入时间、时间戳或偏移表达式",
		RunningSubtitle: "正在转换时间…",
		Icon:            "icons/ts.png",
		ArgumentMode:    framework.OptionalArgument,
		Variables: []framework.Variable{
			{Name: formatEnvironment, Default: defaultFormat},
			{Name: timezoneEnvironment, Default: defaultTimezones},
		},
	}
}

func (Tool) Run(ctx context.Context, runtime framework.Runtime, query string) ([]alfred.Item, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	localZone := runtime.LocalZone
	if localZone == nil {
		localZone = time.Local
	}
	now := runtime.Now().In(localZone)
	parsed, err := parseInput(strings.TrimSpace(query), now, localZone)
	if err != nil {
		return []alfred.Item{alfred.ErrorItem(
			"错误的输入："+query,
			"转换失败："+err.Error(),
		)}, nil
	}

	format := strings.TrimSpace(runtime.Getenv(formatEnvironment))
	if format == "" {
		format = defaultFormat
	}
	if _, err := strftime(parsed.Time, format); err != nil {
		return []alfred.Item{alfred.ErrorItem(
			"❌ 时间格式配置无效",
			fmt.Sprintf("%s：%v", formatEnvironment, err),
		)}, nil
	}

	switch parsed.Kind {
	case kindTimestamp:
		return timestampToTimeItems(parsed.Time, localZone, format, runtime.Getenv(timezoneEnvironment)), nil
	case kindDelta:
		return deltaItems(parsed.Time, localZone, format), nil
	case kindNow, kindDate:
		return timeToTimestampItems(parsed.Time, localZone, format), nil
	default:
		return nil, fmt.Errorf("未知的时间解析结果")
	}
}

func timeToTimestampItems(value time.Time, localZone *time.Location, format string) []alfred.Item {
	localText, _ := strftime(value.In(localZone), format)
	values := []struct {
		unit  string
		value string
	}{
		{unit: "s", value: fmt.Sprintf("%d", value.Unix())},
		{unit: "ms", value: fmt.Sprintf("%d", value.UnixMilli())},
		{unit: "us", value: fmt.Sprintf("%d", value.UnixMicro())},
	}
	items := make([]alfred.Item, 0, len(values))
	for _, candidate := range values {
		items = append(items, alfred.Item{
			Title:    candidate.value,
			Subtitle: fmt.Sprintf("🔢（%s）时间戳；（local）%s", candidate.unit, localText),
			Arg:      candidate.value,
			Valid:    true,
			UID:      "ts-unit-" + candidate.unit,
		})
	}
	return items
}

func timestampToTimeItems(value time.Time, localZone *time.Location, format, timezoneConfig string) []alfred.Item {
	items := make([]alfred.Item, 0, 1+len(parseTimezones(timezoneConfig)))
	localText, _ := strftime(value.In(localZone), format)
	items = append(items, alfred.Item{
		Title:    "🔠 " + localText,
		Subtitle: "（local）转换时间为 " + localText,
		Arg:      localText,
		Valid:    true,
		UID:      "ts-zone-local",
	})

	for _, name := range parseTimezones(timezoneConfig) {
		zone, err := time.LoadLocation(name)
		if err != nil {
			items = append(items, alfred.ErrorItem(
				"❌ 无效时区："+name,
				"请检查 "+timezoneEnvironment+"；其他时区不受影响",
			))
			continue
		}
		text, err := strftime(value.In(zone), format)
		if err != nil {
			items = append(items, alfred.ErrorItem("❌ 时间格式化失败", err.Error()))
			continue
		}
		items = append(items, alfred.Item{
			Title:    "🔠 " + text,
			Subtitle: fmt.Sprintf("（%s）转换时间为 %s", name, text),
			Arg:      text,
			Valid:    true,
			UID:      "ts-zone-" + name,
		})
	}
	return items
}

func deltaItems(value time.Time, localZone *time.Location, format string) []alfred.Item {
	localText, _ := strftime(value.In(localZone), format)
	unixText := fmt.Sprintf("%d", value.Unix())
	return []alfred.Item{
		{
			Title:    "🔢 " + localText,
			Subtitle: "转换时间戳为 " + unixText,
			Arg:      unixText,
			Valid:    true,
			UID:      "ts-delta-timestamp",
		},
		{
			Title:    "🔠 " + localText,
			Subtitle: "（local）转换时间为 " + localText,
			Arg:      localText,
			Valid:    true,
			UID:      "ts-delta-local",
		},
	}
}

func parseTimezones(configuration string) []string {
	if strings.TrimSpace(configuration) == "" {
		configuration = defaultTimezones
	}
	seen := make(map[string]struct{})
	result := make([]string, 0)
	for _, raw := range strings.Split(configuration, ",") {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		if _, exists := seen[name]; exists {
			continue
		}
		seen[name] = struct{}{}
		result = append(result, name)
	}
	return result
}
