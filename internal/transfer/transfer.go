package transfer

import (
	"errors"
)

type TransferRequest struct {
	Sender    string
	Receiver  string
	Amount    float64
}

func TransferFunds(request TransferRequest) error {
	if request.Sender == "" || request.Receiver == "" {
		return errors.New("sender and receiver addresses must not be empty")
	}
	if request.Amount <= 0 {
		return errors.New("transfer amount must be greater than zero")
	}

	// Logic to transfer funds between wallets goes here.
	// This would typically involve interacting with a blockchain or wallet service.

	return nil
}