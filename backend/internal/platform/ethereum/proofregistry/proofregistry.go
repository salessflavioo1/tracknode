// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package proofregistry

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
	_ = time.Tick
	_ = context.Background
)

// ProofRegistryMetaData contains all meta data concerning the ProofRegistry contract.
var ProofRegistryMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"owner_\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"exists\",\"inputs\":[{\"name\":\"hash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"register\",\"inputs\":[{\"name\":\"hash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"registeredAt\",\"inputs\":[{\"name\":\"hash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"ProofRegistered\",\"inputs\":[{\"name\":\"hash\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"registrar\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AlreadyRegistered\",\"inputs\":[{\"name\":\"hash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"EmptyHash\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotOwner\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ZeroOwner\",\"inputs\":[]}]",
	Bin: "0x60a0604052348015600e575f5ffd5b506040516102e13803806102e1833981016040819052602b916061565b6001600160a01b038116605157604051639905827b60e01b815260040160405180910390fd5b6001600160a01b0316608052608c565b5f602082840312156070575f5ffd5b81516001600160a01b03811681146085575f5ffd5b9392505050565b6080516102376100aa5f395f818160b6015261011001526102375ff3fe608060405234801561000f575f5ffd5b506004361061004a575f3560e01c806338a699a41461004e5780633dd8a007146100845780638da5cb5b146100b1578063e1fa8e84146100f0575b5f5ffd5b61006f61005c3660046101ea565b5f90815260208190526040902054151590565b60405190151581526020015b60405180910390f35b6100a36100923660046101ea565b5f9081526020819052604090205490565b60405190815260200161007b565b6100d87f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b03909116815260200161007b565b6101036100fe3660046101ea565b610105565b005b336001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000161461014e576040516330cd747160e01b815260040160405180910390fd5b8061016c57604051631c37cddf60e21b815260040160405180910390fd5b5f818152602081905260409020541561019f57604051633be57b3960e11b81526004810182905260240160405180910390fd5b5f818152602081815260409182902042908190559151918252339183917f6979dae16feac53541a63b91de904f762731ce0f18bdbc8d6a6b7b1a506bed14910160405180910390a350565b5f602082840312156101fa575f5ffd5b503591905056fea264697066735822122025ab4b1290be20760d05504cb64f78745cf6e8a5c09789bd852c42c3d566df8e64736f6c634300081c0033",
}

// ProofRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use ProofRegistryMetaData.ABI instead.
var ProofRegistryABI = ProofRegistryMetaData.ABI

// ProofRegistryBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use ProofRegistryMetaData.Bin instead.
var ProofRegistryBin = ProofRegistryMetaData.Bin

// DeployProofRegistry deploys a new Ethereum contract, binding an instance of ProofRegistry to it.
func DeployProofRegistry(auth *bind.TransactOpts, backend bind.ContractBackend, owner_ common.Address) (common.Address, *types.Transaction, *ProofRegistry, error) {
	parsed, err := ProofRegistryMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(ProofRegistryBin), backend, owner_)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &ProofRegistry{ProofRegistryCaller: ProofRegistryCaller{contract: contract}, ProofRegistryTransactor: ProofRegistryTransactor{contract: contract}, ProofRegistryFilterer: ProofRegistryFilterer{contract: contract}}, nil
}

// ProofRegistry is an auto generated Go binding around an Ethereum contract.
type ProofRegistry struct {
	ProofRegistryCaller     // Read-only binding to the contract
	ProofRegistryTransactor // Write-only binding to the contract
	ProofRegistryFilterer   // Log filterer for contract events
}

// ProofRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type ProofRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ProofRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ProofRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ProofRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ProofRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ProofRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ProofRegistrySession struct {
	Contract     *ProofRegistry    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ProofRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ProofRegistryCallerSession struct {
	Contract *ProofRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// ProofRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ProofRegistryTransactorSession struct {
	Contract     *ProofRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// ProofRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type ProofRegistryRaw struct {
	Contract *ProofRegistry // Generic contract binding to access the raw methods on
}

// ProofRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ProofRegistryCallerRaw struct {
	Contract *ProofRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// ProofRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ProofRegistryTransactorRaw struct {
	Contract *ProofRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewProofRegistry creates a new instance of ProofRegistry, bound to a specific deployed contract.
