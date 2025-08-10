package erc20

import (
	"fmt"
	"math/big"
)

// TokenInfo holds information about an ERC20 token.
type TokenInfo struct {
	Name   string
	Symbol string
	Decimals uint8
	TotalSupply *big.Int
}

// GetTokenInfo retrieves information about an ERC20 token.
func GetTokenInfo(tokenAddress string) (*TokenInfo, error) {
	// Implementation to retrieve token info from the blockchain
	// This is a placeholder for actual implementation
	return &TokenInfo{
		Name:        "ExampleToken",
		Symbol:      "EXT",
		Decimals:    18,
		TotalSupply: big.NewInt(1000000),
	}, nil
}

// ApproveToken allows a spender to withdraw from the owner's account multiple times, up to the amount.
func ApproveToken(ownerAddress, spenderAddress string, amount *big.Int) error {
	// Implementation to approve token spending
	// This is a placeholder for actual implementation
	fmt.Printf("Approved %s to spend %s tokens from %s\n", spenderAddress, amount.String(), ownerAddress)
	return nil
}