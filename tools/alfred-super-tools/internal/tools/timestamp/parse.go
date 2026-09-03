package timestamp

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/araddon/dateparse"
	"github.com/olebedev/when"
	"github.com/olebedev/when/rules/common"
	"github.com/olebedev/when/rules/en"
	"github.com/olebedev/when/rules/zh"
)

type inputKind int

const (
	kindNow inputKind = iota
	kindTimestamp
	kindDate
	kindDelta
)

type parsedInput struct {
	Time time.Time
	Kind inputKind
}

var (
	deltaPattern = regexp.MustCompile(`^(.*?)\s*([+-])\s*(\d+)\s*([YMdhms])$`)
	chineseDatePattern = regexp.MustCompile(`^(?:(\d{4})年)?(\d{1,2})月(\d{1,2})(?:日|号)(?:\s*(\d{1,2})(?:点|时)(?:(\d{1,2})分?)?(?:(\d{1,2})秒?)?)?$`)
	colonTimePattern = regexp.MustCompile(`^(\d{1,2}):(\d{2})(?::(\d{2}))?$`)
	chineseTimePattern = regexp.MustCompile(`^(\d{1,2})(?:点|时)(?:(\d{1,2})分?)?(?:(\d{1,2})秒)?$`)
	relativeDayPattern = regexp.MustCompile(`^(now|现在|today|今天|yesterday|昨天|前天|tomorrow|明天|后天)(?:\s+|的)?(.*)$`)
	chineseWeekdayPattern = regexp.MustCompile(`^(本|这|下|上)(?:周|星期)([一二三四五六日天1-7])(?:\s+|的)?(.*)$`)
	chineseRelativePattern = regexp.MustCompile(`^(\d+)\s*(年|个月|月|周|星期|天|小时|分钟|分|秒)\s*(前|后)$`)
	ambiguousNumericDatePattern = regexp.MustCompile(`^(\d{1,2})[-/.](\d{1,2})[-/.](\d{2}|\d{4})(?:\s|$)`)
)

func parseInput(query string, now time.Time, localZone *time.Location) (parsedInput, error) {
	if query == "" {
		return parsedInput{Time: now, Kind: kindNow}, nil
	}
	if delta, ok, err := parseDelta(query, now, localZone); ok || err != nil {
		return parsedInput{Time: delta, Kind: kindDelta}, err
	}
	if compact, ok := parseCompactDate(query, localZone); ok {
		return parsedInput{Time: compact, Kind: kindDate}, nil
	}
	if isSignedDigits(query) {
		value, err := parseUnixTimestamp(query)
		return parsedInput{Time: value, Kind: kindTimestamp}, err
	}
	value, err := parseDateExpression(query, now, localZone)
	return parsedInput{Time: value, Kind: kindDate}, err
}

func parseDelta(query string, now time.Time, localZone *time.Location) (time.Time, bool, error) {
	match := deltaPattern.FindStringSubmatch(query)
	if match == nil {
		return time.Time{}, false, nil
	}
	baseText := strings.TrimSpace(match[1])
	base := now
	if baseText != "" {
		parsed, err := parseInput(baseText, now, localZone)
		if err != nil {
			return time.Time{}, true, fmt.Errorf("偏移基准时间无效：%w", err)
		}
		base = parsed.Time
	}
	amount, err := strconv.Atoi(match[3])
	if err != nil {
		return time.Time{}, true, fmt.Errorf("偏移量超出范围")
	}
	if match[2] == "-" {
		amount = -amount
	}
	result, err := addDelta(base, amount, match[4])
	return result, true, err
}

func addDelta(base time.Time, amount int, unit string) (time.Time, error) {
	switch unit {
	case "Y":
		return addClampedYears(base, amount), nil
	case "M":
		return addClampedMonths(base, amount), nil
	case "d":
		return base.AddDate(0, 0, amount), nil
	case "h":
		return base.Add(time.Duration(amount) * time.Hour), nil
	case "m":
		return base.Add(time.Duration(amount) * time.Minute), nil
	case "s":
		return base.Add(time.Duration(amount) * time.Second), nil
	default:
		return time.Time{}, fmt.Errorf("不支持偏移单位 %q", unit)
	}
}

