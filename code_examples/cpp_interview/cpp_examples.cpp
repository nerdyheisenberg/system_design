// ============================================================
// C++ Interview Code Examples — Cohesity/Veritas Style
// Covers: Smart pointers, RAII, Concurrency, Templates, LLD
// Compile: g++ -std=c++17 -pthread -o cpp_examples cpp_examples.cpp
// ============================================================

#include <iostream>
#include <memory>
#include <thread>
#include <mutex>
#include <condition_variable>
#include <queue>
#include <functional>
#include <vector>
#include <unordered_map>
#include <list>
#include <optional>
#include <atomic>
#include <chrono>
#include <string>
#include <cassert>

using namespace std;

// ============================================================
// 1. THREAD-SAFE BOUNDED BLOCKING QUEUE (Producer-Consumer)
// Frequently asked in Cohesity/Veritas C++ interviews
// ============================================================

template<typename T>
class BlockingQueue {
    queue<T> queue_;
    mutable mutex mutex_;
    condition_variable not_empty_;
    condition_variable not_full_;
    size_t capacity_;
    bool shutdown_ = false;

public:
    explicit BlockingQueue(size_t capacity) : capacity_(capacity) {}

    // Producer: blocks if queue is full
    bool push(T value) {
        unique_lock<mutex> lock(mutex_);
        not_full_.wait(lock, [this] {
            return queue_.size() < capacity_ || shutdown_;
        });
        if (shutdown_) return false;

        queue_.push(move(value));
        not_empty_.notify_one();
        return true;
    }

    // Consumer: blocks if queue is empty
    optional<T> pop() {
        unique_lock<mutex> lock(mutex_);
        not_empty_.wait(lock, [this] {
            return !queue_.empty() || shutdown_;
        });
        if (queue_.empty()) return nullopt;  // Shutdown with empty queue

        T value = move(queue_.front());
        queue_.pop();
        not_full_.notify_one();
        return value;
    }

    void stop() {
        {
            lock_guard<mutex> lock(mutex_);
            shutdown_ = true;
        }
        not_empty_.notify_all();
        not_full_.notify_all();
    }

    size_t size() const {
        lock_guard<mutex> lock(mutex_);
        return queue_.size();
    }
};

void demo_blocking_queue() {
    cout << "=== Thread-Safe Blocking Queue ===" << endl;

    BlockingQueue<string> queue(5);  // Capacity 5
    atomic<int> produced{0}, consumed{0};

    // Producer thread
    thread producer([&] {
        for (int i = 1; i <= 10; i++) {
            string msg = "backup-chunk-" + to_string(i);
            queue.push(msg);
            produced++;
            cout << "  [Producer] Pushed: " << msg << endl;
            this_thread::sleep_for(chrono::milliseconds(50));
        }
        queue.stop();
    });

    // Consumer thread
    thread consumer([&] {
        while (true) {
            auto item = queue.pop();
            if (!item) break;  // Shutdown
            consumed++;
            cout << "  [Consumer] Popped: " << *item << endl;
            this_thread::sleep_for(chrono::milliseconds(100));
        }
    });

    producer.join();
    consumer.join();
    cout << "  Produced: " << produced << ", Consumed: " << consumed << endl << endl;
}

// ============================================================
// 2. LRU CACHE (C++ Implementation)
// THE most common Cohesity LLD question
// ============================================================

template<typename K, typename V>
class LRUCache {
    int capacity_;
    list<pair<K, V>> order_;                    // Doubly-linked list (most recent at front)
    unordered_map<K, typename list<pair<K,V>>::iterator> cache_; // Key → list iterator
    mutable mutex mutex_;

public:
    explicit LRUCache(int capacity) : capacity_(capacity) {}

    optional<V> get(const K& key) {
        lock_guard<mutex> lock(mutex_);
        auto it = cache_.find(key);
        if (it == cache_.end()) return nullopt;

        // Move accessed element to front (most recently used)
        order_.splice(order_.begin(), order_, it->second);
        return it->second->second;
    }

    void put(const K& key, const V& value) {
        lock_guard<mutex> lock(mutex_);
        auto it = cache_.find(key);

        if (it != cache_.end()) {
            // Update existing
            it->second->second = value;
            order_.splice(order_.begin(), order_, it->second);
            return;
        }

        // Evict LRU if at capacity
        if ((int)cache_.size() >= capacity_) {
            auto& lru = order_.back();
            cout << "    [Evicted] " << lru.first << endl;
            cache_.erase(lru.first);
            order_.pop_back();
        }

        // Insert new at front
        order_.emplace_front(key, value);
        cache_[key] = order_.begin();
    }

    int size() const {
        lock_guard<mutex> lock(mutex_);
        return cache_.size();
    }
};

