package sobek

import "testing"

func TestArrayMethodsLengthChangedByArguments(t *testing.T) {
	const SCRIPT = `
	function check(name, expected, call, length) {
		var a = [1, 2, 3, 4];
		var res = call(a, function(value) {
			return {
				valueOf: function() {
					while (a.length > length) {
						delete a[a.length - 1];
						a.length--;
					}
					return value;
				}
			};
		});
		assert(compareArray(res, expected), name + ": " + res);
	}
	check("fill", [9, 9, 9, 9], function(a, n) { return a.fill(9, n(0), 4); }, 0);
	check("copyWithin", [1, 1], function(a, n) { return a.copyWithin(1, 0, n(3)); }, 1);
	check("slice", [1, undefined, undefined], function(a, n) { return a.slice(0, n(3)); }, 1);
	check("splice", [undefined, undefined], function(a, n) { return a.splice(1, n(2), 7, 8, 9); }, 0);
	check("splice target", [1, 7, 8, 9, undefined], function(a, n) { a.splice(1, n(2), 7, 8, 9); return a; }, 1);
	check("toSpliced", [1, 7, 8, 9, undefined], function(a, n) { return a.toSpliced(1, n(2), 7, 8, 9); }, 1);
	check("indexOf", [-1], function(a, n) { return [a.indexOf(3, n(1))]; }, 0);
	check("lastIndexOf", [-1], function(a, n) { return [a.lastIndexOf(3, n(3))]; }, 0);
	check("includes", [true], function(a, n) { return [a.includes(undefined, n(1))]; }, 0);
	`
	testScriptWithTestLib(SCRIPT, _undefined, t)
}

func TestArraySortChangedByCompareFunction(t *testing.T) {
	const SCRIPT = `
	var a = [4, 2, 3, 1];
	a.sort(function(x, y) {
		a.length = 0;
		return x - y;
	});
	assert(compareArray(a, [1, 2, 3, 4]), "shrunk: " + a);

	a = [4, , 2, , 1];
	a.sort(function(x, y) {
		a.length = 1;
		return x - y;
	});
	assert(compareArray(a, [1, 2, 4]), "shrunk with holes: " + a);

	a = [3, , 1];
	a.sort(function(x, y) {
		a[1] = 2;
		return x - y;
	});
	assert(compareArray(a, [1, 3, undefined]), "filled hole: " + a);
	assert.sameValue(a.hasOwnProperty(2), false);
	assert.sameValue(a.includes(undefined), true);

	a = [4, 2, 3, 1];
	assert.throws(Test262Error, function() {
		a.sort(function(x, y) {
			throw new Test262Error();
		});
	});
	assert(compareArray(a, [4, 2, 3, 1]), "exception: " + a);
	`
	testScriptWithTestLib(SCRIPT, _undefined, t)
}

func TestArraySpliceIntoItself(t *testing.T) {
	const SCRIPT = `
	var a = [1, 2, 3, 4], C = function() {};
	C[Symbol.species] = function() {
		return a;
	};
	a.constructor = C;
	assert.sameValue(a.splice(1, 2, 5), a);
	assert(compareArray(a, [2, 5, undefined]), "" + a);
	assert.sameValue(a.hasOwnProperty(2), false);
	`
	testScriptWithTestLib(SCRIPT, _undefined, t)
}