func NewProofRegistry(address common.Address, backend bind.ContractBackend) (*ProofRegistry, error) {
	contract, err := bindProofRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ProofRegistry{ProofRegistryCaller: ProofRegistryCaller{contract: contract}, ProofRegistryTransactor: ProofRegistryTransactor{contract: contract}, ProofRegistryFilterer: ProofRegistryFilterer{contract: contract}}, nil
}

// NewProofRegistryCaller creates a new read-only instance of ProofRegistry, bound to a specific deployed contract.
func NewProofRegistryCaller(address common.Address, caller bind.ContractCaller) (*ProofRegistryCaller, error) {
	contract, err := bindProofRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ProofRegistryCaller{contract: contract}, nil
}

// NewProofRegistryTransactor creates a new write-only instance of ProofRegistry, bound to a specific deployed contract.
func NewProofRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*ProofRegistryTransactor, error) {
	contract, err := bindProofRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ProofRegistryTransactor{contract: contract}, nil
}

// NewProofRegistryFilterer creates a new log filterer instance of ProofRegistry, bound to a specific deployed contract.
func NewProofRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*ProofRegistryFilterer, error) {
	contract, err := bindProofRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ProofRegistryFilterer{contract: contract}, nil
}

// bindProofRegistry binds a generic wrapper to an already deployed contract.
func bindProofRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ProofRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ProofRegistry *ProofRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ProofRegistry.Contract.ProofRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ProofRegistry *ProofRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ProofRegistry.Contract.ProofRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ProofRegistry *ProofRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ProofRegistry.Contract.ProofRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ProofRegistry *ProofRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ProofRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ProofRegistry *ProofRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ProofRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ProofRegistry *ProofRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ProofRegistry.Contract.contract.Transact(opts, method, params...)
}

