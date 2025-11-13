package transactions

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func EthereumTransaction() {
	client, err := ethclient.Dial("https://eth-sepolia.g.alchemy.com/v2/Hka7Ntd0SSrypZdgtlStB")
	if err != nil {
		log.Fatal(err)
	}

	privateKey, err := crypto.HexToECDSA("909a70ad5b3598f25d23b3f77be87249ee6a6f0b62794d3e892b078e4aa69720")
	if err != nil {
		log.Fatal(err)
	}
	publicKey := privateKey.Public()                   // 获取公钥
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey) // 类型断言，将公钥转换为ECDSA格式
	if !ok {
		log.Fatal("error casting public key to ECDSA")
	}
	address := crypto.PubkeyToAddress(*publicKeyECDSA) // 将公钥转换为地址
	fmt.Println(address.Hex())

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	value := big.NewInt(10000000000000000) // in wei (1 eth)
	gasLimit := uint64(21000)              // in units
	// 建议的Gas价格
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	// 目标地址
	toAddress := common.HexToAddress("0x4592d8f8d7b001e72cb26a73e4fa1806a51ac79d")
	var data []byte

	// 创建交易
	tx := types.NewTransaction(nonce, toAddress, value, gasLimit, gasPrice, data)

	// 获取网络ID
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	// 对交易进行签名
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		log.Fatal(err)
	}

	// 发送交易
	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		log.Fatal(err)
	}
	// 等待交易被挖掘
	fmt.Println("Transaction sent: ", signedTx.Hash().Hex())
}
