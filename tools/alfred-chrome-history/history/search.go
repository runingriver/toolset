package history

import (
	"fmt"
	"math"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/runingriver/toolset/tools/alfred-chrome-history/utils"
	"golang.org/x/text/unicode/norm"
)

const (
	defaultResultLimit = 50
	maxResultLimit     = 200
	fuzzyCandidatePool = 2000
	likeEscapeChar     = '\\'
)

type querySpec struct {
	phrase string
	tokens []string
}

// Search 分四步完成：精确召回、必要时模糊补充、URL 去重与评分、稳定排序。
// 模糊候选池有上限，但精确匹配不受该池限制，低访问量的精确结果仍可被发现。
func (h *History) Search(query string, limit int) ([]Result, error) {
	spec := newQuerySpec(query)
	if len(spec.tokens) == 0 {
		return []Result{}, nil
	}
	limit = normalizeLimit(limit)

	// 多取一批精确候选，为 fragment 去重和最终评分预留空间。
	exactLimit := limit * 12
	if exactLimit < 600 {
		exactLimit = 600
	}
	exact, err := h.queryExactCandidates(spec.tokens, exactLimit)
	if err != nil {
		return nil, err
	}

	candidates := exact
	if len(exact) < limit {
		// 只有精确结果不足时才读取热门与最近记录，控制每次搜索的 CPU 和 I/O。
		popular, err := h.queryPopularCandidates(fuzzyCandidatePool)
		if err != nil {
			return nil, err
		}
		recent, err := h.queryRecentCandidates(fuzzyCandidatePool)
		if err != nil {
			return nil, err
		}
		candidates = mergeByID(exact, popular, recent)
	}

	entries := deduplicateByFragment(candidates)
	results := make([]Result, 0, len(entries))
	now := time.Now()
	for _, entry := range entries {
		score, matched := scoreEntry(spec, entry, now)
		if !matched {
			continue
		}
		results = append(results, Result{Entry: entry, Score: score})
	}

	// 分数相同时依次使用访问次数、最近时间和 URL，保证结果顺序可复现。
	sort.SliceStable(results, func(i, j int) bool {
		if math.Abs(results[i].Score-results[j].Score) > 0.0001 {
			return results[i].Score > results[j].Score
		}
		if results[i].VisitCount != results[j].VisitCount {
			return results[i].VisitCount > results[j].VisitCount
		}
		if !results[i].LastVisitTime.Equal(results[j].LastVisitTime) {
			return results[i].LastVisitTime.After(results[j].LastVisitTime)
		}
		return results[i].URL < results[j].URL
	})

	if len(results) > limit {
		results = results[:limit]
	}
	return results, nil
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return defaultResultLimit
	}
	if limit > maxResultLimit {
		return maxResultLimit
	}
	return limit
}

func newQuerySpec(query string) querySpec {
	normalized := normalizeText(query)
	return querySpec{
		phrase: normalized,
		tokens: strings.Fields(normalized),
	}
}

func normalizeText(value string) string {
	return strings.ToLower(strings.TrimSpace(norm.NFKC.String(value)))
}

func (h *History) queryExactCandidates(tokens []string, limit int) ([]Entry, error) {
	// SQL 结构仅由 token 数量决定；用户输入始终通过参数绑定，避免拼接注入。
	clauses := make([]string, 0, len(tokens))
	params := make([]interface{}, 0, len(tokens)*2+1)
	for _, token := range tokens {
		clauses = append(clauses, "(title LIKE ? ESCAPE '\\' OR url LIKE ? ESCAPE '\\')")
		likeValue := "%" + utils.EscapeLike(token, likeEscapeChar) + "%"
		params = append(params, likeValue, likeValue)
	}
	params = append(params, limit)

	statement := fmt.Sprintf(`
		SELECT id, url, COALESCE(title, ''), visit_count, typed_count, last_visit_time
		FROM urls
		WHERE hidden = 0
		  AND url <> ''
		  AND %s
		ORDER BY visit_count DESC, typed_count DESC, last_visit_time DESC
		LIMIT ?
	`, strings.Join(clauses, " AND "))

	return h.readEntries(statement, params...)
}

func (h *History) queryPopularCandidates(limit int) ([]Entry, error) {
	const statement = `
		SELECT id, url, COALESCE(title, ''), visit_count, typed_count, last_visit_time
		FROM urls
		WHERE hidden = 0
		  AND url <> ''
		ORDER BY visit_count DESC, typed_count DESC, last_visit_time DESC
		LIMIT ?
	`
	return h.readEntries(statement, limit)
}

