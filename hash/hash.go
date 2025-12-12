package hash

import "hash/fnv"

type Entry struct {
	Key   string
	Value string
}

type HashMap struct {
	table [][]Entry
}

func NewHashMap(length int) HashMap {
	return HashMap{
		table: make([][]Entry, length),
	}
}

func (h *HashMap) Put(key string, value string) {
	hash := HashString(key)
	pos := hash % uint32(len(h.table))
	h.table[pos] = append(h.table[pos], Entry{
		Key:   key,
		Value: value,
	})
}

func (h *HashMap) Get(key string) string {
	hash := HashString(key)
	pos := hash % uint32(len(h.table))
	for _, v := range h.table[pos] {
		if v.Key == key {
			return v.Value
		}
	}
	return ""
}

func HashString(s string) uint32 {
	h := fnv.New32()
	h.Write([]byte(s))
	return h.Sum32()
}
