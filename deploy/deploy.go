package deploy

import (
	"block_read_write/counter"
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func AbigenDeploy() {
	// 连接到 RPC 提供商（这里是 Alchemy 的 Sepolia 端点）。
	client, err := ethclient.Dial("https://eth-sepolia.g.alchemy.com/v2/Hka7Ntd0SSrypZdgtlStB")
	if err != nil {
		log.Fatal(err)
	}

	// privateKey, err := crypto.GenerateKey()
	// privateKeyBytes := crypto.FromECDSA(privateKey)
	// privateKeyHex := hex.EncodeToString(privateKeyBytes)
	// fmt.Println("Private Key:", privateKeyHex)
	// 使用十六进制私钥初始化签名者。注意：不要在生产代码中硬编码私钥！
	// 建议通过环境变量或安全秘钥管理服务（如 HSM、Vault）加载。
	privateKey, err := crypto.HexToECDSA("909a70ad5b3598f25d23b3f77be87249ee6a6f0b62794d3e892b078e4aa69720")
	if err != nil {
		log.Fatal(err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	// 由公钥推导发送者地址，用于获取 nonce 等链上信息。
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	// 读取待发送账户的最新 nonce（挂起交易也会影响）。
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	// 从节点获取建议的 gas price。也可以改用 EIP-1559 参数（maxFeePerGas / maxPriorityFeePerGas）。
	// gasPrice, err := client.SuggestGasPrice(context.Background())
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// 获取链 ID（EIP-155）。签名时需要指定正确的链 ID。
	chainId, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	// 构造交易签名器，绑定私钥与链 ID。
	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainId)
	if err != nil {
		log.Fatal(err)
	}
	// 配置交易参数：nonce、转账金额（部署一般为 0）、gas 限额与 gas 价格。
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)              // 以 wei 计，部署合约通常不转账 ETH
	auth.GasLimit = uint64(300000)          // Gas 限额，实际值需根据字节码复杂度评估或用 EstimateGas
	auth.GasPrice = big.NewInt(64579546054) // 如使用 EIP-1559，可设置 auth.GasFeeCap / auth.GasTipCap

	// 部署合约时的构造函数参数示例（由 abigen 生成的绑定决定具体签名）。
	// input := "1.0"
	// 调用生成的 Go 绑定进行部署。返回合约地址、交易对象和绑定实例。
	address, tx, instance, err := counter.DeployCounter(auth, client)
	if err != nil {
		log.Fatal(err)
	}

	// 输出部署结果：合约地址与交易哈希。
	fmt.Println(address.Hex())
	fmt.Println(tx.Hash().Hex())

	// 部署后可使用 instance 调用合约读/写方法。
	_ = instance

}