// Go 的 AddDate 会把 1 月 31 日 +1 月归一化到 3 月；dateutil.relativedelta
// 则会落在 2 月最后一天。这里显式截断日期，保持原工具的月底语义。
func addClampedMonths(base time.Time, months int) time.Time {
	year, month, day := base.Date()
	totalMonths := year*12 + int(month) - 1 + months
	targetYear := totalMonths / 12
	targetMonth := totalMonths % 12
	if targetMonth < 0 {
		targetMonth += 12
		targetYear--
	}
	monthValue := time.Month(targetMonth + 1)
	if last := daysInMonth(targetYear, monthValue); day > last {
		day = last
	}
	hour, minute, second := base.Clock()
	return time.Date(targetYear, monthValue, day, hour, minute, second, base.Nanosecond(), base.Location())
}

func addClampedYears(base time.Time, years int) time.Time {
	year, month, day := base.Date()
	targetYear := year + years
	if last := daysInMonth(targetYear, month); day > last {
		day = last
	}
	hour, minute, second := base.Clock()
	return time.Date(targetYear, month, day, hour, minute, second, base.Nanosecond(), base.Location())
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func parseCompactDate(query string, location *time.Location) (time.Time, bool) {
	layout := ""
	switch len(query) {
	case 8:
		layout = "20060102"
	case 12:
		layout = "200601021504"
	case 14:
		layout = "20060102150405"
	default:
		return time.Time{}, false
	}
	if !isSignedDigits(query) || strings.HasPrefix(query, "-") || strings.HasPrefix(query, "+") {
		return time.Time{}, false
	}
	value, err := time.ParseInLocation(layout, query, location)
	if err != nil {
		return time.Time{}, false
	}
	return value, true
}

func parseUnixTimestamp(query string) (time.Time, error) {
	value, err := strconv.ParseInt(query, 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("时间戳超出 int64 范围")
	}
	digits := len(strings.TrimLeft(query, "+-"))
	switch {
	case digits <= 10:
		return time.Unix(value, 0), nil
	case digits <= 13:
		return time.Unix(value/1_000, (value%1_000)*int64(time.Millisecond)), nil
	case digits <= 16:
		return time.Unix(value/1_000_000, (value%1_000_000)*int64(time.Microsecond)), nil
	case digits <= 19:
		return time.Unix(value/1_000_000_000, value%1_000_000_000), nil
	default:
		return time.Time{}, fmt.Errorf("仅支持秒、毫秒、微秒或纳秒时间戳")
	}
}

func parseDateExpression(query string, now time.Time, localZone *time.Location) (time.Time, error) {
	query, parseZone, err := extractNamedTimezone(query, localZone)
	if err != nil {
		return time.Time{}, err
	}
	if value, ok, err := parseRelativeDay(query, now.In(parseZone), parseZone); ok || err != nil {
		return value, err
	}
	if value, ok, err := parseChineseWeekday(query, now.In(parseZone), parseZone); ok || err != nil {
		return value, err
	}
	if value, ok := parseChineseDate(query, now.In(parseZone), parseZone); ok {
		return value, nil
	}
	if value, ok := parseTimeOnly(query, now.In(parseZone), parseZone); ok {
		return value, nil
	}
	if value, ok, err := parseChineseRelative(query, now.In(parseZone)); ok || err != nil {
		return value, err
	}
	if match := ambiguousNumericDatePattern.FindStringSubmatch(query); match != nil {
		first, _ := strconv.Atoi(match[1])
		second, _ := strconv.Atoi(match[2])
		if first <= 12 && second <= 12 {
			return time.Time{}, fmt.Errorf("日期存在月/日歧义，请改用年-月-日格式")
		}
	}
	if value, err := dateparse.ParseIn(query, parseZone); err == nil {
		if value.Year() == 0 {
			value = replaceYear(value, now.In(parseZone).Year())
		}
		return value, nil
	}
	if value, ok, err := parseNaturalLanguage(query, now.In(parseZone)); ok || err != nil {
		return value, err
	}
	return time.Time{}, fmt.Errorf("无法识别该时间表达式")
}

func parseChineseWeekday(query string, now time.Time, location *time.Location) (time.Time, bool, error) {
	match := chineseWeekdayPattern.FindStringSubmatch(strings.TrimSpace(query))
	if match == nil {
		return time.Time{}, false, nil
	}
	weekOffset := 0
	switch match[1] {
	case "下":
		weekOffset = 1
	case "上":
		weekOffset = -1
	}
	weekdayOffsets := map[string]int{
		"一": 0, "1": 0,
		"二": 1, "2": 1,
		"三": 2, "3": 2,
		"四": 3, "4": 3,
		"五": 4, "5": 4,
		"六": 5, "6": 5,
		"日": 6, "天": 6, "7": 6,
	}
	daysSinceMonday := (int(now.Weekday()) + 6) % 7
	target := now.AddDate(0, 0, -daysSinceMonday+weekOffset*7+weekdayOffsets[match[2]])
	remainder := strings.TrimSpace(match[3])
	if remainder == "" {
		year, month, day := target.Date()
		return time.Date(year, month, day, 0, 0, 0, 0, location), true, nil
	}
	clock, ok := parseTimeOnly(remainder, target, location)
	if !ok {
		return time.Time{}, true, fmt.Errorf("无法识别星期表达式后的时间")
	}
	return clock, true, nil
}

func parseChineseRelative(query string, now time.Time) (time.Time, bool, error) {
	match := chineseRelativePattern.FindStringSubmatch(strings.TrimSpace(query))
	if match == nil {
		return time.Time{}, false, nil
	}
	amount, err := strconv.Atoi(match[1])
	if err != nil {
		return time.Time{}, true, fmt.Errorf("相对时间数量超出范围")
	}
	if match[3] == "前" {
		amount = -amount
	}
	unit := match[2]
	switch unit {
	case "年":
		return addClampedYears(now, amount), true, nil
	case "个月", "月":
		return addClampedMonths(now, amount), true, nil
	case "周", "星期":
		return now.AddDate(0, 0, amount*7), true, nil
	case "天":
		return now.AddDate(0, 0, amount), true, nil
	case "小时":
		return now.Add(time.Duration(amount) * time.Hour), true, nil
	case "分钟", "分":
		return now.Add(time.Duration(amount) * time.Minute), true, nil
	case "秒":
		return now.Add(time.Duration(amount) * time.Second), true, nil
	default:
		return time.Time{}, true, fmt.Errorf("不支持相对时间单位 %q", unit)
	}
}

func replaceYear(value time.Time, year int) time.Time {
	_, month, day := value.Date()
	hour, minute, second := value.Clock()
	if last := daysInMonth(year, month); day > last {
		day = last
	}
	return time.Date(year, month, day, hour, minute, second, value.Nanosecond(), value.Location())
}

func extractNamedTimezone(query string, fallback *time.Location) (string, *time.Location, error) {
	fields := strings.Fields(query)
	if len(fields) < 2 {
		return query, fallback, nil
	}
	candidate := fields[len(fields)-1]
	if !strings.Contains(candidate, "/") && candidate != "UTC" && candidate != "GMT" && candidate != "EST" {
		return query, fallback, nil
	}
	location, err := time.LoadLocation(candidate)
	if err != nil {
		return "", nil, fmt.Errorf("无效时区 %q", candidate)
	}
	return strings.TrimSpace(strings.TrimSuffix(query, candidate)), location, nil
}

func parseRelativeDay(query string, now time.Time, location *time.Location) (time.Time, bool, error) {
	match := relativeDayPattern.FindStringSubmatch(strings.TrimSpace(query))
	if match == nil {
		return time.Time{}, false, nil
	}
	word := strings.ToLower(match[1])
	dayOffset := 0
	switch word {
	case "now", "现在":
		if strings.TrimSpace(match[2]) == "" {
			return now, true, nil
		}
	case "yesterday", "昨天":
		dayOffset = -1
	case "前天":
		dayOffset = -2
	case "tomorrow", "明天":
		dayOffset = 1
	case "后天":
		dayOffset = 2
	}
	base := now.AddDate(0, 0, dayOffset)
	remainder := strings.TrimSpace(match[2])
	if remainder == "" {
		year, month, day := base.Date()
		return time.Date(year, month, day, 0, 0, 0, 0, location), true, nil
	}
	clock, ok := parseTimeOnly(remainder, base, location)
	if !ok {
		return time.Time{}, true, fmt.Errorf("无法识别 %q 后的时间", match[1])
	}
	return clock, true, nil
}

func parseChineseDate(query string, now time.Time, location *time.Location) (time.Time, bool) {
	match := chineseDatePattern.FindStringSubmatch(strings.TrimSpace(query))
	if match == nil {
		return time.Time{}, false
	}
	year := now.Year()
	if match[1] != "" {
		year, _ = strconv.Atoi(match[1])
	}
	month, _ := strconv.Atoi(match[2])
	day, _ := strconv.Atoi(match[3])
	hour := parseOptionalNumber(match[4])
	minute := parseOptionalNumber(match[5])
	second := parseOptionalNumber(match[6])
	value := time.Date(year, time.Month(month), day, hour, minute, second, 0, location)
	actualYear, actualMonth, actualDay := value.Date()
	if actualYear != year || actualMonth != time.Month(month) || actualDay != day || hour > 23 || minute > 59 || second > 59 {
		return time.Time{}, false
	}
	return value, true
}

func parseTimeOnly(query string, base time.Time, location *time.Location) (time.Time, bool) {
	query = strings.TrimSpace(query)
	match := colonTimePattern.FindStringSubmatch(query)
	if match == nil {
		match = chineseTimePattern.FindStringSubmatch(query)
	}
	if match == nil {
		return time.Time{}, false
	}
	hour, _ := strconv.Atoi(match[1])
	minute := parseOptionalNumber(match[2])
	second := parseOptionalNumber(match[3])
	if hour > 23 || minute > 59 || second > 59 {
		return time.Time{}, false
	}
	year, month, day := base.Date()
	return time.Date(year, month, day, hour, minute, second, 0, location), true
}

func parseOptionalNumber(value string) int {
	if value == "" {
		return 0
	}
	parsed, _ := strconv.Atoi(value)
	return parsed
}

func parseNaturalLanguage(query string, base time.Time) (time.Time, bool, error) {
	parser := when.New(nil)
	parser.Add(en.All...)
	parser.Add(zh.All...)
	parser.Add(common.All...)
	result, err := parser.Parse(query, base)
	if err != nil {
		return time.Time{}, true, fmt.Errorf("自然语言时间解析失败：%w", err)
	}
	if result == nil {
		return time.Time{}, false, nil
	}
	if normalizeNaturalText(result.Text) != normalizeNaturalText(query) {
		return time.Time{}, true, fmt.Errorf("输入包含无法识别的非时间内容")
	}
	return result.Time, true, nil
}

func normalizeNaturalText(value string) string {
	return strings.ToLower(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, value))
}

func isSignedDigits(value string) bool {
	if value == "" {
		return false
	}
	for index, r := range value {
		if index == 0 && (r == '+' || r == '-') {
			continue
		}
		if !unicode.IsDigit(r) || r > unicode.MaxASCII {
			return false
		}
	}
	return value != "+" && value != "-"
}
