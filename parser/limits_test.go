package parser

import (
	"errors"
	"strings"
	"testing"
)

func TestErrorLimit(t *testing.T) {
	for _, src := range []string{
		strings.Repeat("a:", 9000) + ";",
		strings.Repeat("1=2;\n", 5000),
	} {
		_, err := ParseFile(nil, "", src, 0)
		var list ErrorList
		if !errors.As(err, &list) || len(list) > maxErrors {
			t.Fatalf("%.10s: %d errors, %v", src, len(list), err)
		}
	}
}

func TestArrowFuncParamsReadTwice(t *testing.T) {
	nested := func(open string, n int) string {
		return strings.Repeat(open, n) + "1" + strings.Repeat(") => 1", n)
	}
	for _, open := range []string{"(a = ", "async (a = ", "({a} = "} {
		if _, err := ParseFile(nil, "", nested(open, maxReparseNesting), 0); err != nil {
			t.Fatalf("%s: %v", open, err)
		}
		// Without the limit this does not end.
		_, err := ParseFile(nil, "", nested(open, 60), 0)
		if err == nil || !strings.Contains(err.Error(), "Maximum nesting depth exceeded") {
			t.Fatalf("%s: %v", open, err)
		}
	}
	// The body is read once, so it does not count.
	if _, err := ParseFile(nil, "", strings.Repeat("f(({a}) => ", 50)+"1"+strings.Repeat(")", 50), 0); err != nil {
		t.Fatal(err)
	}
}
