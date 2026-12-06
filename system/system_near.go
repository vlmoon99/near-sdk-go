//go:build !staticcheck
// +build !staticcheck

package system

// This is the SystemNear class. It contains no internal structures or data.
// All storage and registers are provided by the NEAR Blockchain environment in the WASM runtime.
type SystemNear struct{}

//go:wasmimport env read_register
func nearReadRegister(registerId uint64, ptr uint64)

// ReadRegister provides read register functionality.
//
// registerId is the ID of the register from which we want to read the data.
//
// ptr is a pointer to the buffer where this function will write the data from the register.
func (SystemNear) ReadRegister(registerId uint64, ptr uint64) {
	nearReadRegister(registerId, ptr)
}

//go:wasmimport env register_len
func nearRegisterLen(registerId uint64) uint64

// RegisterLen provides register length retrieval functionality.
//
// registerId is the ID of the register whose length we want to obtain.
func (SystemNear) RegisterLen(registerId uint64) uint64 {
	return nearRegisterLen(registerId)
}

//go:wasmimport env write_register
func nearWriteRegister(registerId uint64, dataLen uint64, dataPtr uint64)

// WriteRegister is a function that provides write register functionality.
//
// registerId is the ID of the register where we want to write the data.
//
// dataLen is the length of the data to be written.
//
// dataPtr is a pointer to the buffer containing the data to be written.
func (SystemNear) WriteRegister(registerId uint64, dataLen uint64, dataPtr uint64) {
	nearWriteRegister(registerId, dataLen, dataPtr)
}

//go:wasmimport env storage_write
func nearStorageWrite(keyLen uint64, keyPtr uint64, valueLen uint64, valuePtr uint64, registerId uint64) uint64

// StorageWrite writes a key-value pair into storage.
// If a key-value pair with the same key already exists, it returns 1; otherwise, it returns 0.
// Storage functions are typically used to upgrade or migrate the contract state.
//
// keyLen is the length of the key.
//
// keyPtr is a pointer to the key.
//
// valueLen is the length of the value.
//
// valuePtr is a pointer to the value.
//
// registerId is the ID of the register where the operation result is stored.
func (SystemNear) StorageWrite(keyLen uint64, keyPtr uint64, valueLen uint64, valuePtr uint64, registerId uint64) uint64 {
	return nearStorageWrite(keyLen, keyPtr, valueLen, valuePtr, registerId)
}

//go:wasmimport env storage_read
func nearStorageRead(keyLen uint64, keyPtr uint64, registerId uint64) uint64

// StorageRead reads the value stored under the given key.
// Storage functions are typically used to upgrade or migrate the contract state.
//
// keyLen is the length of the key.
//
// keyPtr is a pointer to the key.
//
// registerId is the ID of the register where the retrieved value is stored.
func (SystemNear) StorageRead(keyLen uint64, keyPtr uint64, registerId uint64) uint64 {
	return nearStorageRead(keyLen, keyPtr, registerId)
}

//go:wasmimport env storage_remove
func nearStorageRemove(keyLen uint64, keyPtr uint64, registerId uint64) uint64

// StorageRemove removes the value stored under the given key.
// If the key-value pair existed, it returns 1; otherwise, it returns 0.
// Storage functions are typically used to upgrade or migrate the contract state.
//
// keyLen is the length of the key.
//
// keyPtr is a pointer to the key.
//
// registerId is the ID of the register where the operation result is stored.
func (SystemNear) StorageRemove(keyLen uint64, keyPtr uint64, registerId uint64) uint64 {
	return nearStorageRemove(keyLen, keyPtr, registerId)
}

//go:wasmimport env storage_has_key
func nearStorageHasKey(keyLen uint64, keyPtr uint64) uint64

// StorageHasKey checks if a key-value pair exists in the storage.
// Storage functions are typically used to upgrade or migrate the contract state.
//
// keyLen is the length of the key.
//
// keyPtr is a pointer to the key.
func (SystemNear) StorageHasKey(keyLen uint64, keyPtr uint64) uint64 {
	return nearStorageHasKey(keyLen, keyPtr)
}

//go:wasmimport env current_account_id
func nearCurrentAccountId(registerId uint64)

// CurrentAccountId retrieves the ID of the account that owns the current contract.
//
// registerId is the ID of the register where the current account ID will be written.
//
// For the standard implementation, it is set to `const AtomicOpRegister uint64 = math.MaxUint64 - 2`.
func (SystemNear) CurrentAccountId(registerId uint64) {
	nearCurrentAccountId(registerId)
}

//go:wasmimport env signer_account_id
func nearSignerAccountId(registerId uint64)

// SignerAccountId retrieves the ID of the account that signed the original transaction
// or issued the initial cross-contract call.
//
// registerId is the ID of the register where the signer account ID will be written.
//
// For the standard implementation, it is set to `const AtomicOpRegister uint64 = math.MaxUint64 - 2`.
func (SystemNear) SignerAccountId(registerId uint64) {
	nearSignerAccountId(registerId)
}

