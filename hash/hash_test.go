package hash

import "testing"

func TestHashString(t *testing.T) {
	key := "hello"

	h1 := HashString(key)
	h2 := HashString(key)

	if h1 != h2 {
		t.Errorf("hashes are not equal")
	}
}

func TestHashMap(t *testing.T) {
	length := 10
	hm := NewHashMap(length)
	hm.Put("mansoor", "123")

	if hm.Get("mansoor") != "123" {
		t.Errorf("hash map get failed")
	}

}

func TestHashMapNegativeCase(t *testing.T) {
	length := 10
	hm := NewHashMap(length)
	hm.Put("mansoor", "123")

	if hm.Get("ali") != "" {
		t.Errorf("hash map get failed")
	}
}
