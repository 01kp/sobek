# Oikapi patches on Sobek

This fork of [grafana/sobek](https://github.com/grafana/sobek) exists to carry
safety patches that Oikapi needs before upstream merges them. The default
branch, `oikapi-patches`, is the upstream commit Oikapi pins plus the commits
listed below. Patches for a release line that is not merged yet are on their own
branch, cut from the commit that Oikapi pins; move `oikapi-patches` forward to it
when the line lands. Oikapi uses it through a `replace` directive in each `go.mod`
that requires `github.com/grafana/sobek`.

## Patches

| Commit subject | What it does | Upstream PR |
|---|---|---|
| Add Runtime.SetMaxStringLength | Adds a limit, in UTF-16 code units, on strings built by `+`, template literals, `concat`, `padStart`, `padEnd`, `repeat` and `Array.prototype.join`. Over the limit they throw a catchable `RangeError("Invalid string length")`. | [grafana/sobek#181](https://github.com/grafana/sobek/pull/181), [dop251/goja#927](https://github.com/dop251/goja/pull/927) |
| Add benchmarks for the string length limit | Benchmarks for every path that checks the limit. | same as above |
| Skip the string length checks when no limit is set | Computes no lengths when no limit is set. | same as above |
| Check the repeat length without safeMul | The pinned base predates upstream's `safeMul`; `repeat` compares by division instead. Not needed once the base includes dop251/goja commit 30e9368. | none (local to this base) |
| Security: fix integer overflows on 32-bit platforms in TypedArray and DataView constructors | Refuses a TypedArray or DataView length whose byte size overflows `int` (GHSA-99v7-w4pm-qq65). Adapted to a base without `safeMul`. Defense in depth: Oikapi's release builds are 64-bit, where the check is a no-op. | upstream goja d061563; drop when Sobek merges it |
| Fix stack overflow when exporting a Map or Set that contains itself | A script that left such a value in a record ended the process. | goja aed438a; on Sobek main (19f30c6) |
| Limit nesting depth in the parser | Past 10000 nested productions a script is a `SyntaxError`, not a fatal stack overflow. | goja, on Sobek main (1e64d88) |
| Fix panic on \u{10FFFF} escapes in string literals | | goja, on Sobek main (a8e31f0) |
| Handle nil FunctionCall.Arguments values and made sure FunctionCall.This is never nil. | `promise.finally(Array.prototype.findLast)` panicked. | goja, on Sobek main (a537e0c) |
| Fixed Date.parse() reading an out-of-range day or month as a second year | `new Date("2021-05-00")` was a day in the year 2000. It is an Invalid Date now. | goja 82c6299 |
| Keep TypedArray.prototype.copyWithin within the view (#928) | It wrote past the end of the view, into the rest of the buffer. Two commits; the second drops a test that the base cannot run. | goja 9cb56fa |
| Fixed the handling of numbers overflowing int64 in FToBaseStr. | `toString(radix)` of 2 ** 63 and more gave a wrong number on arm64. Also keeps the sign of numbers between -1 and 0. | goja 9812e76 |
| Fixed conversion of out-of-bounds values to int8, uint8 and int16. | `1e20 \| 0` and typed arrays gave 0. Also carries `floatToUint32` of ec3ad0e. | goja 5d2a79e |
| Fixed panics and lost values when defining properties of wrapped Go values without a value (#953) | `Object.seal(record)` panicked; `Object.defineProperty` without a value cleared an element of a Go slice. | goja 5aa2672 |
| Fix panics in array built-ins when a script changes the array during the call | The part of goja 91b1f96 that a script reaches on this base. | part of goja 91b1f96 |
| Fixed stack corruption when assigning to the name of a function expression | The value stayed on the stack, and a later `catch` or argument read it. | goja cec5b1a |
| Fixed stack corruption when an optional chain containing a call short-circuits | `f("a", x?.m(...args))` with no `x` called the wrong value. | goja 713fcc0 |
| Fixed dead code compilation corrupting live bytecode and scopes | A `continue` or `break` in an `if (false)` block after a declaration was refused as a compiler bug, or changed the code around it. | goja d497397 |
| Fixed panic on syntax errors in functions in dead code | Repairs the commit before it. | goja 20ff6a5 |
| Count chains of operators and members in the nesting depth of the parser | `1+1+1...` and `a.a.a...` nest to the left without an open production, so the limit above did not see them. The compiler recursed over the tree and ended the process. | none yet; Sobek main and goja master have the fault |
| Limit the nesting depth of groups in the regexp transformer | `new RegExp("(".repeat(8e6))` ended the process. | none: later versions of goja and Sobek have no such transformer |
| Limit the size of a BigInt that a script can make | 1048576 bits. Includes goja 82fa4bf and the shift part of bae9ed6. | none yet; upstream limits only shifts, to 1 << 30 bits |
| Stop endless native recursion before it overflows the goroutine stack | `function* g() { yield* g(); }` and a Proxy in its own prototype chain ended the process. | none yet; goja master has the fault (checked at 7afbd42) |
| Limit the errors of the parser and the arrow function lists that it reads twice | 9000 labels `a:` gave 40 million errors and 4 GB. The parser adds one error for a repeated label and stops after 100 errors. `async (a = async (a = ...) => 1) => 1` doubled the work with each level; past 6 levels it is a `SyntaxError`. | none yet |
| Limit the depth and the empty elements of an export, and chains of bound functions | `Export()` of a list of 3.5 million linked objects, a call of a long chain of bound functions, and an array with a length of 4e9 and no elements ended the process. | none yet |
| Fixed comparison of wrapped Go maps (#956) | `record.m == record.m` was false, and `indexOf` did not find a Go map in a list: each read made a new wrapper, and wrappers were compared by address. | goja 44ff372 |
| Fixed wrong element counters after removing or redefining array elements | After `pop()` or a shorter `length`, an array with a hole was read as one without: `includes(undefined)` was false, and `slice()` and `concat()` filled the hole. Also carries the null prototype check of a7bf126 (`Array.prototype.shift.call` on an array without a prototype ended in a nil pointer) and b1432c7 (shortening a sparse array removed a non-configurable element at the new length). | goja 6c3551f, parts of a7bf126, b1432c7 |

"Move the export cycle test to the sobek package" belongs to the first of these.

### Commits of goja that are left out

`scripts/sobek-goja-watch.sh` in Oikapi flags these commits. Oikapi does not need
them on this base:

| goja commit | Why not |
|---|---|
| 74ab65d order of `index` and `input` | Order of two keys. No panic, no wrong value. |
| 9bf72d1 nil values in array methods, DynamicArray | Oikapi makes no `DynamicArray` and no Go accessor that returns nil. |
| 512cc95, 6179531, 21bca2d `ExportTo` and typed Go functions | No script value reaches `ExportTo`: only the type checker calls it, on its own results. The typed Go functions of the sandbox take only strings and integers. |
| 1f8cfe3 wrapped Go arrays | No Go array reaches a script. |
| 15751fc regexp2 2.19.0 | Oikapi refuses every pattern that needs regexp2. The overflow was in the transformer, which has its own limit now. |
| 86f0890 `Function` constructor | The sandbox removes `Function` and every path to it. |

## Rules

- Drop a patch once upstream merges it. Rebase `oikapi-patches` onto the
  upstream commit that contains it, remove the patch, and update this table.
- Keep each patch small and upstreamable. Every patch has an upstream PR, or
  says why it has none.
- Oikapi's weekly `sobek-fork-rebase` workflow rebases this branch onto
  upstream `main` and runs `go test ./...`. It never force-pushes. It pushes
  the result to a `rebase/<date>` branch for a person to review and move
  `oikapi-patches` to. On a conflict or a failure it files one issue labeled
  `dependencies` in the Oikapi repository.
- After moving `oikapi-patches`, update the `replace` pseudo-version in
  Oikapi's `go.mod` files. The fork and its policy are documented in Oikapi's
  `docs/DEPENDENCIES.md`.