//go:wasmimport env signer_account_pk
func nearSignerAccountPk(registerId uint64)

// SignerAccountPk retrieves the public key of the account that performed the signing.
//
// registerId is the ID of the register where the signer account public key will be written.
//
// For the standard implementation, it is set to `const AtomicOpRegister uint64 = math.MaxUint64 - 2`.
func (SystemNear) SignerAccountPk(registerId uint64) {
	nearSignerAccountPk(registerId)
}

//go:wasmimport env predecessor_account_id
func nearPredecessorAccountId(registerId uint64)

// PredecessorAccountId retrieves the ID of the account that was the previous contract
// in the chain of cross-contract calls.
// If this is the first contract, it is equal to `signer_account_id`.
//
// registerId is the ID of the register where the predecessor account ID will be written.
//
// For the standard implementation, it is set to `const AtomicOpRegister uint64 = math.MaxUint64 - 2`.
func (SystemNear) PredecessorAccountId(registerId uint64) {
	nearPredecessorAccountId(registerId)
}

//go:wasmimport env input
func nearInput(registerId uint64)

// Input retrieves the smart contract function input for the contract call, serialized as bytes.
//
// registerId is the ID of the register where the smart contract input will be written.
// For the standard implementation, it is set to `const AtomicOpRegister uint64 = math.MaxUint64 - 2`.
func (SystemNear) Input(registerId uint64) {
	nearInput(registerId)
}

//go:wasmimport env block_index
func nearBlockIndex() uint64

// BlockIndex retrieves the current block index (aka height of the current block)
func (SystemNear) BlockIndex() uint64 {
	return nearBlockIndex()
}

//go:wasmimport env block_timestamp
func nearBlockTimestamp() uint64

// BlockTimestamp retrieves the current block timestamp, i.e, number of non-leap-nanoseconds since January 1, 1970 0:00:00 UTC.
func (SystemNear) BlockTimestamp() uint64 {
	return nearBlockTimestamp()
}

//go:wasmimport env epoch_height
func nearEpochHeight() uint64

// EpochHeight retrieves the current epoch height
func (SystemNear) EpochHeight() uint64 {
	return nearEpochHeight()
}

//go:wasmimport env storage_usage
func nearStorageUsage() uint64

// StorageUsage retrieves the current total storage usage of this smart contract that this account would be paying for.
func (SystemNear) StorageUsage() uint64 {
	return nearStorageUsage()
}

//go:wasmimport env account_balance
func nearAccountBalance(balancePtr uint64)

// AccountBalance retrieves the balance attached to the given account. This includes the attached_deposit that was
// attached to the transaction.
//
// balancePtr is a pointer to the buffer containing the data to be written.
func (SystemNear) AccountBalance(balancePtr uint64) {
	nearAccountBalance(balancePtr)
}

//go:wasmimport env account_locked_balance
func nearAccountLockedBalance(balancePtr uint64)

// AccountLockedBalance retrieves the balance that was attached to the call that will be immediately deposited before the
// contract execution starts.
//
// balancePtr is a pointer to the buffer containing the data to be written.
func (SystemNear) AccountLockedBalance(balancePtr uint64) {
	nearAccountLockedBalance(balancePtr)
}

//go:wasmimport env attached_deposit
func nearAttachedDeposit(balancePtr uint64)

// AttachedDeposit retrieves the balance locked for potential validator staking.
//
// balancePtr is a pointer to the buffer containing the data to be written.
func (SystemNear) AttachedDeposit(balancePtr uint64) {
	nearAttachedDeposit(balancePtr)
}

//go:wasmimport env prepaid_gas
func nearPrepaidGas() uint64

// PrepaidGas retrieves the amount of gas attached to the call that can be used to pay for the gas fees.
func (SystemNear) PrepaidGas() uint64 {
	return nearPrepaidGas()
}

//go:wasmimport env used_gas
func nearUsedGas() uint64

// PrepaidGas retrieves the gas that was already burnt during the contract execution (cannot exceed `prepaid_gas`).
func (SystemNear) UsedGas() uint64 {
	return nearUsedGas()
}

//go:wasmimport env random_seed
func nearRandomSeed(registerId uint64)

// RandomSeed returns the random seed from the current block. This 32 byte hash is based on the VRF value from
// the block. This value is not modified in any way each time this function is called within the
// same method/block.
func (SystemNear) RandomSeed(registerId uint64) {
	nearRandomSeed(registerId)
}

//go:wasmimport env sha256
func nearSha256(valueLen uint64, valuePtr uint64, registerId uint64)

