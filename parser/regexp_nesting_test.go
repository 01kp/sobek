package parser

import (
	"strings"
	"testing"
)

func TestRegexpNestingDepth(t *testing.T) {
	for _, pattern := range []string{
		strings.Repeat("(", 8000000),
		strings.Repeat("(?:", 1000000) + "a" + strings.Repeat(")", 1000000),
	} {
		_, err := TransformRegExp(pattern, false, false)
		if err == nil || !strings.Contains(err.Error(), "Maximum nesting depth exceeded") {
			t.Fatalf("%.10q...: %v", pattern, err)
		}
	}
	ok := strings.Repeat("(", maxRegexpNestingDepth) + "a" + strings.Repeat(")", maxRegexpNestingDepth)
	if res, err := TransformRegExp(ok, false, false); err != nil || res != ok {
		t.Fatal(err)
	}
}
