package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/big"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/aerodoge/go-EventContract/internal/model"
	"github.com/aerodoge/go-EventContract/pkg/blockchain"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type BlockchainService struct {
	client   *ethclient.Client
	contract *blockchain.EventContract
	wallet   *blockchain.Wallet
}

func NewBlockchainService(rpcURL string, contractAddress string, privateKey string) (*BlockchainService, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum node: %v", err)
	}

	contract, err := blockchain.NewEventContract(common.HexToAddress(contractAddress), client)
	if err != nil {
		return nil, fmt.Errorf("failed to load contract: %v", err)
	}

	wallet, err := blockchain.NewWallet(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create wallet: %v", err)
	}

	return &BlockchainService{
		client:   client,
		contract: contract,
		wallet:   wallet,
	}, nil
}

// GetContractAddress 获取合约地址
func (s *BlockchainService) GetContractAddress() common.Address {
	return s.contract.Address()
}

// GetBalance 获取用户余额
func (s *BlockchainService) GetBalance(ctx context.Context, address string) (*big.Int, error) {
	addr := common.HexToAddress(address)
	return s.client.BalanceAt(ctx, addr, nil)
}

// TransferETH 转账ETH（通过签名原始交易实现）
func (s *BlockchainService) TransferETH(ctx context.Context, to string, amount *big.Int) error {
	toAddr := common.HexToAddress(to)
	auth, err := s.wallet.GetAuth()
	if err != nil {
		return err
	}

	nonce, err := s.client.PendingNonceAt(ctx, auth.From)
	if err != nil {
		return fmt.Errorf("failed to get nonce: %v", err)
	}

	gasPrice, err := s.client.SuggestGasPrice(ctx)
	if err != nil {
		return fmt.Errorf("failed to get gas price: %v", err)
	}

	tx := types.NewTransaction(nonce, toAddr, amount, 21000, gasPrice, nil)
	signedTx, err := auth.Signer(auth.From, tx)
	if err != nil {
		return fmt.Errorf("failed to sign transaction: %v", err)
	}

	if err := s.client.SendTransaction(ctx, signedTx); err != nil {
		return fmt.Errorf("failed to send transaction: %v", err)
	}

	log.Printf("Transfer transaction sent: %s", signedTx.Hash().Hex())
	return nil
}

// CallContract 调用智能合约
func (s *BlockchainService) CallContract(ctx context.Context, method string, params ...interface{}) (interface{}, error) {
	return nil, errors.New("not implemented")
}

// ListenToEvents 监听区块链事件
func (s *BlockchainService) ListenToEvents(ctx context.Context, callback func(*model.BlockchainEvent)) error {
	return nil
}

// GetTransactionReceipt 获取交易收据
func (s *BlockchainService) GetTransactionReceipt(ctx context.Context, txHash string) (*model.TransactionReceipt, error) {
	hash := common.HexToHash(txHash)
	receipt, err := s.client.TransactionReceipt(ctx, hash)
	if err != nil {
		return nil, err
	}

	return &model.TransactionReceipt{
		TransactionHash: receipt.TxHash.Hex(),
		Status:          receipt.Status,
		BlockNumber:     receipt.BlockNumber,
		GasUsed:         receipt.GasUsed,
	}, nil
}

// EstimateGas 估算gas费用
func (s *BlockchainService) EstimateGas(ctx context.Context, to string, data []byte) (uint64, error) {
	toAddr := common.HexToAddress(to)
	from := s.wallet.Address()
	return s.client.EstimateGas(ctx, ethereum.CallMsg{
		From: from,
		To:   &toAddr,
		Data: data,
	})
}
