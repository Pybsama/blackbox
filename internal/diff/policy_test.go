package diff

import (
	"regexp"
	"testing"
)

func TestPolicyQuotedPattern(t *testing.T) {
	policy := ParsePolicy([]byte(`sensitive_patterns:
  - "label\s*=\s*\"[^\"]+\"" # quoted value
`))
	const want = `label\s*=\s*"[^"]+"`
	if got := policy.SensitivePatterns; len(got) != 1 || got[0] != want {
		t.Fatalf("SensitivePatterns = %q, want [%q]", got, want)
	}
	pattern := regexp.MustCompile(policy.SensitivePatterns[0])
	if !pattern.MatchString(`label = "blue"`) || pattern.MatchString(`label = blue`) {
		t.Errorf("unexpected matches for %q", pattern)
	}
}

func TestUnquote(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`"a # \"b\" # c" # comment`, `a # "b" # c`},
		{`"dir\\" # comment`, `dir\`},
		{`"a\\\"b"`, `a\"b`},
		{`"unfinished\`, `unfinished\`},
		{`'it''s \d' # comment`, `it's \d`},
		{`plain # comment`, `plain`},
	} {
		if got := unquote(tc.input); got != tc.want {
			t.Errorf("unquote(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
