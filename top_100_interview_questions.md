# 🎯 Top 100 Interview Questions: Senior Software Engineer (Cohesity/Veritas)

> **Target Role**: Senior Software Engineer, 8-12 years experience
> **Companies**: Cohesity, Veritas Technologies (and similar: Rubrik, Commvault, Veeam, NetApp)
> **Tech Stack**: C++, Golang, Python, Linux, Distributed Systems, Data Protection
> **Sources**: Glassdoor, LeetCode Discuss, Reddit, interview reports, JD analysis

---

## 📋 Question Distribution

```
┌─────────────────────────────────────────────────────────────────────┐
│                    100 QUESTIONS BREAKDOWN                           │
│                                                                      │
│  Section A:  C++ Deep Dive                          (15 questions)  │
│  Section B:  Golang Deep Dive                       (12 questions)  │
│  Section C:  Data Structures & Algorithms           (15 questions)  │
│  Section D:  System Design (Storage/Backup Focus)   (12 questions)  │
│  Section E:  Distributed Systems                    (10 questions)  │
│  Section F:  Operating Systems & Linux              (8 questions)   │
│  Section G:  Microservices, Cloud & DevOps          (8 questions)   │
│  Section H:  Data Protection Domain                 (8 questions)   │
│  Section I:  Debugging & Troubleshooting            (5 questions)   │
│  Section J:  Behavioral & Leadership                (7 questions)   │
│                                                                      │
│  Total: 100 questions                                               │
└─────────────────────────────────────────────────────────────────────┘
```

---

## SECTION A: C++ Deep Dive (15 Questions)

### Q1: Explain the difference between `unique_ptr`, `shared_ptr`, and `weak_ptr`. When would you use each?

**Answer:**
```
unique_ptr: Exclusive ownership. Only ONE pointer owns the resource.
            When it goes out of scope, resource is freed.
            Use for: Single-owner scenarios. Default choice!
            Cannot be copied, only moved (std::move).

shared_ptr: Shared ownership via reference counting.
            Resource freed when LAST shared_ptr is destroyed.
            Use for: When multiple objects need to share ownership.
            Overhead: Thread-safe ref count (atomic operations).

weak_ptr:   Non-owning reference to shared_ptr's resource.
            Does NOT increment reference count.
            Use for: Breaking circular references, caches, observers.
            Must call .lock() to get shared_ptr (may return nullptr).

CIRCULAR REFERENCE EXAMPLE:
  struct Node {
    shared_ptr<Node> next;  // If both nodes point to each other
    shared_ptr<Node> prev;  // → ref count never reaches 0 = LEAK!
  };
  FIX: Make 'prev' a weak_ptr<Node>.

INTERVIEW TIP: "In a backup system like Cohesity's, I'd use unique_ptr
for owning backup session objects, shared_ptr for shared metadata that
multiple operations reference, and weak_ptr for cache entries that
should be evictable."
```

---

### Q2: What is RAII? How does it relate to resource management in C++?

**Answer:**
```
RAII = Resource Acquisition Is Initialization

Principle: Tie resource lifetime to object lifetime.
- Acquire resource in constructor
- Release resource in destructor
- Stack unwinding (exceptions) guarantees cleanup

class FileHandle {
    FILE* fp;
public:
    FileHandle(const char* path) : fp(fopen(path, "r")) {
        if (!fp) throw std::runtime_error("Cannot open file");
    }
    ~FileHandle() { if (fp) fclose(fp); }  // ALWAYS cleaned up!
    
    // Delete copy (prevent double-free)
    FileHandle(const FileHandle&) = delete;
    FileHandle& operator=(const FileHandle&) = delete;
    
    // Allow move
    FileHandle(FileHandle&& other) noexcept : fp(other.fp) {
        other.fp = nullptr;
    }
};

WHY IT MATTERS FOR STORAGE SYSTEMS:
In a backup engine, you manage:
- File descriptors (limited per process!)
- Memory buffers for I/O
- Network connections to remote storage
- Locks on shared data structures

RAII ensures ALL of these are released even if exceptions occur.
This is C++'s answer to Go's "defer" and Rust's Drop trait.
```

---

### Q3: Explain move semantics and perfect forwarding. Why do they matter for performance?

**Answer:**
```
MOVE SEMANTICS (C++11):
Instead of copying large objects, MOVE their internals.

std::vector<int> createLargeVector() {
    std::vector<int> v(1000000);  // 1M elements
    return v;  // RVO or move — no copy!
}

std::vector<int> a = createLargeVector();  // Zero copies!
std::vector<int> b = std::move(a);  // Steal a's internals, a is empty

Move constructor: Takes rvalue reference (T&&)
After move: Source object is in "valid but unspecified state"

PERFECT FORWARDING:
template<typename T>
void wrapper(T&& arg) {
    // Forward arg with its original value category (lvalue or rvalue)
    actualFunction(std::forward<T>(arg));
}

Without forward: rvalue becomes lvalue inside function (named = lvalue!)
With forward: preserves the original lvalue/rvalue nature.

WHY IT MATTERS FOR BACKUP SYSTEMS:
Transferring large data buffers between pipeline stages:
  ReadStage → DeduplicationStage → CompressionStage → WriteStage
  
Without move: Copy 64MB buffer at each stage = 192MB extra copies!
With move: Pass ownership of buffer through pipeline = 0 copies.
```

---

### Q4: What is a vtable and how does virtual dispatch work?

**Answer:**
```
When a class has virtual functions, the compiler creates a VTABLE:
- A static array of function pointers, one per virtual function
- Each object has a hidden VPTR pointing to its class's vtable

class Shape {
    virtual void draw();     // vtable[0]
    virtual double area();   // vtable[1]
};

class Circle : public Shape {
    void draw() override;    // vtable[0] → Circle::draw
    double area() override;  // vtable[1] → Circle::area
};

Shape* s = new Circle();
s->draw();  // 1. Follow vptr → Circle's vtable
             // 2. Look up vtable[0] → Circle::draw
             // 3. Call Circle::draw()

COST: One pointer dereference + indirect call (cache miss possible)
vs direct call = ~few nanoseconds overhead.

WHEN TO AVOID: Hot loops in performance-critical code.
Alternative: CRTP (Curiously Recurring Template Pattern) for
static polymorphism — resolved at compile time, zero overhead.

template<typename Derived>
class Shape {
    void draw() { static_cast<Derived*>(this)->drawImpl(); }
};
```

