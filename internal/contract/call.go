package contract

import (
	"context"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

type ContractCaller struct {
	client *ethclient.Client
}

func NewContractCaller(client *ethclient.Client) *ContractCaller {
	return &ContractCaller{client: client}
}

func (cc *ContractCaller) CallContract(contractAddress common.Address, functionName string, params ...interface{}) (interface{}, error) {
	parsedABI, err := abi.JSON(strings.NewReader(YourContractABI)) // Replace with your contract's ABI
	if err != nil {
		return nil, err
	}

	callData, err := parsedABI.Pack(functionName, params...)
	if err != nil {
		return nil, err
	}

	msg := ethereum.CallMsg{
		To:   &contractAddress,
		Data: callData,
	}

	result, err := cc.client.CallContract(context.Background(), msg, nil)
	if err != nil {
		return nil, err
	}

	var output interface{}
	err = parsedABI.UnpackIntoInterface(&output, functionName, result)
	if err != nil {
		return nil, err
	}

	return output, nil
}
