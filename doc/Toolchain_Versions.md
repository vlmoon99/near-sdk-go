# Supported toolchain versions

The supported Go and TinyGo versions live in exactly one file: [`.tool-versions`](../.tool-versions).

| Tool | Version |
|---|---|
| Go | 1.25.4 |
| TinyGo | 0.39.0 |

`go.mod`, the README, this tutorial and CI all match or read that file.
[`scripts/check-toolchain-versions.sh`](../scripts/check-toolchain-versions.sh) runs in CI and fails on drift.

## Why these versions

The existing build is the contract: `tinygo test ./...` plus the `examples/integration_tests` wasm build.
Both commands are run twice in the current CI because TinyGo's cache is cold on the first invocation; the first attempt can fail with

```
//go:wasmimport env ...: unsupported parameter type ...SystemNear
```

and the second attempt passes. The results below were measured on darwin/arm64 with that two-attempt shape.

| Go | TinyGo | Result |
|---|---|---|
| 1.23.7 | 0.36.0 | pass (the old README pair) |
| 1.25.4 | 0.39.0 | pass (selected) |
| 1.25.14 | 0.39.0 | pass |
| 1.25.4 | 0.40.1 | pass on the second attempt |
| 1.25.4 | 0.41.1 | pass only on the third attempt |
| 1.25.4 | 0.42.0 | fail |
| 1.25.4 | 0.43.0 | fail |
| 1.25.4 | 0.44.0 | fail |
| 1.26.0 | 0.45.0 | fail |
| 1.27.4 | 0.45.0 | fail |

TinyGo 0.42 and newer reject the `//go:wasmimport` method receivers used in `system/system_near.go`, so the
build cannot move past 0.41 without a code change. 0.40.1 and 0.41.1 pass only after extra warm-up attempts,
which does not fit the existing two-attempt CI. 0.39.0 is therefore the newest TinyGo release that passes
the build as it is configured today. Go stays at 1.25.4 to match `go.mod` and the existing CI pin; newer
1.25 patches were also tested and pass.

`near-cli-go` already bundles TinyGo 0.39.0 in `setup.sh`, so it needs no change.

## Updating the pin

1. Change the version in `.tool-versions`.
2. Update the `go` directives and the docs to match.
3. Run `scripts/check-toolchain-versions.sh`.
4. Run the CI-shaped double `tinygo test ./...` and the integration build before opening a PR.
