package assignment01bca

import (
	"crypto/sha256"
	"fmt"
	"strconv"
	"time"
)

type Block struct {
	Index        int
	Timestamp    string
	Transaction  string
	Nonce        int
	PreviousHash string
	Hash         string
}

var Blockchain []Block

// CalculateHash creates SHA256 hash of block data
func CalculateHash(text string) string {
	hash := sha256.Sum256([]byte(text))
	return fmt.Sprintf("%x", hash)
}

// create new block
func NewBlock(transaction string, nonce int, previousHash string) Block {

	var b Block

	b.Index = len(Blockchain)
	b.Timestamp = time.Now().String()
	b.Transaction = transaction
	b.Nonce = nonce
	b.PreviousHash = previousHash

	data := transaction +
		strconv.Itoa(nonce) +
		previousHash +
		strconv.Itoa(b.Index) +
		b.Timestamp

	b.Hash = CalculateHash(data)

	return b
}

// add block in blockchain
func AddBlock(transaction string, nonce int) {

	prevBlock := Blockchain[len(Blockchain)-1]

	newBlock := NewBlock(transaction, nonce, prevBlock.Hash)

	Blockchain = append(Blockchain, newBlock)
}

// print all blocks
func ListBlocks() {

	for _, b := range Blockchain {

		fmt.Println("Block", b.Index)
		fmt.Println("----------------------")
		fmt.Println("Transaction:", b.Transaction)
		fmt.Println("Nonce:", b.Nonce)
		fmt.Println("Previous Hash:", b.PreviousHash)
		fmt.Println("Current Hash:", b.Hash)
		fmt.Println()
	}
}

// change transaction of block
func ChangeBlock(index int, newData string) {

	if index < len(Blockchain) {
		Blockchain[index].Transaction = newData
	}
}

// verify blockchain
func VerifyChain() {

	valid := true

	for i := 1; i < len(Blockchain); i++ {

		current := Blockchain[i]
		prev := Blockchain[i-1]

		data := current.Transaction +
			strconv.Itoa(current.Nonce) +
			current.PreviousHash +
			strconv.Itoa(current.Index) +
			current.Timestamp

		hash := CalculateHash(data)

		if hash != current.Hash {
			fmt.Println("Block", i, "is changed!")
			valid = false
		}

		if current.PreviousHash != prev.Hash {
			fmt.Println("Hash link broken at block", i)
			valid = false
		}
	}

	if valid {
		fmt.Println("Blockchain is valid")
	} else {
		fmt.Println("Blockchain is NOT valid")
	}
}