// Sha256 computes the SHA-256 hash of a sequence of bytes.
//
// valueLen is the length of the input data to be hashed.
//
// valuePtr is a pointer to the input data.
//
// registerId is the ID of the register where the hash result will be written.
//
// For the standard implementation, it is set to `const AtomicOpRegister uint64 = math.MaxUint64 - 2`.
func (SystemNear) Sha256(valueLen uint64, valuePtr uint64, registerId uint64) {
	nearSha256(valueLen, valuePtr, registerId)
}

//go:wasmimport env keccak256
func nearKeccak256(valueLen uint64, valuePtr uint64, registerId uint64)

// Keccak256 computes the Keccak-256 hash of a sequence of bytes.
//
// valueLen is the length of the input data to be hashed.
//
// valuePtr is a pointer to the input data.
//
// registerId is the ID of the register where the hash result will be written.
//
// For the standard implementation, it is set to `const AtomicOpRegister uint64 = math.MaxUint64 - 2`.
func (SystemNear) Keccak256(valueLen uint64, valuePtr uint64, registerId uint64) {
	nearKeccak256(valueLen, valuePtr, registerId)
}

//go:wasmimport env keccak512
func nearKeccak512(valueLen uint64, valuePtr uint64, registerId uint64)

// Keccak512 computes the Keccak-512 hash of a sequence of bytes.
//
// valueLen is the length of the input data to be hashed.
//
// valuePtr is a pointer to the input data.
//
// registerId is the ID of the register where the hash result will be written.
//
// For the standard implementation, it is set to `const AtomicOpRegister uint64 = math.MaxUint64 - 2`.
func (SystemNear) Keccak512(valueLen uint64, valuePtr uint64, registerId uint64) {
	nearKeccak512(valueLen, valuePtr, registerId)
}

//go:wasmimport env ripemd160
func nearRipemd160(valueLen uint64, valuePtr uint64, registerId uint64)

// Ripemd160 computes the RIPEMD-160 hash of a sequence of bytes.
//
// This returns a 20-byte hash.
//
// valueLen is the length of the input data to be hashed.
//
// valuePtr is a pointer to the input data.
//
// registerId is the ID of the register where the hash result will be written.
//
// For the standard implementation, it is set to `const AtomicOpRegister uint64 = math.MaxUint64 - 2`.
func (SystemNear) Ripemd160(valueLen uint64, valuePtr uint64, registerId uint64) {
	nearRipemd160(valueLen, valuePtr, registerId)
}

//go:wasmimport env ecrecover
func nearEcrecover(hashLen uint64, hashPtr uint64, sigLen uint64, sigPtr uint64, v uint64, malleabilityFlag uint64, registerId uint64) uint64

// Ecrecover recovers an ECDSA signer address from a 32-byte message hash and a corresponding signature
// along with the `v` recovery byte.
// malleabilityFlag indicates whether the function should check for signature malleability,
// which is generally ideal for transactions.
//
// Returns 64 bytes representing the public key if the recovery was successful.
//
// hashLen is the length of the hash.
//
// hashPtr is a pointer to the hash data.
//
// sigLen is the length of the signature.
//
// sigPtr is a pointer to the signature data.
//
// v is the recovery byte.
//
// registerId is the ID of the register where the recovered public key will be written.
func (SystemNear) Ecrecover(hashLen uint64, hashPtr uint64, sigLen uint64, sigPtr uint64, v uint64, malleabilityFlag uint64, registerId uint64) uint64 {
	return nearEcrecover(hashLen, hashPtr, sigLen, sigPtr, v, malleabilityFlag, registerId)
}

//go:wasmimport env ed25519_verify
func nearEd25519Verify(sigLen uint64, sigPtr uint64, msgLen uint64, msgPtr uint64, pubKeyLen uint64, pubKeyPtr uint64) uint64

// Ed25519Verify verifies the signature of a message using the provided ED25519 public key.
//
// sigLen is the length of the signature.
//
// sigPtr is a pointer to the signature data.
//
// msgLen is the length of the message.
//
// msgPtr is a pointer to the message data.
//
// pubKeyLen is the length of the public key.
//
// pubKeyPtr is a pointer to the public key data.
//
// Returns 1 if the signature is valid, 0 otherwise.
func (SystemNear) Ed25519Verify(sigLen uint64, sigPtr uint64, msgLen uint64, msgPtr uint64, pubKeyLen uint64, pubKeyPtr uint64) uint64 {
	return nearEd25519Verify(sigLen, sigPtr, msgLen, msgPtr, pubKeyLen, pubKeyPtr)
}

//go:wasmimport env alt_bn128_g1_multiexp
func nearAltBn128G1Multiexp(valueLen uint64, valuePtr uint64, registerId uint64)

