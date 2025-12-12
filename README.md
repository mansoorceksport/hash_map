# 🗺️ HashMap from Scratch in Go

> A simple, educational implementation of a HashMap data structure using separate chaining for collision resolution.

## 🎯 What's a HashMap?

Imagine you have a phone book 📱 with thousands of names. Finding someone's number by flipping through pages would take forever! A HashMap is like a magical librarian who can find anyone's number in constant time (O(1)) - no matter how big the phone book is!

### The Magic Trick 🎩✨

A HashMap uses a **hash function** to convert keys (like "mansoor") into array indices. Think of it like this:

1. **You give it a name**: "mansoor"
2. **Hash function does math wizardry**: `HashString("mansoor")` → `2847581929`
3. **Convert big number to array index**: `2847581929 % 10` → `9`
4. **Store the value at that index**: `table[9]` = "123"

Now when you want to find "mansoor"'s phone number, the HashMap just repeats steps 1-3 and instantly knows to look at `table[9]`!

## 🤔 But Wait... What About Collisions?

Great question! Sometimes different names hash to the same index. For example:
- `HashString("ali")` % 10 = `3`
- `HashString("ahmed")` % 10 = `3` ← Oh no! Same spot!

This is called a **collision**, and it's totally normal! 

### 🔗 Our Solution: Separate Chaining

Instead of storing just one value per index, we store a **chain** (a slice) of values:

```
table[0]: []
table[1]: []
table[2]: []
table[3]: [{"ali", "456"}, {"ahmed", "101"}] ← Both live here peacefully!
table[4]: []
...
```

When we look up a key, we:
1. Hash the key to find the right bucket
2. Loop through the chain at that bucket
3. Find the entry with matching key

It's like having multiple folders at the same filing cabinet drawer!

## 🏗️ How This Implementation Works

### Data Structures

```go
type Entry struct {
    Key   string  // The search key (e.g., "mansoor")
    Value string  // The stored value (e.g., "123")
}

type HashMap struct {
    table [][]Entry  // Array of slices (buckets with chains)
}
```

### Core Operations

#### 1️⃣ Creating a HashMap
```go
hashMap := hash.NewHashMap(10)  // Creates 10 buckets
```

#### 2️⃣ Putting a Key-Value Pair
```go
hashMap.Put("mansoor", "123")
```

**What happens:**
- Hashes "mansoor" using FNV-1a algorithm
- Calculates bucket index: `hash % 10`
- Appends new entry to that bucket's chain

#### 3️⃣ Getting a Value by Key
```go
phoneNumber := hashMap.Get("mansoor")  // Returns "123"
```

**What happens:**
- Hashes "mansoor" to find the bucket
- Iterates through the chain at that bucket
- Returns value when key matches (or "" if not found)

### Hash Function: FNV-1a

We use the **FNV-1a** (Fowler-Noll-Vo) hash function from Go's standard library. It's:
- ⚡ **Fast**: Optimized for speed
- 📊 **Well-distributed**: Minimizes collisions
- 🎲 **Deterministic**: Same input always gives same output

```go
func HashString(s string) uint32 {
    h := fnv.New32()
    h.Write([]byte(s))
    return h.Sum32()
}
```

## 🚀 Running the Code

```bash
# Clone the repository
git clone https://github.com/mansoorceksport/hash_map.git
cd hash_map

# Run the example
go run main.go

# Run tests
go test ./hash -v
```

### Expected Output

```
📞 Phone Book Lookup
====================
mansoor      -> 123
ali          -> 456
mohammed     -> 789
ahmed        -> 101
saad         -> 111
alif         -> 121
ramzan       -> 131

🔍 Looking for 'john': 
```

## 🧪 Testing

The implementation includes comprehensive tests:

```bash
go test ./hash -v
```

Tests cover:
- ✅ Hash function consistency
- ✅ Basic Put/Get operations
- ✅ Handling non-existent keys
- ✅ Collision handling (implicit)

## 📊 Time Complexity

| Operation | Average Case | Worst Case |
|-----------|--------------|------------|
| Put       | O(1)        | O(n)       |
| Get       | O(1)        | O(n)       |

**Average case**: The hash function distributes keys evenly, so each bucket has ~1 entry.

**Worst case**: All keys hash to the same bucket (very unlikely with a good hash function!), requiring linear search through the chain.

## 🎓 Learning Points

1. **Hash Functions**: Convert arbitrary data into fixed-size numbers
2. **Modulo Arithmetic**: Map large numbers to array indices
3. **Collision Resolution**: Handle multiple keys hashing to same index
4. **Trade-offs**: Speed vs memory (more buckets = fewer collisions but more memory)

## 🔧 Possible Improvements

Want to make this even better? Try implementing:

- [ ] **Dynamic resizing**: Grow the table when it gets too full
- [ ] **Load factor**: Monitor `entries / buckets` ratio
- [ ] **Delete operation**: Remove key-value pairs
- [ ] **Generic types**: Support any key/value types using Go generics
- [ ] **Better hash functions**: Experiment with different algorithms
- [ ] **Performance benchmarks**: Measure real-world performance

## 📚 Further Reading

- [Hash Tables on Wikipedia](https://en.wikipedia.org/wiki/Hash_table)
- [FNV Hash Function](https://en.wikipedia.org/wiki/Fowler%E2%80%93Noll%E2%80%93Vo_hash_function)
- [Go's built-in map implementation](https://github.com/golang/go/blob/master/src/runtime/map.go)

## 📝 License

Feel free to use this code for learning purposes!

---

**Built with ❤️ for learning data structures in Go**