---

### Q5: Explain `std::atomic` and memory ordering in C++. What's the difference between `memory_order_relaxed`, `memory_order_acquire`, and `memory_order_release`?

**Answer:**
```
std::atomic ensures indivisible operations on shared variables:

std::atomic<int> counter{0};
counter.fetch_add(1);  // Thread-safe increment, no mutex needed!

MEMORY ORDERING (controls visibility across threads):

memory_order_relaxed:
  Only guarantees atomicity. No ordering with other operations.
  Use for: Counters, statistics (order doesn't matter).

memory_order_acquire (loads/reads):
  All reads/writes AFTER this in the current thread
  cannot be reordered BEFORE this load.
  "I'm acquiring this lock — see everything before me."

memory_order_release (stores/writes):
  All reads/writes BEFORE this in the current thread
  cannot be reordered AFTER this store.
  "I'm releasing this lock — make my changes visible."

PATTERN (Lock-free flag):
  std::atomic<bool> ready{false};
  int data = 0;

  // Producer thread:
  data = 42;
  ready.store(true, memory_order_release);  // data = 42 is visible

  // Consumer thread:
  while (!ready.load(memory_order_acquire)) {}  // Spin until ready
  assert(data == 42);  // Guaranteed to see 42!

memory_order_seq_cst:
  Strongest. Total ordering across ALL threads. Default.
  Most intuitive but most expensive.

FOR STORAGE SYSTEMS: Lock-free queues between I/O threads use
acquire/release semantics for maximum throughput.
```

---

### Q6: What are the differences between `virtual`, `override`, `final`, and pure virtual functions?

**Answer:**
```
virtual:       Enables dynamic dispatch. Base class declares it.
override:      Compiler checks you're actually overriding (catches typos).
final:         Prevents further overriding. Also prevents inheritance.
pure virtual:  = 0. Makes class abstract. Must be overridden.

class BackupEngine {
    virtual void startBackup() = 0;          // Pure virtual → abstract
    virtual void pauseBackup();              // Virtual, has default impl
    virtual void stopBackup() final;         // Cannot be overridden
};

class FullBackup : public BackupEngine {
    void startBackup() override;             // ✅ Correctly overrides
    void startBackp() override;              // ❌ COMPILE ERROR (typo!)
};

class SpecialBackup final : public FullBackup {
    // Cannot inherit from SpecialBackup — it's final
};
```

---

### Q7: How do you detect and debug memory leaks in C++?

**Answer:**
```
TOOLS:
1. Valgrind (memcheck): valgrind --leak-check=full ./my_program
   Reports: definitely lost, possibly lost, still reachable

2. AddressSanitizer (ASan): Compile with -fsanitize=address
   Detects: heap-buffer-overflow, use-after-free, memory leaks
   Much faster than Valgrind (~2x slowdown vs 20x)

3. GDB: Set breakpoints, inspect heap, watch memory addresses

4. Custom allocators: Override new/delete, track allocations

PREVENTION:
- Use RAII and smart pointers (unique_ptr, shared_ptr)
- Use containers (vector, string) instead of raw arrays
- Use std::make_unique / std::make_shared
- Enable -Wall -Wextra -Werror in compilation
- Run ASan in CI/CD pipeline for every PR

IN PRODUCTION (LARGE-SCALE BACKUP SYSTEM):
- Memory profiling with jemalloc/tcmalloc's profiling tools
- Monitor RSS over time — if growing, there's a leak
- Core dump analysis with GDB for crash investigation
```

---

### Q8: Explain template metaprogramming. Give a practical example.

**Answer:**
```
Templates execute at COMPILE TIME. Template metaprogramming uses
this to compute values, validate types, or generate code.

// Compile-time factorial
template<int N>
struct Factorial {
    static constexpr int value = N * Factorial<N-1>::value;
};
template<>
struct Factorial<0> {
    static constexpr int value = 1;
};
// Factorial<5>::value == 120 (computed at compile time!)

// C++17 constexpr if (modern approach)
template<typename T>
auto serialize(const T& data) {
    if constexpr (std::is_trivially_copyable_v<T>) {
        return memcpy_serialize(data);  // Fast path: direct memory copy
    } else {
        return json_serialize(data);    // Slow path: field-by-field
    }
}

PRACTICAL FOR STORAGE:
Type-safe buffer handling — prevent mixing up byte offsets:

template<typename Unit>
class DataSize {
    size_t value_;
public:
    explicit DataSize(size_t val) : value_(val) {}
    size_t bytes() const;
};

using Bytes = DataSize<struct ByteTag>;
using Kilobytes = DataSize<struct KBTag>;
// Cannot accidentally pass Kilobytes where Bytes expected!
```

---

### Q9: What is the Rule of Five in C++? When do you implement it?

**Answer:**
```
If you define ANY of these, you should define ALL five:

1. Destructor          ~MyClass()
2. Copy Constructor    MyClass(const MyClass&)
3. Copy Assignment     MyClass& operator=(const MyClass&)
4. Move Constructor    MyClass(MyClass&&) noexcept
5. Move Assignment     MyClass& operator=(MyClass&&) noexcept

WHEN: Only when managing raw resources (file handles, raw memory, sockets).
      If using smart pointers + containers → Rule of Zero (don't define any!)

Rule of Zero example (preferred):
struct BackupJob {
    std::string name;
    std::unique_ptr<DataBuffer> buffer;
    std::vector<ChunkId> chunks;
    // Compiler-generated defaults handle everything correctly!
};
```

---

### Q10: How does `std::condition_variable` work? Show a producer-consumer pattern.

