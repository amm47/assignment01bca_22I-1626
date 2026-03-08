package main

import (
	"fmt"
	"strconv"

	"blockchain_Assignment/assignment01bca"
)

func sumDigits(s string) int {
	sum := 0
	for _, ch := range s {
		if ch >= '0' && ch <= '9' {
			sum += int(ch - '0')
		}
	}
	return sum
}

func main() {
	rollNo := "22I-1626"
	last3 := "626"

	genesisTransaction := "Genesis Block - " + rollNo
	genesisNonce := sumDigits(rollNo)

	fmt.Println("Creating blockchain...")
	bc := assignment01bca.NewBlockchain(genesisTransaction, genesisNonce)

	bc.AddBlock("Alice sends 50 to Bob - "+last3, 101)
	bc.AddBlock("Bob sends 20 to Charlie", 202)
	bc.AddBlock("Charlie sends 10 to David", 303)

	fmt.Println()
	bc.ListBlocks()

	fmt.Println("\nVerifying blockchain before tampering...")
	ok := bc.VerifyChain()
	fmt.Println("Valid:", ok)

	fmt.Println("\nTampering with Block 1...")
	bc.ChangeBlock(1, "Tampered Transaction - Hacker changed data "+strconv.Itoa(genesisNonce))

	fmt.Println("\nVerifying blockchain after tampering...")
	ok = bc.VerifyChain()
	fmt.Println("Valid:", ok)
}
