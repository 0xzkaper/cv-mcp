package erc20

import (
	"context"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

const erc20ABI = `[{"constant":true,"inputs":[],"name":"decimals","outputs":[{"name":"","type":"uint8"}],"payable":false,"stateMutability":"view","type":"function"},{"constant":true,"inputs":[{"name":"","type":"address"}],"name":"balanceOf","outputs":[{"name":"","type":"uint256"}],"payable":false,"stateMutability":"view","type":"function"},{"constant":true,"inputs":[],"name":"totalSupply","outputs":[{"name":"","type":"uint256"}],"payable":false,"stateMutability":"view","type":"function"},{"constant":false,"inputs":[{"name":"_to","type":"address"},{"name":"_value","type":"uint256"}],"name":"transfer","outputs":[{"name":"","type":"bool"}],"payable":false,"stateMutability":"nonpayable","type":"function"}]`

type ERC20 struct {
	client       *ethclient.Client
	tokenAddress common.Address
	contractABI  abi.ABI
}

func NewERC20(client *ethclient.Client, tokenAddress string) (*ERC20, error) {
	address := common.HexToAddress(tokenAddress)
	contractABI, err := abi.JSON(strings.NewReader(erc20ABI))
	if err != nil {
		return nil, err
	}
	return &ERC20{
		client:       client,
		tokenAddress: address,
		contractABI:  contractABI,
	}, nil
}

func (e *ERC20) TransferERC20(ctx context.Context, from common.Address, to common.Address, amount *big.Int) (bool, error) {
	// Implement the transfer logic here
}

func (e *ERC20) BalanceOf(ctx context.Context, address common.Address) (*big.Int, error) {
	var result *big.Int
	err := e.contractABI.CallContext(ctx, &result, "balanceOf", address)
	if err != nil {
		return nil, err
	}
	return result, nil
}
