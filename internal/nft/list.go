package nft

import (
	"fmt"
	"log"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

type NFT struct {
	ID    string
	Owner common.Address
	URI   string
}

func ListNFTs(client *ethclient.Client, walletAddress common.Address, contractAddress common.Address) ([]NFT, error) {
	nftABI, err := abi.JSON(strings.NewReader(nftContractABI)) // Replace with actual NFT contract ABI
	if err != nil {
		return nil, fmt.Errorf("failed to parse NFT contract ABI: %v", err)
	}

	nftCount, err := nftABI.Packed("balanceOf", walletAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to get NFT count: %v", err)
	}

	nftIDs := make([]NFT, 0)

	for i := 0; i < int(nftCount); i++ {
		nftID, err := nftABI.Packed("tokenOfOwnerByIndex", walletAddress, i)
		if err != nil {
			log.Printf("failed to get NFT ID at index %d: %v", i, err)
			continue
		}

		nftURI, err := nftABI.Packed("tokenURI", nftID)
		if err != nil {
			log.Printf("failed to get NFT URI for ID %s: %v", nftID, err)
			continue
		}

		nftIDs = append(nftIDs, NFT{
			ID:    nftID.String(),
			Owner: walletAddress,
			URI:   nftURI.String(),
		})
	}

	return nftIDs, nil
}