// AltBn128G1Multiexp computes the multi-exponentiation operation on the `alt_bn128` curve.
// `alt_bn128` is a specific curve from the Barreto-Naehrig (BN) family, particularly
// well-suited for ZK proofs.
// See also: [EIP-196](https://eips.ethereum.org/EIPS/eip-196).
//
// valueLen is the length of the input data.
//
// valuePtr is a pointer to the input data.
//
// registerId is the ID of the register where the result will be written.
func (SystemNear) AltBn128G1Multiexp(valueLen uint64, valuePtr uint64, registerId uint64) {
	nearAltBn128G1Multiexp(valueLen, valuePtr, registerId)
}

//go:wasmimport env alt_bn128_g1_sum
func nearAltBn128G1SumSystem(valueLen uint64, valuePtr uint64, registerId uint64)

// AltBn128G1Sum computes the sum of multiple G1 points on the `alt_bn128` curve.
// `alt_bn128` is a specific curve from the Barreto-Naehrig (BN) family, particularly
// well-suited for ZK proofs.
// See also: [EIP-196](https://eips.ethereum.org/EIPS/eip-196).
//
// valueLen is the length of the input data.
//
// valuePtr is a pointer to the input data.
//
// registerId is the ID of the register where the result will be written.
func (SystemNear) AltBn128G1SumSystem(valueLen uint64, valuePtr uint64, registerId uint64) {
	nearAltBn128G1SumSystem(valueLen, valuePtr, registerId)
}

//go:wasmimport env alt_bn128_pairing_check
func nearAltBn128PairingCheckSystem(valueLen uint64, valuePtr uint64) uint64

// AltBn128PairingCheck performs a pairing check on the `alt_bn128` curve to validate
// cryptographic proofs.
// `alt_bn128` is a specific curve from the Barreto-Naehrig (BN) family, particularly
// well-suited for ZK proofs.
// See also: [EIP-197](https://eips.ethereum.org/EIPS/eip-197).
//
// valueLen is the length of the input data.
//
// valuePtr is a pointer to the input data.
//
// Returns 1 if the pairing check is valid, 0 otherwise.
func (SystemNear) AltBn128PairingCheckSystem(valueLen uint64, valuePtr uint64) uint64 {
	return nearAltBn128PairingCheckSystem(valueLen, valuePtr)
}

//go:wasmimport env validator_stake
func nearValidatorStake(accountIdLen uint64, accountIdPtr uint64, stakePtr uint64)

// ValidatorStake returns the current stake of a given account.
// If the account is not a validator, it returns 0.
//
// accountIdLen is the length of the account ID.
//
// accountIdPtr is a pointer to the account ID string.
//
// stakePtr is a pointer to the register where the stake amount will be written.
func (SystemNear) ValidatorStake(accountIdLen uint64, accountIdPtr uint64, stakePtr uint64) {
	nearValidatorStake(accountIdLen, accountIdPtr, stakePtr)
}

//go:wasmimport env validator_total_stake
func nearValidatorTotalStake(stakePtr uint64)

// ValidatorTotalStake returns the total stake of all validators in the current epoch.
//
// stakePtr is a pointer to the register where the total stake amount will be written.
func (SystemNear) ValidatorTotalStake(stakePtr uint64) {
	nearValidatorTotalStake(stakePtr)
}

//go:wasmimport env value_return
func nearValueReturn(valueLen uint64, valuePtr uint64)

// ValueReturn sets the blob of data as the return value of the contract.
//
// valueLen is the length of the value.
//
// valuePtr is a pointer to the value.
func (SystemNear) ValueReturn(valueLen uint64, valuePtr uint64) {
	nearValueReturn(valueLen, valuePtr)
}

//go:wasmimport env panic_utf8
func nearPanicUtf8(len uint64, ptr uint64)

// PanicUtf8 terminates the execution of the program with a UTF-8 encoded message.
//
// len is the length of the message.
//
// ptr is a pointer to the UTF-8 encoded message.
func (SystemNear) PanicUtf8(len uint64, ptr uint64) {
	nearPanicUtf8(len, ptr)
}

//go:wasmimport env log_utf8
func nearLogUtf8(len uint64, ptr uint64)

// LogUtf8 logs a message encoded in UTF-8.
//
// len is the length of the message.
//
// ptr is a pointer to the UTF-8 encoded message.
func (SystemNear) LogUtf8(len uint64, ptr uint64) {
	nearLogUtf8(len, ptr)
}

//go:wasmimport env log_utf16
func nearLogUtf16(len uint64, ptr uint64)

// LogUtf16 logs a message encoded in UTF-16.
//
// len is the length of the message.
//
// ptr is a pointer to the UTF-16 encoded message.
func (SystemNear) LogUtf16(len uint64, ptr uint64) {
	nearLogUtf16(len, ptr)
}

//go:wasmimport env promise_create
func nearPromiseCreate(accountIdLen uint64, accountIdPtr uint64, functionNameLen uint64, functionNamePtr uint64, argumentsLen uint64, argumentsPtr uint64, amountPtr uint64, gas uint64) uint64