**Answer:**
```cpp
#include <mutex>
#include <condition_variable>
#include <queue>

class ThreadSafeQueue {
    std::queue<Task> queue_;
    std::mutex mutex_;
    std::condition_variable cv_;
    bool shutdown_ = false;

public:
    void push(Task task) {
        {
            std::lock_guard<std::mutex> lock(mutex_);
            queue_.push(std::move(task));
        }
        cv_.notify_one();  // Wake ONE waiting consumer
    }

    std::optional<Task> pop() {
        std::unique_lock<std::mutex> lock(mutex_);
        cv_.wait(lock, [this] { 
            return !queue_.empty() || shutdown_; 
        });
        // ↑ Atomically: release lock → sleep → reacquire lock
        // Spurious wakeups handled by the predicate lambda
        
        if (shutdown_ && queue_.empty()) return std::nullopt;
        Task task = std::move(queue_.front());
        queue_.pop();
        return task;
    }

    void stop() {
        {
            std::lock_guard<std::mutex> lock(mutex_);
            shutdown_ = true;
        }
        cv_.notify_all();  // Wake ALL consumers to check shutdown
    }
};

// In backup pipeline: ReadThread → queue → DedupeThread → queue → WriteThread
```

---

### Q11-Q15: Quick-Fire C++ Questions

**Q11: What's the difference between `std::map` and `std::unordered_map`?**
```
map:           Red-Black tree, O(log N), ordered, stable iterators
unordered_map: Hash table, O(1) avg, unordered, may rehash

Use map when: Need sorted iteration, ordered keys
Use unordered_map when: Need fastest lookup, order doesn't matter
```

**Q12: What is a dangling pointer? How do you prevent it?**
```
A pointer that references freed/invalid memory.
Causes: delete then use, returning pointer to local variable.
Prevention: Smart pointers, RAII, set to nullptr after delete.
```

**Q13: Explain copy elision and RVO/NRVO.**
```
RVO (Return Value Optimization): Compiler constructs the return value
directly in the caller's memory. No copy, no move. Mandatory in C++17.
NRVO (Named RVO): Same but for named local variables. Optional.
```

**Q14: What's the difference between `const int*`, `int const*`, and `int* const`?**
```
const int* p    → pointer to constant int (can't change *p)
int const* p    → same as above (read right to left!)
int* const p    → constant pointer to int (can't change p itself)
const int* const p → can't change either
```

**Q15: How would you implement a thread-safe singleton in C++?**
```cpp
class Singleton {
    static std::unique_ptr<Singleton> instance_;
    static std::once_flag flag_;
    Singleton() = default;
public:
    static Singleton& getInstance() {
        std::call_once(flag_, [] {
            instance_.reset(new Singleton());
        });
        return *instance_;
    }
};
// Or: Meyers' Singleton (C++11 thread-safe):
static Singleton& getInstance() {
    static Singleton instance;  // Thread-safe initialization guaranteed!
    return instance;
}
```

---

## SECTION B: Golang Deep Dive (12 Questions)

### Q16: How do goroutines differ from OS threads?

**Answer:**
```
┌──────────────────┬──────────────────┬──────────────────────────┐
│                  │ OS Thread        │ Goroutine                │
├──────────────────┼──────────────────┼──────────────────────────┤
│ Stack size       │ 1-8 MB (fixed)   │ 2 KB (grows dynamically) │
│ Creation cost    │ ~1ms             │ ~1μs (1000x faster)      │
│ Context switch   │ Kernel mode      │ User space (Go runtime)  │
│ Scheduling       │ Preemptive (OS)  │ Cooperative + preemptive │
│ Count per process│ ~10,000 max      │ ~1,000,000+ easily       │
│ Memory overhead  │ High             │ Very low                 │
└──────────────────┴──────────────────┴──────────────────────────┘

Go's M:N scheduling: M goroutines mapped to N OS threads
Runtime components: G (goroutine), M (OS thread), P (processor/context)
Work stealing: Idle P steals goroutines from busy P's local queue

WHY IT MATTERS:
In a backup service handling 10K concurrent backup streams,
you'd use 10K goroutines (trivial) instead of 10K threads (impossible).
```

---

### Q17: Explain Go channels. When would you use buffered vs unbuffered?

**Answer:**
```go
// UNBUFFERED: Synchronous. Sender blocks until receiver reads.
ch := make(chan int)
// Use: Synchronization, handshake between goroutines

// BUFFERED: Asynchronous up to buffer size. Sender blocks when full.
ch := make(chan int, 100)
// Use: Producer-consumer with different speeds

// PATTERNS:
// 1. Fan-out: One producer, multiple consumers
jobs := make(chan Job, 100)
for i := 0; i < numWorkers; i++ {
    go worker(jobs)
}

// 2. Fan-in: Multiple producers, one consumer
results := make(chan Result)
for _, job := range jobs {
    go func(j Job) { results <- process(j) }(job)
}

// 3. Pipeline:
func stage1(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for v := range in {
            out <- v * 2
        }
    }()
    return out
}

// IMPORTANT: Always close channels from the SENDER side.
// Range over channel ends when channel is closed.
```

---

### Q18: What is a data race in Go? How do you detect and prevent it?

**Answer:**
```
Data race: Two goroutines access same variable concurrently,
at least one is a write.

DETECTION: go run -race main.go  (race detector, ~10x slower)

PREVENTION:
1. Mutex:
   var mu sync.Mutex
   mu.Lock()
   sharedVar++
   mu.Unlock()

2. Channels (share memory by communicating):
   ch <- newValue  // Send
   val := <-ch     // Receive

3. sync.Map (concurrent-safe map):
   m := sync.Map{}
   m.Store("key", "value")
   v, ok := m.Load("key")

4. atomic package:
   var counter int64
   atomic.AddInt64(&counter, 1)

RULE: "Don't communicate by sharing memory;
       share memory by communicating." — Go Proverb
```

---

### Q19: Explain Go's `context` package. Why is it important for microservices?

**Answer:**
```go
// Context carries deadlines, cancellation signals, and request-scoped values
// across API boundaries and goroutines.

func backupHandler(w http.ResponseWriter, r *http.Request) {
    // Create context with 30-second timeout
    ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
    defer cancel()

    // Pass context to all downstream calls
    data, err := fetchFromStorage(ctx)
    if err != nil {
        if ctx.Err() == context.DeadlineExceeded {
            http.Error(w, "Backup timed out", http.StatusGatewayTimeout)
            return
        }
    }
}

func fetchFromStorage(ctx context.Context) ([]byte, error) {
    select {
    case <-ctx.Done():
        return nil, ctx.Err()  // Cancelled or deadline exceeded
    case result := <-doWork():
        return result, nil
    }
}

// WHY IT MATTERS:
// In a microservices-based backup system:
// 1. Client cancels request → ALL downstream work stops (save resources)
// 2. 30s timeout on API → prevents threads from hanging indefinitely
// 3. Trace ID in context → distributed tracing across services
```