func TestArrayProtoStaleLength(t *testing.T) {
	t.Run("slice", func(t *testing.T) {
		const SCRIPT = `
		var a = [1, 2, 3, 4];
		a.constructor = {};
		a.constructor[Symbol.species] = function() {
			delete a.constructor;
			a.splice(0);
			return Object.setPrototypeOf([], null);
		};
		var res = a.slice(2, 4);
		assert.sameValue(res.length, 2, "length");
		assert.sameValue(0 in res, false, "res[0] is hole");
		assert.sameValue(1 in res, false, "res[1] is hole");
		`
		testScriptWithTestLib(SCRIPT, _undefined, t)
	})

	t.Run("splice_species_proxy_shrink", func(t *testing.T) {
		const SCRIPT = `
		var a = [1, 2, 3, 4];
		a.constructor = {};
		a.constructor[Symbol.species] = function() {
			return new Proxy([], {
				defineProperty: function(target, key, desc) {
					a.length = 0;
					return Reflect.defineProperty(target, key, desc);
				}
			});
		};
		var res = a.splice(1, 2, 99);
		assert.sameValue(res.length, 2, "deleted length");
		assert.sameValue(res[0], 2, "res[0]");
		assert.sameValue(1 in res, false, "res[1] is hole");
		assert.sameValue(a.length, 3, "new length");
		assert.sameValue(0 in a, false, "a[0] is hole");
		assert.sameValue(a[1], 99, "a[1]");
		assert.sameValue(2 in a, false, "a[2] is hole");
		`
		testScriptWithTestLib(SCRIPT, _undefined, t)
	})

	t.Run("splice_species_returns_self", func(t *testing.T) {
		const SCRIPT = `
		var a = [1, 2, 3, 4];
		a.constructor = {};
		a.constructor[Symbol.species] = function() {
			return a;
		};
		var res = a.splice(1, 2, 99);
		assert.sameValue(res, a, "returns self");
		assert.sameValue(a.length, 3, "new length");
		assert.sameValue(a[0], 2, "a[0]");
		assert.sameValue(a[1], 99, "a[1]");
		assert.sameValue(2 in a, false, "a[2] is hole");
		`
		testScriptWithTestLib(SCRIPT, _undefined, t)
	})

	t.Run("splice", func(t *testing.T) {
		const SCRIPT = `
		var a = [1, 2, 3, 4];
		var res = a.splice({ valueOf: function() { a.splice(0); return 2; } }, 1, 99);
		assert.sameValue(res.length, 1, "deleted length");
		assert.sameValue(0 in res, false, "deleted[0] is hole");
		assert.sameValue(a.length, 4, "new length");
		assert.sameValue(a[2], 99, "inserted item");
		`
		testScriptWithTestLib(SCRIPT, _undefined, t)
	})

	t.Run("toSpliced", func(t *testing.T) {
		const SCRIPT = `
		var a = [1, 2, 3, 4];
		var res = a.toSpliced({ valueOf: function() { a.splice(0); return 2; } }, 1, 99);
		assert.sameValue(res.length, 4, "length");
		assert.sameValue(res[0], undefined, "res[0]");
		assert.sameValue(res[1], undefined, "res[1]");
		assert.sameValue(res[2], 99, "res[2]");
		assert.sameValue(res[3], undefined, "res[3]");
		`
		testScriptWithTestLib(SCRIPT, _undefined, t)
	})

	t.Run("toSpliced_equal_count_shrunk", func(t *testing.T) {
		const SCRIPT = `
		var a = [1, 2, 3];
		var res = a.toSpliced({ valueOf: function() { a.splice(1); return 1; } }, 1, 99);
		assert.sameValue(res.length, 3, "length");
		assert.sameValue(res[0], 1, "res[0]");
		assert.sameValue(res[1], 99, "res[1]");
		assert.sameValue(res[2], undefined, "res[2]");
		`
		testScriptWithTestLib(SCRIPT, _undefined, t)
	})
}

func TestArrayChangedWhileConvertingArguments(t *testing.T) {
	const SCRIPT = `
	let a;
	function shrink(n) {
		a = [1, 2, 3, 4, 5];
		return {valueOf() { a.splice(0, 3); return n; }};
	}
	function grow(n) {
		a = [1, 2, 3, 4, 5];
		return {valueOf() { a.unshift(7, 8, 9); return n; }};
	}

	let i = shrink(4);
	assert.sameValue(a.indexOf(5, i), -1);
	i = grow(0);
	assert.sameValue(a.indexOf(5, i), -1);
	i = shrink(4);
	assert.sameValue(a.lastIndexOf(4, i), 0);
	i = shrink(3);
	assert.sameValue(a.includes(undefined, i), true);
	i = grow(0);
	assert.sameValue(a.includes(5, i), false);

	i = shrink(3);
	assert.sameValue(a.fill("x", i), a);
	assert.sameValue(JSON.stringify(a), '[4,5,null,"x","x"]');
	assert.sameValue(2 in a, false);

	i = shrink(3);
	assert.sameValue(a.copyWithin(i, 0), a);
	assert.sameValue(JSON.stringify(a), '[4,5,null,4,5]');

	i = shrink(1);
	assert(compareArray(a.toSpliced(i, 1), [4, undefined, undefined, undefined]));
	i = grow(1);
	assert(compareArray(a.toSpliced(i, 1, "x"), [7, "x", 9, 1, 2]));

	i = shrink(1);
	const deleted = a.splice(i, 2, "x");
	assert.sameValue(JSON.stringify(deleted), '[5,null]');
	assert.sameValue(1 in deleted, false);
	assert.sameValue(JSON.stringify(a), '[4,"x",null,null]');
	assert.sameValue(2 in a, false);
	`
	testScriptWithTestLib(SCRIPT, _undefined, t)
}