// PromiseCreate creates a promise to execute a method on a specified account with the given arguments,
// attaching the specified amount and gas.
//
// accountIdLen is the length of the target account ID.
//
// accountIdPtr is a pointer to the target account ID.
//
// functionNameLen is the length of the function name to be called.
//
// functionNamePtr is a pointer to the function name.
//
// argumentsLen is the length of the arguments for the function call.
//
// argumentsPtr is a pointer to the arguments.
//
// amountPtr is a pointer to the attached amount (must be a Unit128 value).
//
// gas is the amount of gas allocated for the execution (must be a u64 value).
func (SystemNear) PromiseCreate(accountIdLen uint64, accountIdPtr uint64, functionNameLen uint64, functionNamePtr uint64, argumentsLen uint64, argumentsPtr uint64, amountPtr uint64, gas uint64) uint64 {
	return nearPromiseCreate(accountIdLen, accountIdPtr, functionNameLen, functionNamePtr, argumentsLen, argumentsPtr, amountPtr, gas)
}

//go:wasmimport env promise_then
func nearPromiseThen(promiseIndex uint64, accountIdLen uint64, accountIdPtr uint64, functionNameLen uint64, functionNamePtr uint64, argumentsLen uint64, argumentsPtr uint64, amountPtr uint64, gas uint64) uint64

// PromiseThen attaches a callback that executes after the promise specified by `promiseIndex` completes.
//
// promiseIndex is the index of the promise to attach the callback to.
//
// accountIdLen is the length of the target account ID.
//
// accountIdPtr is a pointer to the target account ID.
//
// functionNameLen is the length of the function name to be called.
//
// functionNamePtr is a pointer to the function name.
//
// argumentsLen is the length of the arguments for the function call.
//
// argumentsPtr is a pointer to the arguments.
//
// amountPtr is a pointer to the attached amount (must be a Unit128 value).
//
// gas is the amount of gas allocated for the execution (must be a u64 value).
func (SystemNear) PromiseThen(promiseIndex uint64, accountIdLen uint64, accountIdPtr uint64, functionNameLen uint64, functionNamePtr uint64, argumentsLen uint64, argumentsPtr uint64, amountPtr uint64, gas uint64) uint64 {
	return nearPromiseThen(promiseIndex, accountIdLen, accountIdPtr, functionNameLen, functionNamePtr, argumentsLen, argumentsPtr, amountPtr, gas)
}

//go:wasmimport env promise_and
func nearPromiseAnd(promiseIdxPtr uint64, promiseIdxCount uint64) uint64

// PromiseAnd creates a new promise that completes when all promises passed as arguments complete.
//
// promiseIdxPtr is a pointer to an array of promise indexes.
//
// promiseIdxCount is the number of promises in the array.
func (SystemNear) PromiseAnd(promiseIdxPtr uint64, promiseIdxCount uint64) uint64 {
	return nearPromiseAnd(promiseIdxPtr, promiseIdxCount)
}

//go:wasmimport env promise_batch_create
func nearPromiseBatchCreate(accountIdLen uint64, accountIdPtr uint64) uint64

// PromiseBatchCreate creates a new batch promise for a specified account.
//
// accountIdLen is the length of the target account ID.
//
// accountIdPtr is a pointer to the target account ID.
//
// Returns the index of the created promise batch.
func (SystemNear) PromiseBatchCreate(accountIdLen uint64, accountIdPtr uint64) uint64 {
	return nearPromiseBatchCreate(accountIdLen, accountIdPtr)
}

//go:wasmimport env promise_batch_then
func nearPromiseBatchThen(promiseIndex uint64, accountIdLen uint64, accountIdPtr uint64) uint64

// PromiseBatchThen creates a "then" callback function that executes after the specified promise completes.
//
// promiseIndex is the index of the existing promise to attach the callback to.
//
// accountIdLen is the length of the target account ID for the callback execution.
//
// accountIdPtr is a pointer to the target account ID for the callback execution.
//
// Returns the index of the created callback promise.
func (SystemNear) PromiseBatchThen(promiseIndex uint64, accountIdLen uint64, accountIdPtr uint64) uint64 {
	return nearPromiseBatchThen(promiseIndex, accountIdLen, accountIdPtr)
}

//go:wasmimport env promise_batch_action_create_account
func nearPromiseBatchActionCreateAccount(promiseIndex uint64)

// PromiseBatchActionCreateAccount represents the action of creating a new account as part of a promise batch.
// This action can be called after a promise batch has already been created with the represented accountId.
//
// promiseIndex is the index of the promise batch to which the account creation action will be attached.
func (SystemNear) PromiseBatchActionCreateAccount(promiseIndex uint64) {
	nearPromiseBatchActionCreateAccount(promiseIndex)
}

//go:wasmimport env promise_batch_action_deploy_contract
func nearPromiseBatchActionDeployContract(promiseIndex uint64, codeLen uint64, codePtr uint64)

