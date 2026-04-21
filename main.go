package main

import (
	"fmt"
	"hash/maphash"
	"log"
)

func main() {
	var seed = maphash.MakeSeed()

	findCollision(seed)
}

func findCollision(seed maphash.Seed) {
	seen := make(map[uint64]string)

	for i := 0; ; i++ {
		str := fmt.Sprintf("key_%d", i)
		var h maphash.Hash
		h.SetSeed(seed)
		if _, err := h.WriteString(str); err != nil {
			log.Println(err)
			break
		}
		fullHash := h.Sum64()
		bucketId := fullHash & 7 //assume 8 buckets

		if oldStr, exists := seen[bucketId]; exists {
			fmt.Println("found collision!!")
			fmt.Printf("Key A: %-10s | Hash: %d | Bucket: %d\n", oldStr, getHash(oldStr, seed), bucketId)
			fmt.Printf("Key B: %-10s | Hash: %d | Bucket: %d\n", str, fullHash, bucketId)
			fmt.Println("\n在 Go Map 中：這兩個 Key 會進入同一個 Bucket，")
			fmt.Println("但因為 KeyA != KeyB，它們會各佔一個插槽 (Slot)，不會覆蓋。")
			break
		}
	}
}

func getHash(str string, seed maphash.Seed) uint64 {
	var h maphash.Hash
	h.SetSeed(seed)
	if _, err := h.WriteString(str); err != nil {
		log.Println(err)
	}
	return h.Sum64()
}
