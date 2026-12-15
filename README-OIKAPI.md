# Oikapi patches on Sobek

This fork of [grafana/sobek](https://github.com/grafana/sobek) exists to carry
safety patches that Oikapi needs before upstream merges them. The default
branch, `oikapi-patches`, is the upstream commit Oikapi pins plus the commits
listed below. Oikapi uses it through a `replace` directive in each `go.mod`
that requires `github.com/grafana/sobek`.

## Patches

| Commit subject | What it does | Upstream PR |
|---|---|---|
| Add Runtime.SetMaxStringLength | Adds a limit, in UTF-16 code units, on strings built by `+`, template literals, `concat`, `padStart`, `padEnd`, `repeat` and `Array.prototype.join`. Over the limit they throw a catchable `RangeError("Invalid string length")`. | [grafana/sobek#181](https://github.com/grafana/sobek/pull/181), [dop251/goja#927](https://github.com/dop251/goja/pull/927) |
| Add benchmarks for the string length limit | Benchmarks for every path that checks the limit. | same as above |
| Skip the string length checks when no limit is set | Computes no lengths when no limit is set. | same as above |
| Check the repeat length without safeMul | The pinned base predates upstream's `safeMul`; `repeat` compares by division instead. Not needed once the base includes dop251/goja commit 30e9368. | none (local to this base) |
| Security: fix integer overflows on 32-bit platforms in TypedArray and DataView constructors | Refuses a TypedArray or DataView length whose byte size overflows `int` (GHSA-99v7-w4pm-qq65). Adapted to a base without `safeMul`. Defense in depth: Oikapi's release builds are 64-bit, where the check is a no-op. | upstream goja d061563; drop when Sobek merges it |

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