---

### Q20: What is the `sync.WaitGroup`? Show it managing concurrent backup workers.

**Answer:**
```go
func runBackupJobs(targets []BackupTarget) error {
    var wg sync.WaitGroup
    errCh := make(chan error, len(targets))

    for _, target := range targets {
        wg.Add(1)
        go func(t BackupTarget) {
            defer wg.Done()
            if err := t.Backup(); err != nil {
                errCh <- fmt.Errorf("backup %s failed: %w", t.Name, err)
            }
        }(target)
    }

    wg.Wait()       // Block until all goroutines complete
    close(errCh)    // Safe to close after all writers are done

    var errs []error
    for e := range errCh {
        errs = append(errs, e)
    }
    return errors.Join(errs...)
}
```

---

### Q21-Q27: Quick-Fire Go Questions

**Q21: What is a Go interface? How does it differ from C++ virtual classes?**
```
Go interfaces are IMPLICIT — no "implements" keyword.
Any type with matching methods satisfies the interface.
Duck typing at compile time. No vtable overhead discussion (different mechanism).

type Storage interface {
    Read(key string) ([]byte, error)
    Write(key string, data []byte) error
}
// Any struct with Read() and Write() implements Storage automatically.
```

**Q22: Explain Go slices vs arrays. What is the slice header?**
```
Array: Fixed size, value type. [5]int
Slice: Dynamic, reference type. []int
Slice header: { pointer to array, length, capacity }
Appending beyond capacity → allocates new array (2x growth)
```

**Q23: What is `defer` and in what order do defers execute?**
```
defer schedules a function call to run when the enclosing function returns.
Order: LIFO (Last In, First Out) — stack order.
Common use: Close files, unlock mutexes, recover from panics.
```

**Q24: How does Go's garbage collector work?**
```
Concurrent, tri-color mark-and-sweep GC.
Three colors: White (unreachable), Grey (in progress), Black (reachable).
STW (Stop The World) pauses are typically < 1ms.
Tuned via GOGC environment variable (default 100 = trigger at 2x heap).
```

**Q25: What is the `select` statement for?**
```
Multiplexes channel operations. Like switch for channels.
select {
case msg := <-ch1: handle(msg)
case ch2 <- result: // sent
case <-time.After(5*time.Second): timeout()
default: // non-blocking
}
```

**Q26: How do you handle errors in Go? What's `errors.Is` and `errors.As`?**
```
Go uses explicit error returns (no exceptions).
errors.Is(err, target): Check if err matches target (unwraps chain)
errors.As(err, &target): Check if err can be cast to target type
fmt.Errorf("wrap: %w", err): Wrap errors with context
```

**Q27: Explain Go modules and dependency management.**
```
go.mod: Declares module path and dependencies
go.sum: Checksum of dependencies (integrity)
go mod tidy: Remove unused, add missing dependencies
go mod vendor: Copy dependencies into vendor/ directory
Semantic versioning: v2+ requires /v2 path suffix
```

---

## SECTION C: Data Structures & Algorithms (15 Questions)

*These are **actually reported** from Cohesity/Veritas interviews:*

### Q28: Sort a 100GB file with only 2GB of RAM.
```
EXTERNAL MERGE SORT:
1. Read 2GB chunks → sort in memory → write sorted chunks to disk
2. 100GB / 2GB = 50 sorted chunks on disk
3. Open all 50 files simultaneously
4. Merge using min-heap (priority queue) of size 50
   - Pop smallest element from heap → write to output
   - Read next element from that chunk's file → push to heap
5. Continue until all chunks exhausted

Time: O(N log N)  |  Space: O(2GB + 50 file handles)

FOLLOW-UP: "What if you have only 1MB of RAM?"
→ Multi-pass merge: merge 1000 chunks at a time, creating intermediate files
```

---

### Q29: Design a Multi-Tier LRU Cache (L1: Memory, L2: SSD, L3: HDD)

*This is the most commonly reported Cohesity LLD question!*

```
class MultiTierCache:
    L1: in-memory HashMap + Doubly Linked List (LRU, 1GB)
    L2: SSD-backed store (100GB)
    L3: HDD-backed store (10TB)

def get(key):
    if key in L1:
        L1.move_to_front(key)
        return L1.get(key)
    if key in L2:
        value = L2.get(key)
        promote(key, value, L2 → L1)  // Promote HOT data up
        return value
    if key in L3:
        value = L3.get(key)
        promote(key, value, L3 → L2)
        return value
    return NOT_FOUND

def put(key, value):
    L1.put(key, value)
    if L1.full():
        evicted = L1.evict_lru()
        L2.put(evicted.key, evicted.value)  // Demote to L2
        if L2.full():
            evicted2 = L2.evict_lru()
            L3.put(evicted2.key, evicted2.value)  // Demote to L3

DATA STRUCTURES:
  L1: HashMap<Key, DLL_Node> + Doubly Linked List
      O(1) get, put, evict
  L2/L3: HashMap<Key, DiskOffset> + LRU tracking
      May use SSTables or simple file + index

THREAD SAFETY:
  Shard the cache (e.g., 16 shards)
  Each shard has its own lock → reduces contention
  Read-write lock: many readers, one writer
```

---

### Q30: Binary Tree Maximum Path Sum (LeetCode 124)

```
Reported in Cohesity interviews.

int maxPathSum(TreeNode* root) {
    int result = INT_MIN;
    maxGain(root, result);
    return result;
}

int maxGain(TreeNode* node, int& result) {
    if (!node) return 0;
    
    int leftGain = max(0, maxGain(node->left, result));
    int rightGain = max(0, maxGain(node->right, result));
    
    // Path through this node (could be the answer)
    int pathSum = node->val + leftGain + rightGain;
    result = max(result, pathSum);
    
    // Return max gain if we CONTINUE up to parent
    // (can only pick one branch)
    return node->val + max(leftGain, rightGain);
}
```

---

### Q31: House Robber III — Max sum of non-adjacent nodes in binary tree

