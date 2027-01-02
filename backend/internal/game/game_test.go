package game

import "testing"

func TestGenerateCode(t *testing.T) {
	code := GenerateCode()
	if len(code) != codeLength {
		t.Errorf("code length = %d, want %d", len(code), codeLength)
	}

	codes := make(map[string]bool)
	for i := 0; i < 100; i++ {
		c := GenerateCode()
		if codes[c] {
			t.Errorf("duplicate code generated: %s", c)
		}
		codes[c] = true
	}
}

func TestValidCategory(t *testing.T) {
	tests := []struct {
		cat  Category
		want bool
	}{
		{CategoryEasy, true},
		{CategoryMedium, true},
		{CategoryHard, true},
		{"invalid", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(string(tt.cat), func(t *testing.T) {
			if got := ValidCategory(tt.cat); got != tt.want {
				t.Errorf("ValidCategory(%q) = %v, want %v", tt.cat, got, tt.want)
			}
		})
	}
}
