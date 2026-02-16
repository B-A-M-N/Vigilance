package security

import (
	"math"
	"regexp"
)

var (
	// Expanded secret patterns
	secretPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)(api[_-]?key|secret|password|token|auth|credential|private[_-]?key|access[_-]?key)[:=]\s*["']?[a-zA-Z0-9_\-\.]{8,}["']?`),
		regexp.MustCompile(`(?i)Bearer\s+[a-zA-Z0-9\-\._~+/]+=*`),
		regexp.MustCompile(`(?i)-----BEGIN\s+.*PRIVATE\s+KEY-----[\s\S]*?-----END\s+.*PRIVATE\s+KEY-----`),
		regexp.MustCompile(`(?i)AKIA[0-9A-Z]{16}`),                                     // AWS Access Key
		regexp.MustCompile(`(?i)ghp_[a-zA-Z0-9]{36}`),                                   // GitHub PAT
		regexp.MustCompile(`(?i)xox[baprs]-[0-9a-zA-Z]{10,48}`),                         // Slack
		regexp.MustCompile(`(?i)[0-9a-f]{32}`),                                          // MD5/Generic hex secret
		regexp.MustCompile(`(?i)https://hooks\.slack\.com/services/[T|B][A-Z0-9_]{8,10}/[A-Z0-9_]{8,10}/[A-Z0-9_]{24}`), // Slack Webhook
	}

	// Expanded PII patterns
	piiPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}\b`),             // Email
		regexp.MustCompile(`\b(?:\+?1[-. ]?)?\(?([0-9]{3})\)?[-. ]?([0-9]{3})[-. ]?([0-9]{4})\b`), // Phone (US)
		regexp.MustCompile(`\b(?:[0-9]{1,3}\.){3}[0-9]{1,3}\b`),                         // IPv4
		regexp.MustCompile(`\b[0-9]{4}-[0-9]{4}-[0-9]{4}-[0-9]{4}\b`),                   // Credit Card
	}
	
	// Token pattern for entropy check (alphanumeric strings > 20 chars)
	tokenCandidate = regexp.MustCompile(`\b[a-zA-Z0-9+/]{20,}={0,2}\b`)
)

const (
	MaxScrubLength = 10000 // Limit text length to prevent ReDoS
	EntropyThreshold = 4.5 // Threshold for Shannon entropy (typical random keys are > 4.5)
)

// Scrub text of potential secrets and PII using optimized replacement
func Scrub(text string) string {
	if text == "" {
		return ""
	}

	// Truncate if excessively long
	if len(text) > MaxScrubLength {
		text = text[:MaxScrubLength] + "... [TRUNCATED_FOR_SECURITY]"
	}

	// We use the original string for regex matching, but could build the result
	// efficiently if we had a single pass parser. For now, sequential regex replacement
	// is safe, though not zero-allocation. 
	
	// 1. Secrets
	for _, re := range secretPatterns {
		text = re.ReplaceAllString(text, "[REDACTED_SECRET]")
	}

	// 2. PII
	for _, re := range piiPatterns {
		text = re.ReplaceAllString(text, "[REDACTED_PII]")
	}

	// 3. Entropy-based redaction
	text = tokenCandidate.ReplaceAllStringFunc(text, func(match string) string {
		if CalculateEntropy(match) > EntropyThreshold {
			return "[REDACTED_ENTROPY]"
		}
		return match
	})

	return text
}

// CalculateEntropy computes the Shannon entropy of a string
func CalculateEntropy(s string) float64 {
	if len(s) == 0 {
		return 0
	}
	
	frequencies := make(map[rune]float64)
	for _, char := range s {
		frequencies[char]++
	}
	
	var entropy float64
	length := float64(len(s))
	
	for _, count := range frequencies {
		p := count / length
		entropy -= p * math.Log2(p)
	}
	
	return entropy
}

// ScrubMap scrubs values in a map recursively, including arrays
func ScrubMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	
	newMap := make(map[string]any)
	for k, v := range m {
		// Scrub keys too
		cleanKey := Scrub(k)
		if cleanKey != k {
			newMap["[REDACTED_KEY]"] = "[REDACTED_VALUE]"
			continue
		}

		newMap[k] = scrubAny(v)
	}
	return newMap
}

func scrubAny(v any) any {
	switch val := v.(type) {
	case string:
		return Scrub(val)
	case map[string]any:
		return ScrubMap(val)
	case []any:
		newSlice := make([]any, len(val))
		for i, item := range val {
			newSlice[i] = scrubAny(item)
		}
		return newSlice
	default:
		return v
	}
}