```
Also reported from Cohesity!

pair<int,int> rob(TreeNode* node) {
    if (!node) return {0, 0};
    
    auto [leftRob, leftSkip] = rob(node->left);
    auto [rightRob, rightSkip] = rob(node->right);
    
    // Rob this node: can't rob children
    int robThis = node->val + leftSkip + rightSkip;
    
    // Skip this node: can rob or skip children
    int skipThis = max(leftRob, leftSkip) + max(rightRob, rightSkip);
    
    return {robThis, skipThis};
}

int houseRobber3(TreeNode* root) {
    auto [rob, skip] = rob(root);
    return max(rob, skip);
}
```

---

### Q32: Sliding Window Maximum (LeetCode 239)

```
Given array and window size k, find max in each window position.

vector<int> maxSlidingWindow(vector<int>& nums, int k) {
    deque<int> dq;  // Store INDICES, maintain decreasing order
    vector<int> result;
    
    for (int i = 0; i < nums.size(); i++) {
        // Remove elements outside window
        while (!dq.empty() && dq.front() < i - k + 1)
            dq.pop_front();
        
        // Remove smaller elements (they'll never be max)
        while (!dq.empty() && nums[dq.back()] < nums[i])
            dq.pop_back();
        
        dq.push_back(i);
        
        if (i >= k - 1)
            result.push_back(nums[dq.front()]);
    }
    return result;
}
// Time: O(N), Space: O(K)
```

---

### Q33: Find first non-repeating character in a stream

```
Also reported from Cohesity!

class FirstNonRepeating {
    unordered_map<char, int> count;
    queue<char> q;
public:
    char processChar(char c) {
        count[c]++;
        q.push(c);
        
        // Pop chars that are no longer unique
        while (!q.empty() && count[q.front()] > 1)
            q.pop();
        
        return q.empty() ? '\0' : q.front();
    }
};
```

---

### Q34-Q42: More DSA Questions (Commonly Asked)

**Q34: Implement LRU Cache (LeetCode 146)**
```
HashMap + Doubly Linked List. O(1) get and put.
HashMap stores key → DLL node pointer.
DLL maintains usage order (most recent at head).
```

**Q35: Merge K Sorted Lists (LeetCode 23)**
```
Min-heap (priority queue) of size K.
Push heads of all lists → pop min → push its next node.
Time: O(N log K) where N = total elements.
```

**Q36: Find median from data stream (LeetCode 295)**
```
Two heaps: max-heap (lower half) + min-heap (upper half).
Balance heaps: sizes differ by at most 1.
Median = max-heap.top() or average of both tops.
```

**Q37: Design HashMap from scratch**
```
Array of linked lists (chaining).
Hash function: key.hashCode() % capacity
Handle collisions: chaining or open addressing.
Resize when load factor > 0.75 (double table size, rehash).
```

**Q38: Implement a thread-safe bounded blocking queue**
```
Circular buffer + mutex + two condition variables:
  not_full (signal when space available)
  not_empty (signal when data available)
Producer waits on not_full, signals not_empty.
Consumer waits on not_empty, signals not_full.
```

**Q39: Serialize and deserialize a binary tree (LC 297)**
```
Preorder traversal with null markers.
Serialize: "1,2,null,null,3,4,null,null,5,null,null"
Deserialize: Read token, create node, recurse left, recurse right.
```

**Q40: Implement a trie (prefix tree) for autocomplete**
```
Each node: children[26] + isEndOfWord.
Insert: Walk/create nodes for each char.
Search: Walk nodes, check isEndOfWord.
Prefix search: Walk to prefix node, DFS for all words.
```

**Q41: Graph — detect cycle in a directed graph**
```
DFS with 3 colors: White (unvisited), Grey (in progress), Black (done).
If we visit a Grey node → CYCLE!
```

**Q42: Binary Search on rotated sorted array (LC 33)**
```
Modified binary search. Check which half is sorted.
If target is in sorted half → search that half.
Otherwise → search the other half.
```

---

## SECTION D: System Design — Storage/Backup Focus (12 Questions)

### Q43: Design a distributed backup system for enterprise data

```
REQUIREMENTS:
- Backup petabytes of data from 10K+ sources
- Support full, incremental, and differential backups
- RPO < 1 hour, RTO < 4 hours
- Deduplication to save storage
- Encryption at rest and in transit

ARCHITECTURE:
┌───────────┐    ┌──────────────┐    ┌──────────────┐
│ Backup    │───▶│ Ingestion    │───▶│ Dedup Engine │
│ Agents    │    │ Service      │    │ (chunk, hash,│
│(on VMs,   │    │ (gRPC stream)│    │  compare)    │
│ servers)  │    └──────────────┘    └──────┬───────┘
└───────────┘                               │
                                    ┌───────▼───────┐
                                    │ Storage Tier  │
                                    │ ┌─── Hot ────┐│
                                    │ │ SSD/NVMe   ││
                                    │ ├── Warm ────┤│
                                    │ │ HDD        ││
                                    │ ├── Cold ────┤│
                                    │ │ S3/Glacier │││
                                    │ └────────────┘│
                                    └───────────────┘

KEY COMPONENTS:
1. Backup Agent: Runs on source, streams changed blocks via gRPC
2. Metadata Service: Tracks backup catalog (PostgreSQL)
3. Dedup Engine: Variable-length chunking + SHA-256 fingerprinting
4. Storage Tier: Data lifecycle management (hot → warm → cold)
5. Policy Engine: Schedule, retention, compliance rules
6. Coordinator: Job scheduling, parallelism, retry logic

DEDUPLICATION:
- Variable-length chunking (Rabin fingerprinting, ~8KB avg)
- SHA-256 hash per chunk → reference counting
- Only store unique chunks → 10-50x space savings!
```

---

### Q44: Design a Key Management System (KMS) for encryption at rest

```
Envelope encryption pattern:
1. Data Encryption Key (DEK): Unique per backup job, encrypts data
2. Key Encryption Key (KEK): Encrypts the DEK, stored in KMS
3. Master Key: Encrypts KEKs, stored in HSM (Hardware Security Module)

Client → KMS: "Give me an encrypted DEK for backup job 12345"
KMS generates DEK → Encrypts with KEK → Returns encrypted DEK + plaintext DEK
Client uses plaintext DEK to encrypt backup data
Client stores ENCRYPTED DEK alongside backup data
Client DISCARDS plaintext DEK from memory

To decrypt:
Client sends encrypted DEK to KMS → KMS decrypts with KEK → Returns plaintext DEK
```

