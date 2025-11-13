package query

import (
	"context"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/ethclient"
)

func QueryBlock() {
	client, err := ethclient.Dial("https://eth-sepolia.g.alchemy.com/v2/Hka7Ntd0SSrypZdgtlStB")
	if err != nil {
		log.Fatal(err)
	}
	//实现查询指定区块号的区块信息，包括区块的哈希、时间戳、交易数量等。
	blockNumber := big.NewInt(5671744)
	block, err := client.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		log.Fatal(err)
	}
	// 实现查询指定区块号的区块哈希
	fmt.Println(block.Hash())
	// 实现查询指定区块号的交易数量
	fmt.Println(len(block.Transactions()))
	// 实现查询指定区块号的时间戳
	fmt.Println(block.Time())

}