func TestArraySpliceChangedBySpecies(t *testing.T) {
	const SCRIPT = `
	let a = [1, 2, 3, 4, 5];
	const res = new Proxy([], {
		defineProperty(target, key, desc) {
			a.length = 1;
			return Reflect.defineProperty(target, key, desc);
		}
	});
	a.constructor = {[Symbol.species]: function() { return res; }};
	assert.sameValue(a.splice(0, 3), res);
	assert.sameValue(JSON.stringify(res), "[1,null,null]");
	assert.sameValue(a.length, 2);
	assert.sameValue(0 in a, false);

	a = [1, 2, 3, 4, 5];
	a.constructor = {[Symbol.species]: function() { return a; }};
	assert.sameValue(a.splice(0, 3), a);
	assert.sameValue(a.length, 2);
	assert.sameValue(0 in a, false);
	`
	testScriptWithTestLib(SCRIPT, _undefined, t)
}

func TestArraySliceChangedBySpecies(t *testing.T) {
	const SCRIPT = `
	const a = [1, 2, 3, 4];
	a.constructor = {[Symbol.species]: function() {
		a.constructor = undefined;
		a.splice(1);
		return Object.setPrototypeOf([], null);
	}};
	const res = a.slice(2);
	assert.sameValue(res.length, 2);
	assert.sameValue(0 in res, false);
	`
	testScriptWithTestLib(SCRIPT, _undefined, t)
}

func TestArrayChangedWhileSorting(t *testing.T) {
	const SCRIPT = `
	let a = [3, 1, 2];
	a.sort((x, y) => { a.length = 1; return x - y; });
	assert(compareArray(a, [1, 2, 3]));

	a = [3, 1, 2];
	a.sort((x, y) => { a[3] = "x"; return x - y; });
	assert(compareArray(a, [1, 2, 3, "x"]));

	const b = {toString() { a.length = 0; return "b"; }};
	a = [b, "a"];
	a.sort();
	assert(compareArray(a, ["a", b]));

	a = [3, 1, 2];
	a.sort((x, y) => { a[0] = 99; return x - y; });
	assert(compareArray(a, [1, 2, 3]));

	a = [3, 1, 2];
	assert.throws(Test262Error, () => a.sort((x, y) => {
		if (x + y === 3) {
			throw new Test262Error();
		}
		return x - y;
	}));
	assert(compareArray(a, [3, 1, 2]));
	`
	testScriptWithTestLib(SCRIPT, _undefined, t)
}

func TestGoSliceReflectShrinkWhileSorting(t *testing.T) {
	vm := New()
	s := []int{4, 2, 3}
	vm.Set("s", &s)
	_, err := vm.RunString(`s.sort((x, y) => { s.length = 1; return x - y; })`)
	if err != nil {
		t.Fatal(err)
	}
	if len(s) != 1 || s[0] != 4 {
		t.Fatalf("val: %v", s)
	}
}

func TestGoSliceShrinkWhileSorting(t *testing.T) {
	vm := New()
	s := []interface{}{4, 2, 3}
	vm.Set("s", &s)
	_, err := vm.RunString(`s.sort((x, y) => { s.length = 1; return x - y; })`)
	if err != nil {
		t.Fatal(err)
	}
	if len(s) != 1 || s[0] != 4 {
		t.Fatalf("val: %v", s)
	}
}

func TestArrayMapKeepsHoles(t *testing.T) {
	const SCRIPT = `
	const a = new Array(3).map(x => 1);
	assert.sameValue(0 in a, false);
	assert.sameValue(a.includes(undefined), true);
	assert.sameValue(a.join("-"), "--");
	let calls = 0;
	a.forEach(() => calls++);
	assert.sameValue(calls, 0);
	assert(compareArray([...a], [undefined, undefined, undefined]));
	assert(compareArray([, 2, 1].map(x => x).sort(), [1, 2, ,]));
	`
	testScriptWithTestLib(SCRIPT, _undefined, t)
}