---

### Q45: Design a distributed file system (like Cohesity SpanFS)

```
SpanFS-like architecture:
- Data distributed across cluster nodes via consistent hashing
- Metadata: Distributed B+Tree or key-value store
- Replication factor: 2 or 3 (configurable per data type)
- Erasure coding for cold data (more space-efficient than replication)

KEY DECISIONS:
1. Block size: 4KB (small files) or 1MB (sequential I/O)
2. Consistency: Linearizable for metadata, eventual for data
3. Failure handling: Node failure → re-replicate affected blocks
4. Tiered storage: NVMe (hot metadata) → SSD → HDD → Cloud
```

---

### Q46-Q54: More System Design Questions

**Q46: Design a data deduplication engine**
```
Variable-length chunking → Hash each chunk → Store unique chunks only.
Challenge: Dedup index (hash → location) must fit in RAM or use bloom filter.
Inline dedup: During write (lower throughput, immediate savings).
Post-process dedup: After write (higher write throughput, delayed savings).
```

**Q47: Design a snapshot system (Copy-on-Write vs Redirect-on-Write)**
```
CoW: On write, copy original block, then modify.
     ✅ Reads from snapshot = fast (original locations)
     ❌ Writes = slower (copy before modify)
RoW: On write, write to new location, update pointer.
     ✅ Writes = fast (no copy needed)
     ❌ Reads from snapshot = may be scattered (fragmentation)
```

**Q48: Design a multi-tenant SaaS backup platform**
```
Tenants share infrastructure but data is isolated.
Namespace isolation + encryption per tenant.
Resource quotas + rate limiting per tenant.
Noisy neighbor prevention via fair scheduling.
```

**Q49: How would you handle data replication across geographic regions?**
```
Async replication for DR (minimize latency impact).
Conflict resolution: Last-write-wins with vector clocks.
Bandwidth optimization: Deduplicate before replicating.
```

**Q50: Design a high-throughput log ingestion pipeline**
```
Agents → Kafka → Flink/Spark → Elasticsearch + S3
Handle 1M events/sec with < 5 second end-to-end latency.
```

**Q51: Design a search/indexing system for backup catalog metadata**
```
PostgreSQL for structured metadata + Elasticsearch for full-text search.
Index: filename, path, size, tags, backup date, retention policy.
```

**Q52: Design a rate limiter for backup API endpoints**
```
Token bucket per tenant in Redis.
Global rate limiter + per-tenant limit.
Graceful degradation: queue excess requests, don't reject.
```

**Q53: Design an alerting and monitoring system for backup infrastructure**
```
Prometheus metrics → Grafana dashboards → PagerDuty alerts.
Key metrics: backup success rate, RPO adherence, storage utilization.
```

**Q54: How would you migrate a monolithic backup application to microservices?**
```
Strangler fig pattern: Route traffic gradually from monolith to new services.
Start with the least-coupled component (e.g., reporting).
Keep shared database initially, then extract service-specific databases.
```

---

## SECTION E: Distributed Systems (10 Questions)

**Q55: Explain CAP theorem with a data protection example**
```
"In our backup metadata store, during a network partition:
 CP: Reject writes to prevent inconsistent catalog → some backups fail
     but we never lose track of what's backed up.
 AP: Accept writes on both sides → risk duplicate backup records
     but operations continue. Resolve conflicts on partition heal."
```

**Q56: How does Raft consensus work?** *(See Chapter 10)*

**Q57: What is split-brain and how do you prevent it?**
```
Quorum-based voting. In a 5-node cluster, only the partition with
3+ nodes can operate. Fencing tokens prevent stale leaders.
```

**Q58: How do you handle hot keys in a distributed system?**
```
1. Shard the hot key across multiple sub-keys
2. Add local cache in front of the distributed store
3. Use read replicas for read-heavy hot keys
4. Rate limit writes to hot keys
```

**Q59: Explain eventual consistency and how you'd handle it in practice**

**Q60: How does consistent hashing work? Why is it important for storage?**

**Q61: What's the difference between synchronous and asynchronous replication?**
```
Sync: Wait for replica ACK before confirming write. Zero data loss, higher latency.
Async: Confirm immediately, replicate in background. Lower latency, risk data loss.
Semi-sync: At least one replica ACKs. Best of both worlds.
```

**Q62: How would you implement a distributed lock?**
```
RedLock algorithm (Redis):
1. Acquire lock on N Redis instances (e.g., 5)
2. If majority (3/5) acquired within timeout → lock granted
3. Release on all instances when done
4. TTL prevents deadlocks (lock auto-expires)

Alternative: ZooKeeper/etcd using ephemeral sequential nodes.
```

**Q63: What is a write-ahead log and why is it critical?**

**Q64: How do you design for failure in a distributed system?**
```
1. Redundancy: N+1 or N+2 for every component
2. Health checks: Liveness and readiness probes
3. Circuit breakers: Prevent cascading failures
4. Retries with exponential backoff + jitter
5. Chaos engineering: Intentionally kill services in staging
6. Graceful degradation: Feature flags to disable non-essential features
```

---

## SECTION F: Operating Systems & Linux (8 Questions)

**Q65: Explain the difference between process and thread**
```
Process: Own address space, heavy context switch (~1ms)
Thread: Shared address space, lighter switch (~100μs)
Goroutine: User-space thread, lightest (~1μs)
```

**Q66: What happens during a context switch?**
```
Save: CPU registers, program counter, stack pointer → PCB/TCB
Restore: Load new process/thread state from PCB/TCB
Cost: TLB flush (process), cache pollution, pipeline flush
```

**Q67: Explain virtual memory, paging, and page faults**
```
Virtual memory: Each process sees contiguous address space.
Pages: 4KB blocks. Virtual pages → physical frames via page table.
Page fault: Access unmapped page → OS loads from disk → huge latency!
TLB: Cache of page table entries for fast translation.
```

**Q68: What are Linux file permissions? Explain chmod, chown.**
```
rwxrwxrwx = user, group, other
chmod 755 file → rwxr-xr-x
chown user:group file → change ownership
```

