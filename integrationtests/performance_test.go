//go:build integrationtests

package integrationtests

import (
	"context"
	"encoding/hex"
	"fmt"
	"math/big"
	"testing"
	"time"

	"github.com/DharitriCore/drt-go-chain-core/core"
	"github.com/DharitriCore/drt-go-chain-core/data/alteredAccount"
	dataBlock "github.com/DharitriCore/drt-go-chain-core/data/block"
	"github.com/DharitriCore/drt-go-chain-core/data/outport"
	"github.com/DharitriCore/drt-go-chain-core/data/transaction"
	indexerdata "github.com/DharitriCore/drt-go-chain-es-indexer/process/dataindexer"
	"github.com/stretchr/testify/require"
)

func TestPerformance_IndexingTransactions(t *testing.T) {
	setLogLevelDebug()

	numTransactions := 5000

	esClient, err := createESClient(esURL)
	require.Nil(t, err)

	esProc, err := CreateElasticProcessor(esClient)
	require.Nil(t, err)

	txHashes := make([][]byte, 0, numTransactions)
	txPool := make(map[string]*outport.TxInfo)
	logs := make([]*transaction.LogData, 0, numTransactions)
	alteredAccounts := make(map[string]*alteredAccount.AlteredAccount)

	for i := 0; i < numTransactions; i++ {
		txHashStr := fmt.Sprintf("bench-tx-hash-%d", i)
		txHash := []byte(txHashStr)
		txHashes = append(txHashes, txHash)

		tx := &transaction.Transaction{
			Nonce:    uint64(i),
			SndAddr:  decodeAddress("drt1w7jyzuj6cv4ngw8luhlkakatjpmjh3ql95lmxphd3vssc4vpymks82rg5q"),
			RcvAddr:  decodeAddress("drt1ahmy0yjhjg87n755yv99nzla22zzwfud55sa69gk3anyxyyucq9qhtl9ds"),
			GasLimit: 70000,
			GasPrice: 1000000000,
			Data:     []byte("transfer"),
			Value:    big.NewInt(100),
		}

		txPool[hex.EncodeToString(txHash)] = &outport.TxInfo{
			Transaction: tx,
			FeeInfo: &outport.FeeInfo{
				GasUsed: 50000,
				Fee:     big.NewInt(50000000000),
			},
			ExecutionOrder: uint32(i),
		}

		numEvents := 10
		events := make([]*transaction.Event, 0, numEvents)
		for j := 0; j < numEvents; j++ {
			events = append(events, &transaction.Event{
				Address:    decodeAddress("drt1w7jyzuj6cv4ngw8luhlkakatjpmjh3ql95lmxphd3vssc4vpymks82rg5q"),
				Identifier: []byte(core.BuiltInFunctionDCDTNFTTransfer),
				Topics:     [][]byte{[]byte("NFT-abcdef"), big.NewInt(int64(i)).Bytes(), big.NewInt(1).Bytes(), big.NewInt(int64(j)).Bytes()},
			})
		}

		logEntry := &transaction.Log{
			Address: decodeAddress("drt1w7jyzuj6cv4ngw8luhlkakatjpmjh3ql95lmxphd3vssc4vpymks82rg5q"),
			Events:  events,
		}
		logs = append(logs, &transaction.LogData{
			TxHash: hex.EncodeToString(txHash),
			Log:    logEntry,
		})

		mockAddrBytes := make([]byte, 32)
		big.NewInt(int64(i)).FillBytes(mockAddrBytes)
		mockAddrBytes[0] = 1
		mockAddr, _ := pubKeyConverter.Encode(mockAddrBytes)

		alteredAccounts[mockAddr] = &alteredAccount.AlteredAccount{
			Address: mockAddr,
			Balance: "1000000",
			AdditionalData: &alteredAccount.AdditionalAccountData{
				BalanceChanged: true,
			},
			Tokens: []*alteredAccount.AccountTokenData{
				{
					Identifier: "TEST-123456",
					Nonce:      uint64(i),
					Balance:    "100",
				},
			},
		}
	}

	header := &dataBlock.Header{
		Round:     100,
		TimeStamp: 10000,
		ShardID:   0,
	}

	body := &dataBlock.Body{
		MiniBlocks: dataBlock.MiniBlockSlice{
			{
				Type:            dataBlock.TxBlock,
				SenderShardID:   0,
				ReceiverShardID: 0,
				TxHashes:        txHashes,
			},
		},
	}

	pool := &outport.TransactionPool{
		Transactions: txPool,
		Logs:         logs,
	}

	t.Logf("Starting indexing of %d transactions...", numTransactions)
	start := time.Now()

	err = esProc.SaveTransactions(createOutportBlockWithHeader(body, header, pool, alteredAccounts, testNumOfShards))
	require.Nil(t, err)

	duration := time.Since(start)
	t.Logf("Indexed %d transactions in %v", numTransactions, duration)
	t.Logf("Average time per transaction: %v", duration/time.Duration(numTransactions))

	// Verify one transaction to ensure indexing happened
	ids := []string{hex.EncodeToString(txHashes[0])}
	genericResponse := &GenericResponse{}
	err = esClient.DoMultiGet(context.Background(), ids, indexerdata.TransactionsIndex, true, genericResponse)
	require.Nil(t, err)
	require.True(t, genericResponse.Docs[0].Found)

	err = esClient.DoMultiGet(context.Background(), ids, indexerdata.LogsIndex, true, genericResponse)
	require.Nil(t, err)
	require.True(t, genericResponse.Docs[0].Found)

	mockAddrBytes := make([]byte, 32)
	big.NewInt(0).FillBytes(mockAddrBytes)
	mockAddrBytes[0] = 1
	mockAddr, _ := pubKeyConverter.Encode(mockAddrBytes)

	ids = []string{mockAddr}
	err = esClient.DoMultiGet(context.Background(), ids, indexerdata.AccountsIndex, true, genericResponse)
	require.Nil(t, err)
	require.True(t, genericResponse.Docs[0].Found)
}
