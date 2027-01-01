package sobek

import (
	"errors"
	"testing"
)

func TestExportLimits(t *testing.T) {
	r := New()
	v, err := r.RunString(`let o = null; for (let i = 0; i < 20000; i++) { o = {x: o}; } o`)
	if err != nil {
		t.Fatal(err)
	}
	func() {
		defer func() {
			err, _ := recover().(error)
			var so *StackOverflowError
			if !errors.As(err, &so) {
				t.Fatalf("deep export: %v", err)
			}
		}()
		v.Export()
	}()

	for _, src := range []string{
		`var a = []; a.length = 4e9; a`,
		`var a = [1]; a[4e9] = 1; a`,
		`var all = []; for (var i = 0; i < 5; i++) { var b = []; b.length = 3e5; all.push(b); } all`,
	} {
		v, err := r.RunString(src)
		if err != nil {
			t.Fatal(err)
		}
		if ex := r.Try(func() { v.Export() }); ex == nil {
			t.Fatalf("%s was exported", src)
		}
	}

	v, err = r.RunString(`var a = [1]; a.length = 1000; a`)
	if err != nil {
		t.Fatal(err)
	}
	if l := len(v.Export().([]interface{})); l != 1000 {
		t.Fatalf("length: %d", l)
	}
}

func TestBoundFunctionChains(t *testing.T) {
	r := New()
	for _, src := range []string{
		`let f = () => 1; for (let i = 0; i < 20000; i++) { f = f.bind(null); Object.defineProperty(f, "name", {value: ""}); } f()`,
		`let g = function() {}; for (let i = 0; i < 20000; i++) { g = g.bind(null); Object.defineProperty(g, "name", {value: ""}); } new g()`,
		`({}) instanceof g`,
	} {
		_, err := r.RunString(src)
		var so *StackOverflowError
		if !errors.As(err, &so) {
			t.Fatalf("%s: %v", src, err)
		}
	}
	_, err := r.RunString(`let h = () => 1; const args = Array(1000).fill(1); for (let i = 0; i < 20; i++) { h = h.bind(null, ...args); }`)
	if err == nil {
		t.Fatal("no limit on bound arguments")
	}
	v, err := r.RunString(`((...a) => a.join()).bind(null, 1, 2).bind(null, 3)(4)`)
	if err != nil || v.String() != "1,2,3,4" {
		t.Fatalf("%v, %v", v, err)
	}
}