// PromiseBatchActionDeployContract represents the action of deploying a contract as part of a promise batch.
// This action can be called after a promise batch has already been created with the represented accountId.
//
// promiseIndex is the index of the promise batch to which the contract deployment action will be attached.
//
// codeLen is the length of the contract code in bytes.
//
// codePtr is a pointer to the contract code to be deployed.
//
// Returns nothing, but performs the contract deployment action as part of the promise batch.
func (SystemNear) PromiseBatchActionDeployContract(promiseIndex uint64, codeLen uint64, codePtr uint64) {
	nearPromiseBatchActionDeployContract(promiseIndex, codeLen, codePtr)
}

//go:wasmimport env promise_batch_action_function_call
func nearPromiseBatchActionFunctionCall(promiseIndex uint64, functionNameLen uint64, functionNamePtr uint64, argumentsLen uint64, argumentsPtr uint64, amountPtr uint64, gas uint64)

// PromiseBatchActionFunctionCall represents the action of invoking a function on a contract as part of a promise batch.
// This action can be called after a promise batch has already been created with the represented accountId.
//
// promiseIndex is the index of the promise batch to which the function call action will be attached.
//
// functionNameLen is the length of the function name.
//
// functionNamePtr is a pointer to the function name.
//
// argumentsLen is the length of the arguments for the function call.
//
// argumentsPtr is a pointer to the arguments to be passed.
//
// amountPtr represents the amount to attach to the call, which should be a Unit128 value.
//
// gas is the amount of gas to attach to the function call, represented as u64.
//
// Returns nothing, but performs the function call action as part of the promise batch.
func (SystemNear) PromiseBatchActionFunctionCall(promiseIndex uint64, functionNameLen uint64, functionNamePtr uint64, argumentsLen uint64, argumentsPtr uint64, amountPtr uint64, gas uint64) {
	nearPromiseBatchActionFunctionCall(promiseIndex, functionNameLen, functionNamePtr, argumentsLen, argumentsPtr, amountPtr, gas)
}

//go:wasmimport env promise_batch_action_function_call_weight
func nearPromiseBatchActionFunctionCallWeight(promise_index uint64, function_name_len uint64, function_name_ptr uint64, arguments_len uint64, arguments_ptr uint64, amount_ptr uint64, gas uint64, weight uint64)

// PromiseBatchActionFunctionCallWeight represents the action of invoking a function on a contract with a specified weight as part of a promise batch.
// This action can be called after a promise batch has already been created with the represented accountId.
//
// promiseIndex is the index of the promise batch to which the function call action will be attached.
//
// functionNameLen is the length of the function name.
//
// functionNamePtr is a pointer to the function name.
//
// argumentsLen is the length of the arguments for the function call.
//
// argumentsPtr is a pointer to the arguments to be passed.
//
// amountPtr represents the amount to attach to the call, which should be a Unit128 value.
//
// gas is the amount of gas to attach to the function call, represented as u64.
//
// weight represents the weight for the function call action.
//
// Returns nothing, but performs the function call action with weight as part of the promise batch.
func (SystemNear) PromiseBatchActionFunctionCallWeight(promise_index uint64, function_name_len uint64, function_name_ptr uint64, arguments_len uint64, arguments_ptr uint64, amount_ptr uint64, gas uint64, weight uint64) {
	nearPromiseBatchActionFunctionCallWeight(promise_index, function_name_len, function_name_ptr, arguments_len, arguments_ptr, amount_ptr, gas, weight)
}

//go:wasmimport env promise_batch_action_transfer
func nearPromiseBatchActionTransfer(promiseIndex uint64, amountPtr uint64)

// PromiseBatchActionTransfer represents the action of transferring tokens as part of a promise batch.
// This action can be called after a promise batch has already been created with the represented accountId.
//
// promiseIndex is the index of the promise batch to which the transfer action will be attached.
//
// amountPtr represents the amount to transfer, which should be a Unit128 value.
//
// Returns nothing, but performs the transfer action as part of the promise batch.
func (SystemNear) PromiseBatchActionTransfer(promiseIndex uint64, amountPtr uint64) {
	nearPromiseBatchActionTransfer(promiseIndex, amountPtr)
}

//go:wasmimport env promise_batch_action_stake
func nearPromiseBatchActionStake(promiseIndex uint64, amountPtr uint64, publicKeyLen uint64, publicKeyPtr uint64)

// PromiseBatchActionStake represents the action of staking tokens as part of a promise batch.
// This action can be called after a promise batch has already been created with the represented accountId.
//
// promiseIndex is the index of the promise batch to which the staking action will be attached.
//
// amountPtr represents the amount to stake, which should be a Unit128 value.
//
// publicKeyLen is the length of the public key to associate with the staking action.
//
// publicKeyPtr is a pointer to the public key to associate with the staking action.
//
// Returns nothing, but performs the staking action as part of the promise batch.
func (SystemNear) PromiseBatchActionStake(promiseIndex uint64, amountPtr uint64, publicKeyLen uint64, publicKeyPtr uint64) {
	nearPromiseBatchActionStake(promiseIndex, amountPtr, publicKeyLen, publicKeyPtr)
}

