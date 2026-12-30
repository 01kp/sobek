package sobek

import (
	"reflect"
	"testing"
)

func TestArray1(t *testing.T) {
	r := &Runtime{}
	a := r.newArray(nil)
	a.setOwnIdx(valueInt(0), asciiString("test"), true)
	if l := a.getStr("length", nil).ToInteger(); l != 1 {
		t.Fatalf("Unexpected length: %d", l)
	}
}

func TestArrayExportProps(t *testing.T) {
	vm := New()
	arr := vm.NewArray()
	err := arr.DefineDataProperty("0", vm.ToValue(true), FLAG_TRUE, FLAG_FALSE, FLAG_TRUE)
	if err != nil {
		t.Fatal(err)
	}
	actual := arr.Export()
	expected := []interface{}{true}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("Expected: %#v, actual: %#v", expected, actual)
	}
}

func TestArrayCanonicalIndex(t *testing.T) {
	const SCRIPT = `
	var a = [];
	a["00"] = 1;
	a["01"] = 2;
	if (a[0] !== undefined) {
		throw new Error("a[0]");
	}
	`

	testScript(SCRIPT, _undefined, t)
}

func BenchmarkArrayGetStr(b *testing.B) {
	b.StopTimer()
	r := New()
	v := &Object{runtime: r}

	a := &arrayObject{
		baseObject: baseObject{
			val:        v,
			extensible: true,
		},
	}
	v.self = a

	a.init()

	v.setOwn(valueInt(0), asciiString("test"), false)
	b.StartTimer()

	for i := 0; i < b.N; i++ {
		a.getStr("0", nil)
	}

}

func BenchmarkArrayGet(b *testing.B) {
	b.StopTimer()
	r := New()
	v := &Object{runtime: r}

	a := &arrayObject{
		baseObject: baseObject{
			val:        v,
			extensible: true,
		},
	}
	v.self = a

	a.init()

	var idx Value = valueInt(0)

	v.setOwn(idx, asciiString("test"), false)

	b.StartTimer()

	for i := 0; i < b.N; i++ {
		v.get(idx, nil)
	}

}

func BenchmarkArrayPut(b *testing.B) {
	b.StopTimer()
	r := New()

	v := &Object{runtime: r}

	a := &arrayObject{
		baseObject: baseObject{
			val:        v,
			extensible: true,
		},
	}

	v.self = a

	a.init()

	var idx Value = valueInt(0)
	var val Value = asciiString("test")

	b.StartTimer()

	for i := 0; i < b.N; i++ {
		v.setOwn(idx, val, false)
	}

}

func BenchmarkArraySetEmpty(b *testing.B) {
	r := New()
	_ = r.Get("Array").(*Object).Get("prototype").String() // materialise Array.prototype
	a := r.NewArray(0, 0)
	values := a.self.(*arrayObject).values
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		values[0] = nil
		a.self.setOwnIdx(0, valueTrue, true)
	}
}

func TestArrayHolesAfterRemovingElements(t *testing.T) {
	const SCRIPT = `
	function check(remove) {
		var a = [1, 2, 3];
		remove(a);
		a[3] = 4;
		assert.sameValue(a.includes(undefined), true, remove + ": includes()");
		assert.sameValue(a.concat().hasOwnProperty(2), false, remove + ": concat()");
		assert.sameValue(a.slice().hasOwnProperty(2), false, remove + ": slice()");
	}
	check(function(a) { a.pop(); });
	check(function(a) { a.length = 1; });
	check(function(a) { a.length = 0; });

	var a = [1, , 3];
	Object.defineProperty(a, 0, {value: 5, writable: true, enumerable: true, configurable: true});
	assert.sameValue(a.includes(undefined), true, "redefined element");

	a = [1, 2];
	Object.defineProperty(a, 0, {get: function() { return 3; }, configurable: true});
	Object.defineProperty(a, 0, {get: function() { return 4; }, configurable: true});
	delete a[0];
	a[0] = 5;
	assert(compareArray(a.slice(), [5, 2]), "redefined accessor");
	`
	testScriptWithTestLib(SCRIPT, _undefined, t)
}

func TestArrayShiftUnshiftCounters(t *testing.T) {
	const SCRIPT = `
	var a = [1, 2, 3];
	Object.setPrototypeOf(a, null);
	Array.prototype.shift.call(a);
	a[3] = 4;
	assert.sameValue(Array.prototype.includes.call(a, undefined), true, "shift");

	a = [1, 2];
	Object.setPrototypeOf(a, null);
	Array.prototype.unshift.call(a, 3);
	assert.sameValue(a[0], 3, "unshift a[0]");
	assert.sameValue(a[1], 1, "unshift a[1]");
	assert.sameValue(a[2], 2, "unshift a[2]");
	assert.sameValue(a.length, 3, "unshift length");
	`
	testScriptWithTestLib(SCRIPT, _undefined, t)
}

func TestArrayLengthChangingOptimizationsWithNonWritableLength(t *testing.T) {
	const SCRIPT = `
	var a = [1, 2, 3];
	Object.defineProperty(a, "length", {writable: false});
	assert.throws(TypeError, function() { a.splice(3, 0, 4, 5); });
	assert.sameValue(a.length, 3, "splice length");
	assert.sameValue(a[0], 1, "splice a[0]");
	assert.sameValue(a[1], 2, "splice a[1]");
	assert.sameValue(a[2], 3, "splice a[2]");
	assert.sameValue(Object.prototype.hasOwnProperty.call(a, 3), false, "splice a[3]");

	a = [1, 2, 3];
	Object.setPrototypeOf(a, null);
	Object.defineProperty(a, "length", {writable: false});
	assert.throws(TypeError, function() { Array.prototype.unshift.call(a, 0); });
	assert.sameValue(a.length, 3, "unshift length");
	assert.sameValue(a[0], 1, "unshift a[0]");
	assert.sameValue(a[1], 2, "unshift a[1]");
	assert.sameValue(a[2], 3, "unshift a[2]");
	assert.sameValue(Object.prototype.hasOwnProperty.call(a, 3), false, "unshift a[3]");

	a = [1, 2, 3];
	Object.setPrototypeOf(a, null);
	Object.defineProperty(a, "length", {writable: false});
	assert.throws(TypeError, function() { Array.prototype.shift.call(a); });
	assert.sameValue(a.length, 3, "shift length");
	assert.sameValue(a[0], 2, "shift a[0]");
	assert.sameValue(a[1], 3, "shift a[1]");
	assert.sameValue(Object.prototype.hasOwnProperty.call(a, 2), false, "shift a[2]");
	`
	testScriptWithTestLib(SCRIPT, _undefined, t)
}
