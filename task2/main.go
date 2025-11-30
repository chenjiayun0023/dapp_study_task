package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"task2/counter"
)

/**
任务 2：合约代码生成 任务目标
使用 abigen 工具自动生成 Go 绑定代码，用于与 Sepolia 测试网络上的智能合约进行交互。
 具体任务
编写智能合约
使用 Solidity 编写一个简单的智能合约，例如一个计数器合约。
编译智能合约，生成 ABI 和字节码文件。
使用 abigen 生成 Go 绑定代码
安装 abigen 工具。
使用 abigen 工具根据 ABI 和字节码文件生成 Go 绑定代码。
使用生成的 Go 绑定代码与合约交互
编写 Go 代码，使用生成的 Go 绑定代码连接到 Sepolia 测试网络上的智能合约。
调用合约的方法，例如增加计数器的值。
输出调用结果。
*/

const (
	contractAddr = "0x60b5Dfe94b80845e073065BFc06380BC3d051650"
)

func main() {
	client, err := ethclient.Dial(os.Getenv("RPC_URL"))
	if err != nil {
		log.Fatal(err)
	}
	counterContract, err := counter.NewCounter(common.HexToAddress(contractAddr), client)
	if err != nil {
		log.Fatal(err)
	}
	privateKey, err := crypto.HexToECDSA(os.Getenv("PRIVATE_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	opt, err := bind.NewKeyedTransactorWithChainID(privateKey, big.NewInt(11155111))
	if err != nil {
		log.Fatal(err)
	}
	//1、计数增加
	tx, err := counterContract.Increment(opt)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("tx1 hash:", tx.Hash().Hex())
	_, err = waitForReceipt(client, tx.Hash())
	if err != nil {
		log.Fatal(err)
	}

	tx, err = counterContract.Increment(opt)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("tx2 hash:", tx.Hash().Hex())
	_, err = waitForReceipt(client, tx.Hash())
	if err != nil {
		log.Fatal(err)
	}

	getCount(counterContract)

	//2、计数减少
	tx, err = counterContract.Decrement(opt)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("tx3 hash:", tx.Hash().Hex())
	_, err = waitForReceipt(client, tx.Hash())
	if err != nil {
		log.Fatal(err)
	}

	getCount(counterContract)

	//3、计数重置
	tx, err = counterContract.Reset(opt)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("tx4 hash:", tx.Hash().Hex())
	_, err = waitForReceipt(client, tx.Hash())
	if err != nil {
		log.Fatal(err)
	}

	getCount(counterContract)

}

func getCount(counterContract *counter.Counter) {
	callOpt := &bind.CallOpts{Context: context.Background()}
	count, err := counterContract.GetCount(callOpt)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("count:", count)
}

func waitForReceipt(client *ethclient.Client, txHash common.Hash) (*types.Receipt, error) {
	for {
		receipt, err := client.TransactionReceipt(context.Background(), txHash)
		if err == nil {
			return receipt, nil
		}
		if err != ethereum.NotFound {
			return nil, err
		}
		// 等待一段时间后再次查询
		time.Sleep(1 * time.Second)
	}
}

//solcjs --bin counter.sol
//solcjs --abi counter.sol
//abigen --bin=counter_sol_SimpleCounter.bin --abi=counter_sol_SimpleCounter.abi --pkg=counter --out=counter.go
