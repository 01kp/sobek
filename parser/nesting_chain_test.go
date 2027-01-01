package parser

import (
	"strings"
	"testing"
)

func TestChainNestingLimit(t *testing.T) {
	for _, c := range []struct{ start, link, end string }{
		{"1", "+1", ""}, {"1", "*1", ""}, {"1", "**1", ""}, {"1", "&&1", ""}, {"1", "||1", ""}, {"1", "??1", ""},
		{"1", "<1", ""}, {"1", "==1", ""}, {"1", "|1", ""}, {"1", "&1", ""}, {"1", "^1", ""}, {"1", "<<1", ""},
		{"1", " in 1", ""}, {"1", " instanceof 1", ""},
		{"a", ".a", ""}, {"a", "[1]", ""}, {"a", "()", ""}, {"a", "?.a", ""}, {"a", "``", ""}, {"new a", ".a", "()"},
	} {
		_, err := ParseFile(nil, "", c.start+strings.Repeat(c.link, maxNestingDepth+1)+c.end, 0)
		if err == nil || !strings.Contains(err.Error(), "Maximum nesting depth exceeded") {
			t.Errorf("%.12s: unexpected error: %v", c.start+c.link, err)
		}
		if _, err := ParseFile(nil, "", c.start+strings.Repeat(c.link, maxNestingDepth/4)+c.end, 0); err != nil {
			t.Errorf("%.12s: unexpected error below the limit: %v", c.start+c.link, err)
		}
	}
	// Each level of brackets adds the height of its own chain.
	nested := strings.Repeat("(", 20) + "1" + strings.Repeat(strings.Repeat("+1", 600)+")", 20)
	if _, err := ParseFile(nil, "", nested, 0); err == nil || !strings.Contains(err.Error(), "Maximum nesting depth exceeded") {
		t.Errorf("nested chains: unexpected error: %v", err)
	}
	// Chains that are side by side do not nest.
	if _, err := ParseFile(nil, "", "["+strings.Repeat("a.b.c()+1,", 20000)+"];"+strings.Repeat("a.b.c();", 20000), 0); err != nil {
		t.Error(err)
	}
}
