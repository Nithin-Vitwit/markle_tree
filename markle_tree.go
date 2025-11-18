package main

import (
    "crypto/sha256"
    "encoding/hex"
    "fmt"
)

func hashData(data []byte) []byte {
    h := sha256.Sum256(data)
    return h[:]
}

func hashPair(left, right []byte) []byte {
    combined := append(left, right...)
    h := sha256.Sum256(combined)
    return h[:]
}

type Node struct {
    Hash  []byte
    Left  *Node
    Right *Node
}

type MerkleTree struct {
    Root *Node
}

func NewMerkleTree(data [][]byte) *MerkleTree {
    var nodes []Node

    for _, d := range data {
        hash := hashData(d)
        nodes = append(nodes, Node{Hash: hash})
    }

    for len(nodes) > 1 {
        var newLevel []Node

        for i := 0; i < len(nodes); i += 2 {
            if i+1 == len(nodes) {
                nodes = append(nodes, nodes[i])
            }

            left := &nodes[i]
            right := &nodes[i+1]

            parentHash := hashPair(left.Hash, right.Hash)
            newLevel = append(newLevel, Node{
                Hash:  parentHash,
                Left:  left,
                Right: right,
            })
        }

        nodes = newLevel
    }

    return &MerkleTree{Root: &nodes[0]}
}

func (t *MerkleTree) RootHashHex() string {
    return hex.EncodeToString(t.Root.Hash)
}

func main() {
    data := [][]byte{
        []byte("tx1"),
        []byte("tx2"),
        []byte("tx3"),
        []byte("tx4"),
    }

    tree := NewMerkleTree(data)

    fmt.Println("Merkle Root:", tree.RootHashHex())
}
