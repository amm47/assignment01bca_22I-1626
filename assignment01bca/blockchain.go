package assignment01bca

import (
	"crypto/sha256"
	"encoding/hex"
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

type Blockchain struct {
	Blocks []*Block
}

func CalculateHash(stringToHash string) string {
	hash := sha256.Sum256([]byte(stringToHash))
	return hex.EncodeToString(hash[:])
}

func createBlockHash(b *Block) string {
	record := b.Transaction +
		strconv.Itoa(b.Nonce) +
		b.PreviousHash +
		strconv.Itoa(b.Index) +
		b.Timestamp
	return CalculateHash(record)
}

func NewBlock(index int, transaction string, nonce int, previousHash string) *Block {
	block := &Block{
		Index:        index,
		Timestamp:    time.Now().Format(time.RFC3339),
		Transaction:  transaction,
		Nonce:        nonce,
		PreviousHash: previousHash,
	}
	block.Hash = createBlockHash(block)
	return block
}

func NewBlockchain(genesisTransaction string, genesisNonce int) *Blockchain {
	genesis := NewBlock(0, genesisTransaction, genesisNonce, "0")
	return &Blockchain{
		Blocks: []*Block{genesis},
	}
}

func (bc *Blockchain) AddBlock(transaction string, nonce int) {
	prevBlock := bc.Blocks[len(bc.Blocks)-1]
	newBlock := NewBlock(len(bc.Blocks), transaction, nonce, prevBlock.Hash)
	bc.Blocks = append(bc.Blocks, newBlock)
}

func (bc *Blockchain) ListBlocks() {
	fmt.Println("========== BLOCKCHAIN ==========")
	for _, block := range bc.Blocks {
		fmt.Printf("Block Index    : %d\n", block.Index)
		fmt.Printf("Timestamp      : %s\n", block.Timestamp)
		fmt.Printf("Transaction    : %s\n", block.Transaction)
		fmt.Printf("Nonce          : %d\n", block.Nonce)
		fmt.Printf("Previous Hash  : %s\n", block.PreviousHash)
		fmt.Printf("Current Hash   : %s\n", block.Hash)
		fmt.Println("--------------------------------")
	}
}

func (bc *Blockchain) ChangeBlock(index int, newTransaction string) {
	if index < 0 || index >= len(bc.Blocks) {
		fmt.Println("Invalid block index")
		return
	}
	bc.Blocks[index].Transaction = newTransaction
	fmt.Printf("Block %d transaction changed to: %s\n", index, newTransaction)
}

func (bc *Blockchain) VerifyChain() bool {
	for i := 0; i < len(bc.Blocks); i++ {
		current := bc.Blocks[i]
		expectedHash := createBlockHash(current)

		if current.Hash != expectedHash {
			fmt.Printf("Block %d hash mismatch!\n", current.Index)
			return false
		}

		if i > 0 {
			prev := bc.Blocks[i-1]
			if current.PreviousHash != prev.Hash {
				fmt.Printf("Block %d previous hash link broken!\n", current.Index)
				return false
			}
		}
	}
	fmt.Println("Blockchain verified successfully.")
	return true
}
