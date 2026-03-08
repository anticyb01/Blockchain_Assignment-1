package main

import (
	"fmt"

	"blockchain/assignment01bca"
)

func main() {

	// create Genesis block
	genesis := assignment01bca.NewBlock("Genesis Block - 221694", 24, "0")
	assignment01bca.Blockchain = append(assignment01bca.Blockchain, genesis)

	// create more blocks
	assignment01bca.AddBlock("Alice sends Bob 10 coins - 694", 5)
	assignment01bca.AddBlock("Bob sends Charlie 3 coins", 7)
	assignment01bca.AddBlock("Charlie sends Ali 1 coin", 9)

	fmt.Println("Blockchain data:")
	assignment01bca.ListBlocks()

	fmt.Println("Checking blockchain...")
	assignment01bca.VerifyChain()

	// tamper block
	fmt.Println("\nTampering block 1...\n")

	assignment01bca.ChangeBlock(1, "Fake transaction by hacker")

	assignment01bca.ListBlocks()

	fmt.Println("Checking blockchain again...")
	assignment01bca.VerifyChain()
}