//go:wasmimport env promise_batch_action_add_key_with_full_access
func nearPromiseBatchActionAddKeyWithFullAccess(promiseIndex uint64, publicKeyLen uint64, publicKeyPtr uint64, nonce uint64)

// PromiseBatchActionAddKeyWithFullAccess represents the action of adding a key with full access as part of a promise batch.
// This action can be called after a promise batch has already been created with the represented accountId.
//
// promiseIndex is the index of the promise batch to which the key addition action will be attached.
//
// publicKeyLen is the length of the public key to associate with the full access key.
//
// publicKeyPtr is a pointer to the public key to associate with the full access key.
//
// nonce is the nonce to associate with the key addition action.
//
// Returns nothing, but performs the key addition with full access as part of the promise batch.
func (SystemNear) PromiseBatchActionAddKeyWithFullAccess(promiseIndex uint64, publicKeyLen uint64, publicKeyPtr uint64, nonce uint64) {
	nearPromiseBatchActionAddKeyWithFullAccess(promiseIndex, publicKeyLen, publicKeyPtr, nonce)
}

//go:wasmimport env promise_batch_action_add_key_with_function_call
func nearPromiseBatchActionAddKeyWithFunctionCall(promiseIndex uint64, publicKeyLen uint64, publicKeyPtr uint64, nonce uint64, allowancePtr uint64, receiverIdLen uint64, receiverIdPtr uint64, functionNamesLen uint64, functionNamesPtr uint64)

// PromiseBatchActionAddKeyWithFunctionCall represents the action of adding a key with function call access as part of a promise batch.
// This action can be called after a promise batch has already been created with the represented accountId.
//
// promiseIndex is the index of the promise batch to which the key addition action will be attached.
//
// publicKeyLen is the length of the public key to associate with the function call access key.
//
// publicKeyPtr is a pointer to the public key to associate with the function call access key.
//
// nonce is the nonce to associate with the key addition action.
//
// allowancePtr represents the allowance for the function call access, which should be a Unit128 value.
//
// receiverIdLen is the length of the receiver account ID for the function call access.
//
// receiverIdPtr is a pointer to the receiver account ID for the function call access.
//
// functionNamesLen is the length of the function names list to associate with the key.
//
// functionNamesPtr is a pointer to the list of function names to associate with the key.
//
// Returns nothing, but performs the key addition with function call access as part of the promise batch.
func (SystemNear) PromiseBatchActionAddKeyWithFunctionCall(promiseIndex uint64, publicKeyLen uint64, publicKeyPtr uint64, nonce uint64, allowancePtr uint64, receiverIdLen uint64, receiverIdPtr uint64, functionNamesLen uint64, functionNamesPtr uint64) {
	nearPromiseBatchActionAddKeyWithFunctionCall(promiseIndex, publicKeyLen, publicKeyPtr, nonce, allowancePtr, receiverIdLen, receiverIdPtr, functionNamesLen, functionNamesPtr)
}

//go:wasmimport env promise_batch_action_delete_key
func nearPromiseBatchActionDeleteKey(promiseIndex uint64, publicKeyLen uint64, publicKeyPtr uint64)

// PromiseBatchActionDeleteKey represents the action of deleting a key as part of a promise batch.
// This action can be called after a promise batch has already been created with the represented accountId.
//
// promiseIndex is the index of the promise batch to which the key deletion action will be attached.
//
// publicKeyLen is the length of the public key to delete.
//
// publicKeyPtr is a pointer to the public key to delete.
//
// Returns nothing, but performs the key deletion as part of the promise batch.
func (SystemNear) PromiseBatchActionDeleteKey(promiseIndex uint64, publicKeyLen uint64, publicKeyPtr uint64) {
	nearPromiseBatchActionDeleteKey(promiseIndex, publicKeyLen, publicKeyPtr)
}

//go:wasmimport env promise_batch_action_delete_account
func nearPromiseBatchActionDeleteAccount(promiseIndex uint64, beneficiaryIdLen uint64, beneficiaryIdPtr uint64)

// PromiseBatchActionDeleteAccount represents the action of deleting an account as part of a promise batch.
// This action can be called after a promise batch has already been created with the represented accountId.
//
// promiseIndex is the index of the promise batch to which the account deletion action will be attached.
//
// beneficiaryIdLen is the length of the beneficiary account ID to receive any remaining balance after deletion.
//
// beneficiaryIdPtr is a pointer to the beneficiary account ID to receive any remaining balance after deletion.
//
// Returns nothing, but performs the account deletion as part of the promise batch.
func (SystemNear) PromiseBatchActionDeleteAccount(promiseIndex uint64, beneficiaryIdLen uint64, beneficiaryIdPtr uint64) {
	nearPromiseBatchActionDeleteAccount(promiseIndex, beneficiaryIdLen, beneficiaryIdPtr)
}