**Q69: Explain Linux I/O models: blocking, non-blocking, epoll, io_uring**
```
Blocking: read() blocks until data ready. Simple, one thread per connection.
Non-blocking: Returns immediately (-EAGAIN). Must poll repeatedly.
epoll: Kernel notifies when FDs are ready. O(1) per ready FD. Scalable.
io_uring: Async I/O via ring buffers. Zero syscall overhead. Linux 5.1+.

For backup systems: io_uring for high-throughput disk I/O.
```

**Q70: What is mmap and when would you use it in a storage system?**
```
Memory-mapped files: Map file to virtual address space.
Reads/writes become memory access → OS handles paging.
Use: Database buffer pools, reading large files, shared memory IPC.
Caution: Page faults can be unpredictable. Not suitable for all workloads.
```

**Q71: How does TCP work? What's the 3-way handshake?**
```
SYN → SYN-ACK → ACK (connection established)
Flow control: Sliding window, congestion window
Nagle's algorithm: Batch small writes (disable for low latency: TCP_NODELAY)
```

**Q72: What tools do you use to debug performance on Linux?**
```
top/htop: CPU, memory overview
perf: CPU profiling, hardware counters
strace: Trace system calls
ltrace: Trace library calls
iotop: Disk I/O per process
netstat/ss: Network connections
tcpdump/wireshark: Network packet analysis
dmesg: Kernel logs
/proc filesystem: Process info (/proc/PID/status, /proc/meminfo)
```

---

## SECTION G: Microservices, Cloud & DevOps (8 Questions)

**Q73: Explain microservices vs monolith. When would you NOT use microservices?**
```
Don't use microservices when:
- Small team (< 5 developers)
- Simple domain (few features)
- Prototyping / MVP stage
- No DevOps maturity (no CI/CD, monitoring)
```

**Q74: What is a service mesh? How does Istio/Envoy work?**
```
Sidecar proxy (Envoy) alongside each service handles:
mTLS, retries, circuit breaking, tracing, load balancing.
Application code stays clean — networking concerns externalized.
```

**Q75: Explain container orchestration. Why Kubernetes over Docker Swarm?**
```
K8s: Industry standard, rich ecosystem, auto-scaling, rolling updates.
Swarm: Simpler, built into Docker, but fewer features and smaller community.
```

**Q76: What is CI/CD? Describe your ideal pipeline.**
```
1. Push to GitHub → trigger pipeline
2. Lint + format check
3. Unit tests (parallel)
4. Build Docker image (multi-stage)
5. Integration tests (docker-compose)
6. Security scan (Trivy for container vulnerabilities)
7. Push image to registry
8. Deploy to staging (K8s rolling update)
9. Smoke tests on staging
10. Manual approval → production deploy (canary → full)
```

**Q77: What is Infrastructure as Code? Terraform vs Pulumi?**
```
IaC: Define infrastructure in code files, version controlled.
Terraform: HCL (HashiCorp Config Language), declarative, largest ecosystem.
Pulumi: Use real programming languages (Go, Python), imperative.
```

**Q78: Explain AWS services commonly used for backup/storage.**
```
S3: Object storage (hot/warm/cold tiers: Standard, IA, Glacier)
EBS: Block storage for EC2 instances
EFS: Managed NFS file system
DynamoDB: NoSQL for metadata
SQS/SNS: Message queues for job orchestration
Lambda: Serverless functions for event processing
KMS: Key management for encryption
```

**Q79: How does a gRPC service differ from REST in a cloud-native context?**
*(See Chapter 3 for detailed answer)*

**Q80: What is observability? Explain the three pillars.**
```
Logs: Structured JSON, centralized (ELK/Loki)
Metrics: Prometheus timeseries, Grafana dashboards
Traces: Distributed tracing (Jaeger/OpenTelemetry), request flow across services
```

---

## SECTION H: Data Protection Domain (8 Questions)

**Q81: What is RPO and RTO? How do they influence system design?**
```
RPO (Recovery Point Objective): Max acceptable data loss in time.
  RPO = 1 hour → backup at least every hour.
  RPO = 0 → synchronous replication (expensive!).

RTO (Recovery Time Objective): Max acceptable downtime.
  RTO = 4 hours → must restore within 4 hours.
  RTO = 0 → active-active with failover (expensive!).

DESIGN IMPACT:
  Low RPO → Continuous data protection (CDP) or frequent snapshots
  Low RTO → Keep warm standby, pre-staged restore environments
```

**Q82: Explain full, incremental, and differential backups.**
```
FULL: Backs up everything. Large, slow, self-contained.
INCREMENTAL: Only changes since LAST backup. Small, fast,
             but restore needs full + all incrementals in order.
DIFFERENTIAL: Changes since last FULL backup. Larger than incremental,
              but restore only needs full + latest differential.

TYPICAL STRATEGY: Full (weekly) + Incremental (daily)
FOREVER INCREMENTAL: One initial full, then only incrementals.
  Use dedup + synthetic full to reconstruct full backups efficiently.
```

**Q83: What is data deduplication? Explain inline vs post-process.**
```
Dedup: Eliminate duplicate data blocks. Store one copy, reference many.
Inline: Deduplicate during write. Lower write throughput, immediate savings.
Post-process: Write everything, deduplicate later in background.
  Higher write throughput, uses more temporary storage.

Variable-length chunking: Use content-defined boundaries (Rabin fingerprint).
  Content shifts don't invalidate surrounding chunks.
Fixed-length chunking: Simpler but less effective (one insert shifts all chunks).
```

**Q84: How does erasure coding work? When would you use it over replication?**
```
Erasure coding: Split data into K data + M parity fragments.
  Can tolerate M fragment losses.
  Example: RS(6,2) → 6 data + 2 parity = survive any 2 losses.
  Storage overhead: (K+M)/K = 8/6 = 1.33x

Replication (3x): 3 copies. Survives 2 losses. 3x storage.

Erasure coding: Less overhead (1.33x vs 3x), but higher CPU for encode/decode.
Use replication for: Hot data, low-latency requirements.
Use erasure coding for: Cold data, large files, archive storage.
```

**Q85: What is a WORM (Write Once Read Many) storage? Why is it important?**
```
WORM: Data cannot be modified or deleted for a retention period.
Compliance: SEC Rule 17a-4, GDPR, HIPAA require immutable records.
Ransomware protection: Attackers can't encrypt/delete WORM data.
Implementation: Filesystem-level immutability + legal hold policies.
```

