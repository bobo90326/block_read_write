package counter

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"
	"os"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
)

func CounterIncrement() {
	//加载环境变量
	// 加载环境变量（假设使用 godotenv 或类似库）
	// 如果 loadEnv 未定义，可手动加载 .env 文件
	if err := godotenv.Load(); err != nil {
		log.Println("未找到 .env 文件，使用系统环境变量")
	}

	rpcURL := os.Getenv("SEPOLIA_RPC_URL")
	pkHex := os.Getenv("PRIVATE_KEY")
	contractAddrHex := os.Getenv("CONTRACT_ADDRESS")

	if rpcURL == "" || pkHex == "" || contractAddrHex == "" {
		log.Fatal("missing env: SEPOLIA_RPC_URL, PRIVATE_KEY, CONTRACT_ADDRESS")
	}

	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatal(err)
	}

	privateKey, err := crypto.HexToECDSA(pkHex)
	if err != nil {
		log.Fatal(err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("error casting public key to ECDSA")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)
	auth.GasPrice = gasPrice

	contractAddr := common.HexToAddress(contractAddrHex)
	c, err := NewCounter(contractAddr, client)
	if err != nil {
		log.Fatal(err)
	}

	tx, err := c.Increment(auth)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(tx.Hash().Hex())

	receipt, err := bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		log.Fatal(err)
	}
	_ = receipt

	count, err := c.Count(&bind.CallOpts{Context: context.Background()})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(count.String())
}
