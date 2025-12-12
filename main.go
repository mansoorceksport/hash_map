package main

import (
	"fmt"

	"github.com/mansoorceksport/hash_map/hash"
)

func main() {
	// Create a new HashMap with 10 buckets
	hashMap := hash.NewHashMap(10)

	// Add some entries (name -> phone number)
	hashMap.Put("mansoor", "123")
	hashMap.Put("ali", "456")
	hashMap.Put("mohammed", "789")
	hashMap.Put("ahmed", "101")
	hashMap.Put("saad", "111")
	hashMap.Put("alif", "121")
	hashMap.Put("ramzan", "131")

	// Retrieve and display phone numbers
	fmt.Println("📞 Phone Book Lookup")
	fmt.Println("====================")
	names := []string{"mansoor", "ali", "mohammed", "ahmed", "saad", "alif", "ramzan"}
	for _, name := range names {
		phoneNumber := hashMap.Get(name)
		fmt.Printf("%-12s -> %s\n", name, phoneNumber)
	}

	// Demonstrate lookup for non-existent key
	fmt.Println("\n🔍 Looking for 'john':", hashMap.Get("john"))
}
