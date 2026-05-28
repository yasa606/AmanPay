package lib

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// RecordTransaction adds a transaction hash to the ledger
func (s *SmartContract) RecordTransaction(ctx contractapi.TransactionContextInterface, txID string, hash string, owner string) error {
    exists, err := s.TransactionExists(ctx, txID)
    if err != nil {
        return err
    }
    if exists {
        return fmt.Errorf("the transaction %s already exists", txID)
    }

    tx := TransactionHash{
        TxID:  txID,
        Hash:  hash,
        Owner: owner,
    }
    txJSON, _ := json.Marshal(tx)

    return ctx.GetStub().PutState(txID, txJSON)
}

// GetTransaction retrieves a transaction hash from the ledger
func (s *SmartContract) GetTransaction(ctx contractapi.TransactionContextInterface, txID string) (*TransactionHash, error) {
    txJSON, err := ctx.GetStub().GetState(txID)
    if err != nil {
        return nil, fmt.Errorf("failed to read from world state: %v", err)
    }
    if txJSON == nil {
        return nil, fmt.Errorf("the transaction %s does not exist", txID)
    }

    var tx TransactionHash
    json.Unmarshal(txJSON, &tx)
    return &tx, nil
}

// TransactionExists returns true when transaction with given ID exists in world state
func (s *SmartContract) TransactionExists(ctx contractapi.TransactionContextInterface, txID string) (bool, error) {
    txJSON, err := ctx.GetStub().GetState(txID)
    if err != nil {
        return false, err
    }
    return txJSON != nil, nil
}