func (h *History) queryRecentCandidates(limit int) ([]Entry, error) {
	const statement = `
		SELECT id, url, COALESCE(title, ''), visit_count, typed_count, last_visit_time
		FROM urls
		WHERE hidden = 0
		  AND url <> ''
		ORDER BY last_visit_time DESC, visit_count DESC, typed_count DESC
		LIMIT ?
	`
	return h.readEntries(statement, limit)
}

func (h *History) readEntries(statement string, params ...interface{}) ([]Entry, error) {
	rows, err := h.db.Query(statement, params...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := make([]Entry, 0)
	for rows.Next() {
		var entry Entry
		if err := scanEntry(rows, &entry); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func mergeByID(groups ...[]Entry) []Entry {
	total := 0
	for _, group := range groups {
		total += len(group)
	}
	seen := make(map[int]struct{}, total)
	merged := make([]Entry, 0, total)
	for _, group := range groups {
		for _, entry := range group {
			if _, exists := seen[entry.ID]; exists {
				continue
			}
			seen[entry.ID] = struct{}{}
			merged = append(merged, entry)
		}
	}
	return merged
}

func deduplicateByFragment(entries []Entry) []Entry {
	// Chrome 可能为同一页面的不同 #fragment 保存多条记录。聚合计数，并保留
	// 最近一次记录的标题，使排序信号不因去重而丢失。
	grouped := make(map[string]*Entry, len(entries))
	order := make([]string, 0, len(entries))
	for _, entry := range entries {
		canonical := canonicalURL(entry.URL)
		if canonical == "" {
			continue
		}
		if existing, exists := grouped[canonical]; exists {
			existing.VisitCount += entry.VisitCount
			existing.TypedCount += entry.TypedCount
			if entry.LastVisitTime.After(existing.LastVisitTime) {
				existing.LastVisitTime = entry.LastVisitTime
				if entry.Title != "" {
					existing.Title = entry.Title
				}
			}
			continue
		}
		entry.URL = canonical
		copyOfEntry := entry
		grouped[canonical] = &copyOfEntry
		order = append(order, canonical)
	}

	result := make([]Entry, 0, len(order))
	for _, key := range order {
		result = append(result, *grouped[key])
	}
	return result
}

func canonicalURL(rawURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		if index := strings.IndexByte(rawURL, '#'); index >= 0 {
			return rawURL[:index]
		}
		return rawURL
	}
	parsed.Fragment = ""
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	parsed.Host = strings.ToLower(parsed.Host)
	return parsed.String()
}

func scoreEntry(spec querySpec, entry Entry, now time.Time) (float64, bool) {
	// 文本相关度是主信号；访问/手输次数和时间衰减只用于温和调整顺序。
	title := normalizeText(entry.Title)
	rawURL := normalizeText(entry.URL)
	host := ""
	if parsed, err := url.Parse(entry.URL); err == nil {
		host = normalizeText(strings.TrimPrefix(parsed.Hostname(), "www."))
	}

	score := 0.0
	fuzzyMatches := 0
	if title == spec.phrase {
		score += 240
	}
	if host == spec.phrase {
		score += 220
	}
	if strings.Contains(title, spec.phrase) {
		score += 100
	}
	if strings.Contains(host, spec.phrase) {
		score += 90
	}
	if strings.Contains(rawURL, spec.phrase) {
		score += 60
	}

	titleWords := splitWords(title)
	hostWords := splitWords(host)
	urlWords := splitWords(rawURL)
	for _, token := range spec.tokens {
		tokenScore, fuzzy := scoreToken(token, title, host, rawURL, titleWords, hostWords, urlWords)
		if tokenScore == 0 {
			return 0, false
		}
		score += tokenScore
		if fuzzy {
			fuzzyMatches++
		}
	}
	score -= float64(fuzzyMatches) * 30

	score += math.Min(42, math.Log1p(float64(entry.VisitCount))*5)
	score += math.Min(28, math.Log1p(float64(entry.TypedCount))*7)
	if !entry.LastVisitTime.IsZero() {
		age := now.Sub(entry.LastVisitTime)
		if age < 0 {
			age = 0
		}
		score += 30 * math.Exp(-age.Hours()/(24*180))
	}
	return score, true
}

func scoreToken(token, title, host, rawURL string, titleWords, hostWords, urlWords []string) (float64, bool) {
	best := 0.0
	if strings.Contains(title, token) {
		best = 125
		if hasBoundaryMatch(title, token) {
			best += 22
		}
	}
	if strings.Contains(host, token) {
		candidate := 140.0
		if hasBoundaryMatch(host, token) {
			candidate += 25
		}
		best = math.Max(best, candidate)
	}
	if strings.Contains(rawURL, token) {
		candidate := 88.0
		if hasBoundaryMatch(rawURL, token) {
			candidate += 15
		}
		best = math.Max(best, candidate)
	}
	if best > 0 {
		return best, false
	}

	best = math.Max(best, bestFuzzyWordScore(token, titleWords, 88))
	best = math.Max(best, bestFuzzyWordScore(token, hostWords, 105))
	best = math.Max(best, bestFuzzyWordScore(token, urlWords, 68))
	if best < 45 {
		return 0, false
	}
	return best, true
}

func hasBoundaryMatch(value, token string) bool {
	index := strings.Index(value, token)
	for index >= 0 {
		if index == 0 {
			return true
		}
		previous, _ := utf8.DecodeLastRuneInString(value[:index])
		if !unicode.IsLetter(previous) && !unicode.IsNumber(previous) {
			return true
		}
		nextStart := index + len(token)
		next := strings.Index(value[nextStart:], token)
		if next < 0 {
			break
		}
		index = nextStart + next
	}
	return false
}

func splitWords(value string) []string {
	return strings.FieldsFunc(value, func(character rune) bool {
		return !unicode.IsLetter(character) && !unicode.IsNumber(character)
	})
}

func bestFuzzyWordScore(token string, words []string, base float64) float64 {
	if len([]rune(token)) < 3 {
		return 0
	}
	best := 0.0
	for _, word := range words {
		similarity := fuzzySimilarity(token, word)
		if similarity >= 0.62 {
			best = math.Max(best, base*similarity)
		}
	}
	return best
}

func fuzzySimilarity(query, candidate string) float64 {
	// 同时考虑少量拼写错误（编辑距离）和保持字符顺序的缩写（子序列）。
	queryRunes := []rune(query)
	candidateRunes := []rune(candidate)
	if len(queryRunes) == 0 || len(candidateRunes) == 0 {
		return 0
	}

	longest := len(queryRunes)
	if len(candidateRunes) > longest {
		longest = len(candidateRunes)
	}
	maxDistance := 1
	if longest >= 5 {
		maxDistance = 2
	}
	if longest >= 9 {
		maxDistance = 3
	}

	distance := levenshteinDistance(queryRunes, candidateRunes, maxDistance)
	editScore := 0.0
	if distance <= maxDistance {
		editScore = 1 - float64(distance)/float64(longest)
	}
	return math.Max(editScore, subsequenceSimilarity(queryRunes, candidateRunes))
}

func levenshteinDistance(left, right []rune, cutoff int) int {
	if difference := len(left) - len(right); difference > cutoff || difference < -cutoff {
		return cutoff + 1
	}
	previous := make([]int, len(right)+1)
	current := make([]int, len(right)+1)
	for index := range previous {
		previous[index] = index
	}
	for leftIndex, leftRune := range left {
		current[0] = leftIndex + 1
		rowMinimum := current[0]
		for rightIndex, rightRune := range right {
			cost := 0
			if leftRune != rightRune {
				cost = 1
			}
			current[rightIndex+1] = minThree(
				current[rightIndex]+1,
				previous[rightIndex+1]+1,
				previous[rightIndex]+cost,
			)
			if current[rightIndex+1] < rowMinimum {
				rowMinimum = current[rightIndex+1]
			}
		}
		if rowMinimum > cutoff {
			return cutoff + 1
		}
		previous, current = current, previous
	}
	return previous[len(right)]
}

func subsequenceSimilarity(query, candidate []rune) float64 {
	if len(query) > len(candidate) {
		return 0
	}
	queryIndex := 0
	firstMatch := -1
	lastMatch := -1
	for candidateIndex, character := range candidate {
		if queryIndex < len(query) && character == query[queryIndex] {
			if firstMatch < 0 {
				firstMatch = candidateIndex
			}
			lastMatch = candidateIndex
			queryIndex++
		}
	}
	if queryIndex != len(query) {
		return 0
	}
	span := lastMatch - firstMatch + 1
	coverage := float64(len(query)) / float64(len(candidate))
	compactness := float64(len(query)) / float64(span)
	return coverage*0.55 + compactness*0.45
}

func minThree(first, second, third int) int {
	if second < first {
		first = second
	}
	if third < first {
		first = third
	}
	return first
}