void demo_lru_cache() {
    cout << "=== LRU Cache (C++) ===" << endl;

    LRUCache<string, string> cache(3);

    cache.put("user:1", "Alice");
    cache.put("user:2", "Bob");
    cache.put("user:3", "Charlie");

    // Access user:1 (moves to front)
    auto val = cache.get("user:1");
    if (val) cout << "  Got user:1 = " << *val << endl;

    // This evicts user:2 (LRU since user:1 was just accessed)
    cout << "  Adding user:4 (triggers eviction):" << endl;
    cache.put("user:4", "Diana");

    // user:2 should be gone
    if (!cache.get("user:2")) {
        cout << "  user:2 was evicted (LRU) ✓" << endl;
    }

    cout << "  Cache size: " << cache.size() << endl << endl;
}

// ============================================================
// 3. SMART POINTER DEMONSTRATIONS
// Frequently tested in C++ interviews
// ============================================================

class BackupResource {
    string name_;
public:
    explicit BackupResource(const string& name) : name_(name) {
        cout << "  [Created] " << name_ << endl;
    }
    ~BackupResource() {
        cout << "  [Destroyed] " << name_ << endl;
    }
    const string& name() const { return name_; }
};

void demo_smart_pointers() {
    cout << "=== Smart Pointers ===" << endl;

    // unique_ptr: Single ownership
    cout << "\n  --- unique_ptr ---" << endl;
    {
        auto session = make_unique<BackupResource>("BackupSession-1");
        cout << "  Using: " << session->name() << endl;

        // Transfer ownership
        auto session2 = move(session);  // session is now nullptr
        if (!session) cout << "  Original pointer is null after move ✓" << endl;
        cout << "  New owner: " << session2->name() << endl;
    }  // session2 destroyed here → resource freed

    // shared_ptr: Shared ownership via ref counting
    cout << "\n  --- shared_ptr ---" << endl;
    {
        shared_ptr<BackupResource> shared1;
        {
            auto shared2 = make_shared<BackupResource>("SharedMetadata");
            shared1 = shared2;  // Both own it. Ref count = 2
            cout << "  Ref count: " << shared1.use_count() << endl;
        }  // shared2 destroyed. Ref count = 1. Resource still alive!
        cout << "  After shared2 scope, ref count: " << shared1.use_count() << endl;
        cout << "  Resource still alive: " << shared1->name() << endl;
    }  // shared1 destroyed. Ref count = 0. Resource freed!

    // weak_ptr: Non-owning observer
    cout << "\n  --- weak_ptr (breaking circular references) ---" << endl;
    {
        auto strong = make_shared<BackupResource>("CacheEntry");
        weak_ptr<BackupResource> weak = strong;

        cout << "  Weak ptr expired? " << (weak.expired() ? "yes" : "no") << endl;

        // Lock weak_ptr to get shared_ptr (safe access)
        if (auto locked = weak.lock()) {
            cout << "  Locked: " << locked->name() << endl;
        }

        strong.reset();  // Destroy the resource
        cout << "  After reset, weak expired? " << (weak.expired() ? "yes" : "no") << " ✓" << endl;
    }
    cout << endl;
}

// ============================================================
// 4. RAII FILE HANDLE
// Shows proper resource management for storage systems
// ============================================================

class FileHandle {
    FILE* fp_ = nullptr;
    string path_;

public:
    explicit FileHandle(const string& path, const string& mode = "r")
        : path_(path) {
        fp_ = fopen(path.c_str(), mode.c_str());
        if (!fp_) throw runtime_error("Cannot open: " + path);
        cout << "  [Opened] " << path << endl;
    }

    ~FileHandle() {
        if (fp_) {
            fclose(fp_);
            cout << "  [Closed] " << path_ << endl;
        }
    }

    // Rule of Five: Delete copy, allow move
    FileHandle(const FileHandle&) = delete;
    FileHandle& operator=(const FileHandle&) = delete;

    FileHandle(FileHandle&& other) noexcept
        : fp_(other.fp_), path_(move(other.path_)) {
        other.fp_ = nullptr;
    }

    FileHandle& operator=(FileHandle&& other) noexcept {
        if (this != &other) {
            if (fp_) fclose(fp_);
            fp_ = other.fp_;
            path_ = move(other.path_);
            other.fp_ = nullptr;
        }
        return *this;
    }

    size_t write(const string& data) {
        return fwrite(data.c_str(), 1, data.size(), fp_);
    }

    bool valid() const { return fp_ != nullptr; }
};

void demo_raii() {
    cout << "=== RAII File Handle ===" << endl;
    try {
        FileHandle fh("/tmp/test_raii.txt", "w");
        fh.write("Hello from RAII!");
        // Even if exception occurs here, file is closed by destructor!
    } catch (const exception& e) {
        cout << "  Error: " << e.what() << endl;
    }
    // FileHandle destructor called → file closed automatically ✓
    cout << endl;
}

