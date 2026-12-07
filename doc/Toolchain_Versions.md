# Supported toolchain versions

The supported Go and TinyGo versions live in exactly one file: [`.tool-versions`](../.tool-versions).

| Tool | Version |
|---|---|
| Go | 1.27.4 |
| TinyGo | 0.45.0 |

`go.mod`, the README, this tutorial and CI all match or read that file.
[`scripts/check-toolchain-versions.sh`](../scripts/check-toolchain-versions.sh) runs in CI and fails on drift.

## Why these versions

They are the newest stable releases that build the SDK as it is today.

Earlier the SDK declared the NEAR host functions as methods on `SystemNear`:

```go
//go:wasmimport env read_register
func (SystemNear) ReadRegister(registerId, ptr uint64)
```

TinyGo 0.40+ rejects a method receiver on `//go:wasmimport`, so those releases failed on a cold cache
with `unsupported parameter type ...SystemNear`. The fix in `system/system_near.go` (COM-27) moved the
imports to package-level bindings and kept the methods as thin wrappers:

```go
//go:wasmimport env read_register
func nearReadRegister(registerId, ptr uint64)

func (SystemNear) ReadRegister(registerId, ptr uint64) { nearReadRegister(registerId, ptr) }
```

After that fix, the newest toolchains pass a cold, single-attempt `tinygo test ./...` and the
`examples/integration_tests` wasm build.

## Versions tried

Before the package-level binding fix, on darwin/arm64, with the old double-run CI:

| Go | TinyGo | Result |
|---|---|---|
| 1.23.7 | 0.36.0 | pass (the old README pair) |
| 1.25.4 | 0.39.0 | pass on the second attempt |
| 1.25.14 | 0.39.0 | pass on the second attempt |
| 1.25.4 | 0.40.1 | pass on the second attempt |
| 1.25.4 | 0.41.1 | pass only on the third attempt |
| 1.25.4 | 0.42.0 | fail |
| 1.25.4 | 0.43.0 | fail |
| 1.25.4 | 0.44.0 | fail |
| 1.26.0 | 0.45.0 | fail |
| 1.27.4 | 0.45.0 | fail |

After the fix, with the current single-run CI:

| Go | TinyGo | Result |
|---|---|---|
| 1.27.4 | 0.45.0 | pass on the first attempt (selected) |

## Updating the pin

1. Change the version in `.tool-versions`.
2. Update the `go` directives and the docs to match.
3. Run `scripts/check-toolchain-versions.sh`.
4. Run `tinygo test ./...` and the integration build from a cold TinyGo cache before opening a PR.