**Q86: Explain storage tiering and data lifecycle management.**
```
Tier 0: NVMe/SSD (hot data, recent backups, metadata)
Tier 1: HDD (warm data, 1-month-old backups)
Tier 2: Object storage/Cloud (cold data, archival)
Tier 3: Tape/Glacier (compliance, long-term retention)

Policies automatically move data between tiers based on:
- Last access time
- Retention requirements
- Cost optimization targets
```

**Q87: How do you protect against ransomware in a backup system?**

**Q88: What is Copy-on-Write (CoW) and how is it used in snapshots?**

---

## SECTION I: Debugging & Troubleshooting (5 Questions)

**Q89: A backup job is running 10x slower than normal. How do you diagnose?**
```
1. Check source: Is the source system overloaded? (CPU, disk I/O)
2. Check network: Bandwidth saturation? Latency increase? (iperf, tcpdump)
3. Check backup proxy: CPU bound? Memory pressure? (top, vmstat)
4. Check target storage: Disk full? I/O bottleneck? (iostat)
5. Check dedup engine: Index lookup slow? (cache miss rate)
6. Check for competing workloads: Other backups running? (job scheduler)
7. Check for data changes: Was this a full backup instead of incremental?

TOOLS: top, iostat, iotop, netstat, strace, perf, Grafana dashboards
```

**Q90: You see a memory leak in a Go service. How do you find it?**
```
1. pprof: import _ "net/http/pprof" → http://host:6060/debug/pprof/heap
2. go tool pprof http://host:6060/debug/pprof/heap
3. Look for growing allocations over time
4. Common causes:
   - Goroutine leaks (goroutine that never returns)
   - Unclosed channels, file handles, HTTP response bodies
   - Append-only slices/maps that grow forever
5. go tool pprof /debug/pprof/goroutine → check goroutine count
```

**Q91: A distributed system is experiencing split-brain. What do you do?**

**Q92: Production service is returning occasional 500 errors. Systematic approach?**
```
1. Check error rate trend (Grafana) — is it increasing?
2. Check logs for the specific error message
3. Correlate with recent deployments (was code pushed recently?)
4. Check downstream dependencies (database, cache, external APIs)
5. Check resource usage (CPU, memory, connections)
6. Reproduce in staging if possible
7. Identify root cause → fix → write post-mortem
```

**Q93: How do you use GDB to debug a C++ core dump?**
```
gdb ./my_program core
bt          → Full backtrace (call stack at crash)
frame N     → Switch to frame N
info locals → Print local variables
print var   → Print specific variable
list        → Show source code
thread apply all bt → All threads' backtraces
```

---

## SECTION J: Behavioral & Leadership (7 Questions)

**Q94: Tell me about a time you had to make a difficult technical decision with incomplete information.**
```
STAR:
Situation: Migrating storage backend, two options both had trade-offs.
Task: Choose architecture that scales for 3 years with limited benchmarks.
Action: Built minimal prototypes of both, ran targeted load tests,
        presented data to team with clear trade-off analysis.
Result: Chose option B, scaled 5x over 2 years with zero downtime.
```

**Q95: Describe a time you mentored a junior engineer through a complex problem.**

**Q96: How do you handle disagreements with teammates on technical approaches?**
```
1. Listen fully — understand their perspective
2. Ask clarifying questions (not leading questions)
3. Present data, not opinions ("benchmarks show X is 3x faster")
4. Find common ground — often it's a hybrid solution
5. If deadlocked — propose a time-boxed prototype of both approaches
6. Escalate to tech lead ONLY if absolutely necessary
```

**Q97: Describe a production incident you led the response for.**
```
Structure: Detection → Triage → Mitigation → Root Cause → Prevention
Key: Show calm under pressure, systematic thinking, communication.
```

**Q98: How do you prioritize technical debt vs feature development?**
```
"I allocate 20-30% of each sprint to tech debt. I prioritize
tech debt that blocks feature velocity or creates pager fatigue.
I track tech debt in the backlog with severity labels."
```

**Q99: How have you used AI tools to improve your productivity?**
```
"I use Copilot/Gemini for:
- Boilerplate code generation (50% of test code)
- Code review assistance (catch patterns I might miss)
- Documentation generation (API docs, README)
- Debugging assistance (explain error messages, suggest fixes)
- System design brainstorming (explore alternatives quickly)

I always review and validate AI output — it's an accelerator,
not a replacement for engineering judgment."
```

**Q100: Why do you want to work at Cohesity/Veritas?**
```
COHESITY: "I'm excited about the intersection of distributed systems
and data management. Cohesity's SpanFS and hyperconverged approach
to secondary storage is technically fascinating. I want to work on
problems at petabyte scale with a strong engineering culture."

VERITAS: "With 30+ years in data protection, Veritas has unmatched
domain expertise. I'm excited about the opportunity to modernize
legacy systems with cloud-native architecture while leveraging the
deep enterprise relationships and operational knowledge."
```

---

## 📋 Study Plan

```
┌─────────────────────────────────────────────────────────────────┐
│                    INTERVIEW PREPARATION PLAN                    │
│                                                                  │
│  Week 1-2: C++ & Go fundamentals (Sections A, B)               │
│            Practice LeetCode Medium daily (Section C)            │
│                                                                  │
│  Week 3:   System Design + Data Protection (Sections D, H)     │
│            Read Chapters 1-3 of system design guide             │
│                                                                  │
│  Week 4:   Distributed Systems + OS (Sections E, F)            │
│            Read Chapters 9-10 of system design guide            │
│                                                                  │
│  Week 5:   Microservices + Cloud (Section G)                    │
│            Docker/K8s hands-on (Chapter 4)                      │
│                                                                  │
│  Week 6:   Mock interviews + Behavioral prep (Section J)        │
│            Review entire 100 questions document                 │
│                                                                  │
│  DAILY ROUTINE:                                                  │
│  Morning: 1 LeetCode problem (45 min)                           │
│  Afternoon: Read 1 system design chapter (1 hour)               │
│  Evening: Review 10 questions from this doc (30 min)            │
└─────────────────────────────────────────────────────────────────┘
```

---

*Good luck with your interviews! 🚀*