//go:wasmimport env promise_yield_create
func nearPromiseYieldCreate(functionNameLen uint64, functionNamePtr uint64, argumentsLen uint64, argumentsPtr uint64, gas uint64, gasWeight uint64, registerId uint64) uint64

// PromiseYieldCreate creates a promise that will execute a method on the current account with the given arguments.
// It writes a resumption token (data id) to the specified register. The callback method will execute
// after `promise_yield_resume` is called with the data id, or after enough blocks have passed. The timeout
// length is specified by the protocol-level parameter `yield_timeout_length_in_blocks = 200`.
//
// The callback method will execute with a single promise input. The input will either be a payload
// provided by the user when calling `promise_yield_resume`, or a `PromiseError` in case of timeout.
// Resumption tokens are specific to the local account, and `promise_yield_resume` must be called from
// a method of the same contract.
//
// functionNameLen is the length of the function name to execute on the current account.
//
// functionNamePtr is a pointer to the function name to execute on the current account.
//
// argumentsLen is the length of the arguments to pass to the function.
//
// argumentsPtr is a pointer to the arguments to pass to the function.
//
// gas is the amount of gas to attach to the promise creation, specified as `u64`.
//
// gasWeight is the weight of the gas to apply to the promise, specified as `u64`.
//
// registerId is the ID of the register where the resumption token will be written.
//
// Returns the index of the created promise.
func (SystemNear) PromiseYieldCreate(functionNameLen uint64, functionNamePtr uint64, argumentsLen uint64, argumentsPtr uint64, gas uint64, gasWeight uint64, registerId uint64) uint64 {
	return nearPromiseYieldCreate(functionNameLen, functionNamePtr, argumentsLen, argumentsPtr, gas, gasWeight, registerId)
}

//go:wasmimport env promise_yield_resume
func nearPromiseYieldResume(dataIdLen uint64, dataIdPtr uint64, payloadLen uint64, payloadPtr uint64) uint32

// PromiseYieldResume accepts a resumption token `data_id` created by `promise_yield_create` on the local account.
// The `data` is a payload to be passed to the callback method as a promise input. Returns false if
// no promise yield with the specified `data_id` is found. Returns true otherwise, guaranteeing
// that the callback method will be executed with a user-provided payload.
//
// If `promise_yield_resume` is called multiple times with the same `data_id`, it is possible to get
// multiple 'true' results. The payload from the first successful call is passed to the callback.
//
// dataIdLen is the length of the `data_id` (resumption token) to resume.
//
// dataIdPtr is a pointer to the `data_id` (resumption token) to resume.
//
// payloadLen is the length of the payload to pass to the callback method.
//
// payloadPtr is a pointer to the payload to pass to the callback method.
//
// Returns a `uint32`, where '1' indicates success, and '0' indicates failure (if no promise yield is found).
func (SystemNear) PromiseYieldResume(dataIdLen uint64, dataIdPtr uint64, payloadLen uint64, payloadPtr uint64) uint32 {
	return nearPromiseYieldResume(dataIdLen, dataIdPtr, payloadLen, payloadPtr)
}

//go:wasmimport env promise_results_count
func nearPromiseResultsCount() uint64

// PromiseResultsCount returns the number of complete and incomplete callback results from the promises
// that triggered the current callback execution. This function can only be called if the current function
// was invoked by a callback. It helps in checking how many promise results are available for processing.
//
// Returns the count of complete and incomplete callback results.
func (SystemNear) PromiseResultsCount() uint64 {
	return nearPromiseResultsCount()
}

//go:wasmimport env promise_result
func nearPromiseResult(resultIdx uint64, registerId uint64) uint64

// PromiseResult retrieves the execution result of a promise identified by `resultIdx` that caused the
// current callback. It allows access to the outcome of the promise. This function can only be called if the
// current function was invoked by a callback.
//
// resultIdx is the index of the result to retrieve.
//
// registerId is the register where the result will be stored or accessed.
//
// Returns the execution result of the specified promise.
func (SystemNear) PromiseResult(resultIdx uint64, registerId uint64) uint64 {
	return nearPromiseResult(resultIdx, registerId)
}

//go:wasmimport env promise_return
func nearPromiseReturn(promiseId uint64)

// PromiseReturn considers the execution result of the promise specified by `promiseId` as the execution
// result of the current function. This allows the callback to finalize or return the result of a promise as
// the outcome of the function.
//
// promiseId is the index of the promise whose result will be treated as the execution result of this function.
func (SystemNear) PromiseReturn(promiseId uint64) {
	nearPromiseReturn(promiseId)
}
