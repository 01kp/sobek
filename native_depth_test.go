package sobek

import (
	"errors"
	"testing"
	"time"
)

// Each script used to end the process with a goroutine stack overflow, or to loop where Interrupt() has no effect.
func TestEndlessNativeRecursion(t *testing.T) {
	const cycle = "const target = {}; const p = new Proxy(target, {}); Object.setPrototypeOf(target, p);"
	for _, script := range []string{
		"function* g() { yield* g(); } g().next()",
		"const it = {[Symbol.iterator]() { return g(); }}; function* g() { yield* it; } g().next()",
		cycle + "p.x",
		cycle + "target.x",
		cycle + "p[0]",
		cycle + "p[Symbol.iterator]",
		cycle + "'x' in p",
		cycle + "0 in p",
		cycle + "Symbol.iterator in p",
		cycle + "p.x = 1",
		cycle + "p[Symbol.iterator] = 1",
		cycle + "p instanceof Date",
		cycle + "Date.prototype.isPrototypeOf(p)",
		cycle + "for (const k in p) {}",
		cycle + "with (p) { x }",
		"const handler = {}; const p = new Proxy({}, handler); Object.setPrototypeOf(handler, p); p.x",
	} {
		vm := New()
		vm.SetMaxCallStackSize(10000)
		timer := time.AfterFunc(20*time.Second, func() { vm.Interrupt("timeout") })
		_, err := vm.RunString(script)
		timer.Stop()
		if so := (*StackOverflowError)(nil); !errors.As(err, &so) {
			t.Errorf("%s: unexpected result: %v", script, err)
		}
		if vm.vm.nativeDepth != 0 {
			t.Errorf("%s: nativeDepth is %d", script, vm.vm.nativeDepth)
		}
		if v, err := vm.RunString("new Proxy({x: 1}, {}).x"); err != nil || v.ToInteger() != 1 {
			t.Errorf("%s: the runtime is not usable afterwards: %v", script, err)
		}
	}
}

func TestProxyInOwnPrototypeChain(t *testing.T) {
	const SCRIPT = `
	// A handler that answers the lookup ends the recursion, so the cycle itself stays allowed.
	const target = {a: 1};
	Object.setPrototypeOf(target, new Proxy(target, {
		get(t, k) { return k in Object.prototype ? undefined : "default " + String(k); },
		has() { return false; }
	}));
	assert.sameValue(target.a, 1);
	assert.sameValue(target.b, "default b");
	assert.sameValue("b" in target, false);

	let p = {x: 1};
	for (let i = 0; i < 5000; i++) {
		p = new Proxy(p, {});
	}
	assert.sameValue(p.x, 1);

	function* g(n) { if (n > 0) { yield* g(n - 1); } yield n; }
	assert.sameValue([...g(100)].length, 101);
	`
	testScriptWithTestLib(SCRIPT, _undefined, t)
}
