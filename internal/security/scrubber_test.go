package security

import "testing"

func TestScrub(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Hello world", "Hello world"},
		{"My key is API_KEY=sk-1234567890abcdef123456", "My key is [REDACTED_SECRET]"},
		{"Contact me at test@example.com", "Contact me at [REDACTED_PII]"},
		{"Password: 'password123'", "[REDACTED_SECRET]"},
		{"Bearer abcdef1234567890", "[REDACTED_SECRET]"},
		{"My AWS key is AKIA1234567890ABCDEF", "My AWS key is [REDACTED_SECRET]"},
		{"Internal IP is 192.168.1.1", "Internal IP is [REDACTED_PII]"},
		{"Long random string: a1B2c3D4e5F6g7H8i9J0k1L2m3N4o5P6", "Long random string: [REDACTED_ENTROPY]"},
		{"Log file: /home/bamn/Vigilance/internal/intent/store.go", "Log file: ./internal/intent/store.go"},
		{"Bridge path ~/UnityVibeBridge/cmd/main.go", "Bridge path ./UnityVibeBridge/cmd/main.go"},
		{"Windows path C:\\Users\\bamn\\project\\file.txt", "Windows path ./bamn/project/file.txt"},
	}

	for _, tt := range tests {
		result := Scrub(tt.input)
		if result != tt.expected {
			t.Errorf("Scrub(%q) = %q, expected %q", tt.input, result, tt.expected)
		}
	}
}

func TestScrubMap(t *testing.T) {
	input := map[string]any{
		"reasoning": "Using key secret=1234567890abcdef",
		"meta": map[string]any{
			"email": "user@test.com",
		},
		"safe": "data",
	}

	result := ScrubMap(input)

	if result["reasoning"] != "Using key [REDACTED_SECRET]" {
		t.Errorf("Expected redacted reasoning, got %v", result["reasoning"])
	}
	
	meta := result["meta"].(map[string]any)
	if meta["email"] != "[REDACTED_PII]" {
		t.Errorf("Expected redacted email, got %v", meta["email"])
	}
}