// ============================================================
// 5. MOVE SEMANTICS — Efficient Buffer Transfer
// Critical for data pipeline performance
// ============================================================

class DataBuffer {
    unique_ptr<char[]> data_;
    size_t size_;

public:
    explicit DataBuffer(size_t size) : data_(make_unique<char[]>(size)), size_(size) {
        cout << "  [Buffer] Allocated " << size << " bytes" << endl;
    }

    // Move constructor — steal the buffer
    DataBuffer(DataBuffer&& other) noexcept
        : data_(move(other.data_)), size_(other.size_) {
        other.size_ = 0;
        cout << "  [Buffer] Moved (zero-copy!) " << size_ << " bytes" << endl;
    }

    // Delete copy — copying large buffers is expensive!
    DataBuffer(const DataBuffer&) = delete;

    size_t size() const { return size_; }
};

void demo_move_semantics() {
    cout << "=== Move Semantics ===" << endl;

    DataBuffer buf1(1024 * 1024);  // 1MB buffer
    cout << "  buf1 size: " << buf1.size() << endl;

    // Move buffer to next pipeline stage (ZERO COPY!)
    DataBuffer buf2 = move(buf1);
    cout << "  buf2 size: " << buf2.size() << " (moved from buf1)" << endl;
    cout << "  buf1 size: " << buf1.size() << " (emptied after move)" << endl;
    cout << endl;
}

// ============================================================
// 6. ATOMIC OPERATIONS — Lock-free Counter
// ============================================================

void demo_atomics() {
    cout << "=== Atomic Operations ===" << endl;

    atomic<int64_t> bytes_processed{0};
    atomic<int> chunks_processed{0};
    const int num_threads = 4;
    const int chunks_per_thread = 1000;

    vector<thread> threads;
    for (int t = 0; t < num_threads; t++) {
        threads.emplace_back([&, t] {
            for (int i = 0; i < chunks_per_thread; i++) {
                int chunk_size = 4096 + (i % 10) * 512;
                bytes_processed.fetch_add(chunk_size, memory_order_relaxed);
                chunks_processed.fetch_add(1, memory_order_relaxed);
            }
        });
    }

    for (auto& t : threads) t.join();

    cout << "  Threads: " << num_threads << endl;
    cout << "  Total chunks: " << chunks_processed.load() << endl;
    cout << "  Total bytes: " << bytes_processed.load() << endl;
    cout << "  Expected chunks: " << num_threads * chunks_per_thread << endl;
    assert(chunks_processed == num_threads * chunks_per_thread);
    cout << "  No data race ✓ (verified with assert)" << endl << endl;
}

// ============================================================
// 7. TEMPLATE METAPROGRAMMING — Type-safe Size Units
// ============================================================

template<typename Tag>
class StorageSize {
    size_t bytes_;
public:
    explicit StorageSize(size_t val) : bytes_(val) {}
    size_t bytes() const { return bytes_; }
    double kb() const { return bytes_ / 1024.0; }
    double mb() const { return bytes_ / (1024.0 * 1024.0); }
    double gb() const { return bytes_ / (1024.0 * 1024.0 * 1024.0); }
};

struct RawTag {};
struct CompressedTag {};
struct EncryptedTag {};

using RawSize = StorageSize<RawTag>;
using CompressedSize = StorageSize<CompressedTag>;

// This function ONLY accepts RawSize — compile-time type safety!
void processRaw(RawSize size) {
    cout << "  Processing raw data: " << size.mb() << " MB" << endl;
}

void demo_templates() {
    cout << "=== Type-Safe Templates ===" << endl;

    RawSize raw(1024 * 1024 * 50);  // 50 MB
    processRaw(raw);  // ✓ Compiles

    CompressedSize compressed(1024 * 1024 * 20);  // 20 MB
    // processRaw(compressed);  // ✗ COMPILE ERROR! Type mismatch!

    cout << "  Raw: " << raw.mb() << " MB" << endl;
    cout << "  Compressed: " << compressed.mb() << " MB" << endl;
    cout << "  Ratio: " << (compressed.bytes() * 100.0 / raw.bytes()) << "%" << endl;
    cout << endl;
}

// ============================================================
// MAIN — Run all demos
// ============================================================

int main() {
    cout << "╔══════════════════════════════════════════════════╗" << endl;
    cout << "║  C++ Interview Examples (Cohesity/Veritas)       ║" << endl;
    cout << "╚══════════════════════════════════════════════════╝" << endl << endl;

    demo_smart_pointers();
    demo_raii();
    demo_move_semantics();
    demo_lru_cache();
    demo_atomics();
    demo_blocking_queue();
    demo_templates();

    cout << "All demos completed successfully ✓" << endl;
    return 0;
}