// Exists is a free data retrieval call binding the contract method 0x38a699a4.
//
// Solidity: function exists(bytes32 hash) view returns(bool)
func (_ProofRegistry *ProofRegistryCaller) Exists(opts *bind.CallOpts, hash [32]byte) (bool, error) {
	var out []interface{}
	err := _ProofRegistry.contract.Call(opts, &out, "exists", hash)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Exists is a free data retrieval call binding the contract method 0x38a699a4.
//
// Solidity: function exists(bytes32 hash) view returns(bool)
func (_ProofRegistry *ProofRegistrySession) Exists(hash [32]byte) (bool, error) {
	return _ProofRegistry.Contract.Exists(&_ProofRegistry.CallOpts, hash)
}

// Exists is a free data retrieval call binding the contract method 0x38a699a4.
//
// Solidity: function exists(bytes32 hash) view returns(bool)
func (_ProofRegistry *ProofRegistryCallerSession) Exists(hash [32]byte) (bool, error) {
	return _ProofRegistry.Contract.Exists(&_ProofRegistry.CallOpts, hash)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ProofRegistry *ProofRegistryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ProofRegistry.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ProofRegistry *ProofRegistrySession) Owner() (common.Address, error) {
	return _ProofRegistry.Contract.Owner(&_ProofRegistry.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ProofRegistry *ProofRegistryCallerSession) Owner() (common.Address, error) {
	return _ProofRegistry.Contract.Owner(&_ProofRegistry.CallOpts)
}

// RegisteredAt is a free data retrieval call binding the contract method 0x3dd8a007.
//
// Solidity: function registeredAt(bytes32 hash) view returns(uint256)
func (_ProofRegistry *ProofRegistryCaller) RegisteredAt(opts *bind.CallOpts, hash [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _ProofRegistry.contract.Call(opts, &out, "registeredAt", hash)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RegisteredAt is a free data retrieval call binding the contract method 0x3dd8a007.
//
// Solidity: function registeredAt(bytes32 hash) view returns(uint256)
func (_ProofRegistry *ProofRegistrySession) RegisteredAt(hash [32]byte) (*big.Int, error) {
	return _ProofRegistry.Contract.RegisteredAt(&_ProofRegistry.CallOpts, hash)
}

// RegisteredAt is a free data retrieval call binding the contract method 0x3dd8a007.
//
// Solidity: function registeredAt(bytes32 hash) view returns(uint256)
func (_ProofRegistry *ProofRegistryCallerSession) RegisteredAt(hash [32]byte) (*big.Int, error) {
	return _ProofRegistry.Contract.RegisteredAt(&_ProofRegistry.CallOpts, hash)
}

// Register is a paid mutator transaction binding the contract method 0xe1fa8e84.
//
// Solidity: function register(bytes32 hash) returns()
func (_ProofRegistry *ProofRegistryTransactor) Register(opts *bind.TransactOpts, hash [32]byte) (*types.Transaction, error) {
	return _ProofRegistry.contract.Transact(opts, "register", hash)
}

// Register is a paid mutator transaction binding the contract method 0xe1fa8e84.
//
// Solidity: function register(bytes32 hash) returns()
func (_ProofRegistry *ProofRegistrySession) Register(hash [32]byte) (*types.Transaction, error) {
	return _ProofRegistry.Contract.Register(&_ProofRegistry.TransactOpts, hash)
}

// Register is a paid mutator transaction binding the contract method 0xe1fa8e84.
//
// Solidity: function register(bytes32 hash) returns()
func (_ProofRegistry *ProofRegistryTransactorSession) Register(hash [32]byte) (*types.Transaction, error) {
	return _ProofRegistry.Contract.Register(&_ProofRegistry.TransactOpts, hash)
}

// ProofRegistryProofRegisteredIterator is returned from FilterProofRegistered and is used to iterate over the raw logs and unpacked data for ProofRegistered events raised by the ProofRegistry contract.
type ProofRegistryProofRegisteredIterator struct {
	Event *ProofRegistryProofRegistered // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ProofRegistryProofRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ProofRegistryProofRegistered)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ProofRegistryProofRegistered)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ProofRegistryProofRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ProofRegistryProofRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ProofRegistryProofRegistered represents a ProofRegistered event raised by the ProofRegistry contract.
type ProofRegistryProofRegistered struct {
	Hash      [32]byte
	Registrar common.Address
	Timestamp *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterProofRegistered is a free log retrieval operation binding the contract event 0x6979dae16feac53541a63b91de904f762731ce0f18bdbc8d6a6b7b1a506bed14.
//
// Solidity: event ProofRegistered(bytes32 indexed hash, address indexed registrar, uint256 timestamp)
func (_ProofRegistry *ProofRegistryFilterer) FilterProofRegistered(opts *bind.FilterOpts, hash [][32]byte, registrar []common.Address) (*ProofRegistryProofRegisteredIterator, error) {

	var hashRule []interface{}
	for _, hashItem := range hash {
		hashRule = append(hashRule, hashItem)
	}
	var registrarRule []interface{}
	for _, registrarItem := range registrar {
		registrarRule = append(registrarRule, registrarItem)
	}

	logs, sub, err := _ProofRegistry.contract.FilterLogs(opts, "ProofRegistered", hashRule, registrarRule)
	if err != nil {
		return nil, err
	}
	return &ProofRegistryProofRegisteredIterator{contract: _ProofRegistry.contract, event: "ProofRegistered", logs: logs, sub: sub}, nil
}

// WatchProofRegistered is a free log subscription operation binding the contract event 0x6979dae16feac53541a63b91de904f762731ce0f18bdbc8d6a6b7b1a506bed14.
//
// Solidity: event ProofRegistered(bytes32 indexed hash, address indexed registrar, uint256 timestamp)
func (_ProofRegistry *ProofRegistryFilterer) WatchProofRegistered(opts *bind.WatchOpts, sink chan<- *ProofRegistryProofRegistered, hash [][32]byte, registrar []common.Address) (event.Subscription, error) {

	var hashRule []interface{}
	for _, hashItem := range hash {
		hashRule = append(hashRule, hashItem)
	}
	var registrarRule []interface{}
	for _, registrarItem := range registrar {
		registrarRule = append(registrarRule, registrarItem)
	}

	logs, sub, err := _ProofRegistry.contract.WatchLogs(opts, "ProofRegistered", hashRule, registrarRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ProofRegistryProofRegistered)
				if err := _ProofRegistry.contract.UnpackLog(event, "ProofRegistered", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseProofRegistered is a log parse operation binding the contract event 0x6979dae16feac53541a63b91de904f762731ce0f18bdbc8d6a6b7b1a506bed14.
//
// Solidity: event ProofRegistered(bytes32 indexed hash, address indexed registrar, uint256 timestamp)
func (_ProofRegistry *ProofRegistryFilterer) ParseProofRegistered(log types.Log) (*ProofRegistryProofRegistered, error) {
	event := new(ProofRegistryProofRegistered)
	if err := _ProofRegistry.contract.UnpackLog(event, "ProofRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
