# **Near SDK GO**

[![Telegram](https://img.shields.io/badge/Telegram-join%20chat-blue.svg)](https://t.me/go_near_sdk)  
[![Pkg Go Dev](https://img.shields.io/badge/Pkg%20Go%20Dev-view%20docs-blue.svg)](https://pkg.go.dev/github.com/vlmoon99/near-sdk-go)  

**Near SDK GO** is a library designed for smart contract development on the Near Blockchain. This SDK provides the necessary tools for creating, deploying, and testing smart contracts written in Go for the Near Blockchain.

To simplify development on NEAR using Go, you can use the [NEAR Go CLI](https://github.com/vlmoon99/near-cli-go), which streamlines common tasks such as building, deploying, and interacting with smart contracts.

---

## 🚨 **Requirements** 🚨  

The Quick Start below is verified with these versions. Use the pinned versions, not whatever is newest: newer releases of TinyGo and Binaryen currently produce contracts that the NEAR runtime rejects.

| Tool | Version | Notes |
| --- | --- | --- |
| [Go](https://go.dev/doc/install) | **1.25.4** | Version declared in `go.mod` and used in CI. |
| [TinyGo](https://tinygo.org/getting-started/install/) | **0.39.0** | Use the TinyGo bundled with the `near-go` CLI. The stock TinyGo 0.39.0 release fails on this SDK's `//go:wasmimport` method signatures (`unsupported parameter type ... SystemNear`). |
| [Binaryen](https://github.com/WebAssembly/binaryen/releases/tag/version_119) (`wasm-opt`) | **119** | TinyGo invokes `wasm-opt` for the `wasm-unknown` target. Newer Binaryen (verified with 134) builds a module that testnet rejects with `CompilationError(PrepareError(Deserialization))`. |
| [near-cli-rs](https://github.com/near/near-cli-rs) (`near`) | **0.31.1** | Creates the testnet account, deploys the contract and calls methods. |
| [near-go](https://github.com/vlmoon99/near-cli-go) | **v0.1.1** (release `v2.0.0.0`) | Scaffolds the project and runs the bundled TinyGo. |

For more information about the compatibility between Go and TinyGo, see the [Go Compatibility Matrix](https://tinygo.org/docs/reference/go-compat-matrix/) and [Go Language Features Support](https://tinygo.org/docs/reference/lang-support/).

Please note that smart contracts run in an isolated environment without access to sockets, files, or other APIs. Therefore, you must test them separately in the Near Blockchain environment before deploying them to production.

---

## **Quick Start**

Run these commands from an empty directory. Steps 5–7 are the CLI path; the manual TinyGo build is shown in step 6 for reference.

### **1. Install Go 1.25.4**

Install Go from the [official download page](https://go.dev/dl/) and verify:

```bash
go version
# go version go1.25.4 darwin/arm64 (or your platform)
```

### **2. Install the near-go CLI (bundles TinyGo 0.39.0)**

```bash
curl -LO https://github.com/vlmoon99/near-cli-go/releases/download/v2.0.0.0/install.sh && bash install.sh && rm install.sh
export PATH="$HOME/bin:$PATH"
near-go --version
# near-go version v0.1.1
```

The first `near-go` run extracts its bundled TinyGo to `~/.near-go/tinygo`.

### **3. Install Binaryen 119**

TinyGo needs `wasm-opt` on `PATH`. Pin Binaryen to version 119 (see Requirements above):

```bash
# macOS (Apple silicon)
curl -LO https://github.com/WebAssembly/binaryen/releases/download/version_119/binaryen-version_119-arm64-macos.tar.gz
tar -xzf binaryen-version_119-arm64-macos.tar.gz
export PATH="$PWD/binaryen-version_119/bin:$PATH"
wasm-opt --version
# wasm-opt version 119 (version_119)

# Linux x86_64:
# curl -LO https://github.com/WebAssembly/binaryen/releases/download/version_119/binaryen-version_119-x86_64-linux.tar.gz
# tar -xzf binaryen-version_119-x86_64-linux.tar.gz
# export PATH="$PWD/binaryen-version_119/bin:$PATH"
```

Alternatively, point TinyGo at a specific binary with `export WASMOPT=/path/to/wasm-opt`.

### **4. Install near-cli-rs**

```bash
curl --proto '=https' --tlsv1.2 -LsSf https://github.com/near/near-cli-rs/releases/download/v0.31.1/near-cli-rs-installer.sh | sh
near --version
# near-cli-rs 0.31.1
```

### **5. Create a contract**

```bash
near-go create -p "hello" -m "github.com/example/hello" -t "smart-contract-empty"
```

This creates `hello/contract/` with `main.go`, `go.mod` and `go.sum`. The generated `main.go` carries `@contract:*` annotations that the build step turns into exported methods.

### **6. Build with TinyGo**

```bash
cd hello/contract
near-go build
```

`near-go build` generates the export glue (`generated_build.go`) and compiles it with the bundled TinyGo. A successful build prints `✅ Build completed successfully: main.wasm`.

To run the TinyGo command yourself without the `near-go build` wrapper:

```bash
near-go build --keep-generated
~/.near-go/tinygo/bin/tinygo build -size short -no-debug -o main.wasm -target wasm-unknown generated_build.go
```

Both paths produce a byte-identical `main.wasm` for the same source.

### **7. Run tests**

```bash
# Tests in the current package
near-go test package

# Tests for the whole project
near-go test project
```

The SDK ships mocks in `system/system_mock.go`; see `examples/greeting/contract/main_test.go` for a complete example.

### **8. Create a testnet account**

Choose a unique account ID (only lowercase letters, digits, `-` and `_` are allowed):

```bash
near account create-account sponsor-by-faucet-service myaccount.testnet autogenerate-new-keypair save-to-legacy-keychain network-config testnet create
```

The faucet funds the new account and near-cli-rs saves the key under `~/.near-credentials/testnet/`.

### **9. Deploy the contract**

Exported method names are the snake_case form of your Go methods (`InitContract` → `init_contract`, `WriteData` → `write_data`). Deploy and call the init method in one transaction:

```bash
near contract deploy myaccount.testnet use-file ./main.wasm with-init-call init_contract json-args '{}' prepaid-gas '100 Tgas' attached-deposit '0 NEAR' network-config testnet sign-with-legacy-keychain send
```

A successful deploy prints `Contract code has been successfully deployed.` and `The "init_contract" call ... succeeded.`

### **10. Call a method**

Write to contract state:

```bash
near contract call-function as-transaction myaccount.testnet write_data json-args '{"key":"greeting","data":"hello world"}' prepaid-gas '100 Tgas' attached-deposit '0 NEAR' sign-as myaccount.testnet network-config testnet sign-with-legacy-keychain send
```

Read it back:

```bash
near contract call-function as-read-only myaccount.testnet read_data json-args '{"key":"greeting"}' network-config testnet now
# Function execution return value (printed to stdout):
# "hello world"
```

### **11. Manage keys and accounts**

- [NEAR Accounts](https://docs.near.org/protocol/account-model)
- [NEAR Access Keys](https://docs.near.org/protocol/access-keys)
- [near-cli-rs account commands](https://github.com/near/near-cli-rs/blob/main/docs/README.en.md)

### Troubleshooting

- **`near-go account`, `near-go deploy` or `near-go call` fails with `fork/exec /tmp/near: no such file or directory`.** The current CLI looks for the bundled `near` binary in the temporary directory but extracts it to `~/.near-go/near`. Use the `near` commands above, or copy the bundled binary where the CLI expects it: `cp ~/.near-go/near "${TMPDIR:-/tmp}/near"`. (Verified.)
- **TinyGo fails with `unsupported parameter type ... SystemNear`.** You are using a stock TinyGo release instead of the TinyGo bundled with `near-go`. Use `near-go build`, or `~/.near-go/tinygo/bin/tinygo`.
- **Deploy fails with `CompilationError(PrepareError(Deserialization))`.** You built with a newer Binaryen. Rebuild with Binaryen 119 (`WASMOPT=/path/to/wasm-opt`).

---

## **Managing in Production**

Before deploying to production, review the following resources to ensure your understanding of the NEAR ecosystem:

1. [NEAR Accounts](https://docs.near.org/protocol/account-model)
2. [NEAR Access Keys](https://docs.near.org/protocol/access-keys)
3. [NEAR Storage](https://docs.near.org/protocol/storage/storage-staking)
4. [Integration Tests on Rust](https://github.com/near/near-workspaces-rs)
5. [Integration Tests on JS](https://github.com/near/near-workspaces-js)
6. [Build Your Own Indexer on Rust](https://github.com/near/near-lake-framework-rs)
7. [Build Your Own Indexer on JS](https://github.com/near/near-lake-framework-js)
8. [Build Your Web3 Client (Frontend)](https://github.com/near/wallet-selector)
9. [Near API JS](https://github.com/near/near-api-js)

---

## **Documentation**

For detailed documentation, refer to the `doc` folder. It contains all the essential information required for building smart contracts using Go.

If you're a beginner, it's highly recommended to start with the tutorials on the [Official NEAR Docs](https://docs.near.org), which guide you through step-by-step lessons. These lessons cover:

1. [What is NEAR?](https://docs.near.org/protocol/basics)  
2. [NEAR Accounts](https://docs.near.org/protocol/account-model)  
3. [Transactions](https://docs.near.org/protocol/transactions)  
4. [What is a Smart Contract?](https://docs.near.org/smart-contracts/what-is)  
5. [What are Web3 Apps?](https://docs.near.org/web3-apps/what-is)

---

## **Status Message Tutorial**

For a hands-on experience, go through the [Status_Message_Tutorial](doc/Status_Message_Tutorial.md). This tutorial will teach you how the NEAR-Go CLI works under the hood. You will learn how to:

- Build Go files into WASM smart contracts  
- Sign and send transactions  
- Deploy code to the blockchain

This will give you a deeper understanding of the full development and deployment process on NEAR using Go.
