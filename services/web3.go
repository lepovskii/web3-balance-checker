package services

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

type Web3Service struct {
	client *ethclient.Client
}

func NewWeb3Service(rpcURL string) (*Web3Service, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RPC Node: %v", err)
	}
	return &Web3Service{client: client}, nil
}

func (s *Web3Service) GetBalance(address string) (float64, error) {
	if !common.IsHexAddress(address) {
		return 0, fmt.Errorf("invalid wallet address format")
	}

	account := common.HexToAddress(address)

	weiBalance, err := s.client.BalanceAt(context.Background(), account, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to retrieve balance from blockchain: %v", err)
	}

	fBalance := new(big.Float)
	fBalance.SetString(weiBalance.String())
	ethValue := new(big.Float).Quo(fBalance, big.NewFloat(1e18))

	val, _ := ethValue.Float64()
	return val, nil
}
