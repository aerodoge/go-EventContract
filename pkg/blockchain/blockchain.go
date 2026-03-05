package blockchain

import (
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// EventContract wraps the smart contract binding.
type EventContract struct {
	address common.Address
	client  *ethclient.Client
}

// NewEventContract creates a new EventContract instance.
func NewEventContract(address common.Address, client *ethclient.Client) (*EventContract, error) {
	return &EventContract{
		address: address,
		client:  client,
	}, nil
}

// Address returns the contract address.
func (c *EventContract) Address() common.Address {
	return c.address
}

// Wallet holds an Ethereum private key and derived address.
type Wallet struct {
	privateKey *ecdsa.PrivateKey
	address    common.Address
	chainID    *big.Int
}

// NewWallet creates a Wallet from a hex-encoded private key.
func NewWallet(privateKeyHex string) (*Wallet, error) {
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %w", err)
	}
	address := crypto.PubkeyToAddress(privateKey.PublicKey)
	return &Wallet{
		privateKey: privateKey,
		address:    address,
		chainID:    big.NewInt(1), // mainnet default; override as needed
	}, nil
}

// Address returns the wallet's Ethereum address.
func (w *Wallet) Address() common.Address {
	return w.address
}

// GetAuth returns a TransactOpts for signing transactions.
func (w *Wallet) GetAuth() (*bind.TransactOpts, error) {
	auth, err := bind.NewKeyedTransactorWithChainID(w.privateKey, w.chainID)
	if err != nil {
		return nil, fmt.Errorf("failed to create transactor: %w", err)
	}
	return auth, nil
}

// Service provides high-level blockchain operations.
type Service struct {
	client   *ethclient.Client
	contract *EventContract
	wallet   *Wallet
}

// NewService creates a new blockchain Service.
func NewService(client *ethclient.Client, contract *EventContract, wallet *Wallet) *Service {
	return &Service{
		client:   client,
		contract: contract,
		wallet:   wallet,
	}
}
