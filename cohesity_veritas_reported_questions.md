# Cohesity & Veritas: Examined Interview Deep-Dives
*Target Profile: Senior/Staff Software Engineer (C++ / Golang)*

Below are the deep-dive answers to the precise technical problems reported by candidates who interviewed with the data protection architecture teams at Cohesity and Veritas.

---

## Section 1: Low-Level Storage Design (LLD)

**Q: Design a Multi-tier Cache System (In-memory -> NVMe -> HDD).**
To effectively manage multiple tiers, construct separate Data Maps managed by independent thread pools.
When a cache miss occurs in RAM (L1), fetch from NVMe (L2).
Upon success, execute a "Promote" action: push the data block synchronously to L1 while marking the L2 block safe for background compaction.
Crucially, do not use a global `std::mutex` for the L1 cache. Implement Lock Striping using an array of 16 separate mutexes locked purely by a modulo of the block's hashed key, drastically reducing lock contention across concurrent CPU threads.

**Q: Implement an LRU Cache in C++ without lock contention.**
Use a `std::unordered_map` linking to a `std::list`.
To protect concurrent reads from corrupting the layout, implement a `std::shared_mutex`.
Multiple concurrent readers call `shared_lock` enabling high-throughput simultaneous data fetching.
Write operations call `unique_lock` physically pausing readers only during the microsecond when evicting the LRU tail from the list structure.

---

## Section 2: C++ & Golang Systems Internals

**Q: Explain `lvalue` vs `rvalue` references in C++.**
An `lvalue` has a persistent memory address (like `int x = 5`). An `rvalue` is a temporary object (like `x + 2`).
In storage, moving multi-megabyte payload buffers globally is a bottleneck. By accepting an rvalue reference (`&&`) in a constructor, you invoke Move Semantics. Instead of performing a slow deep physical copy of 100MB of RAM, the code simply steals the underlying memory pointer directly from the ephemeral temporary object, executing the transfer in `O(1)` time.

**Q: In Go, process a 50GB log file without triggering an OOM panic.**
Do not load the entire file into RAM. Use the Pipeline pattern.
Deploy a singular `bufio.Scanner` goroutine executing a read block line-by-line.
Push these sequentially extracted strings into an unbuffered Go Channel.
Deploy a strict bounded Worker Pool (e.g., 16 goroutines matching CPU cores).
The unbuffered channel physically halts the scanner from loading more strings until a worker becomes free, guaranteeing memory usage remains perfectly flat regardless of the 50GB file size.

**Q: Mutex vs Semaphore. How do you resolve a Deadlock in GDB?**
A Mutex provides strictly exclusive access logically bound to the thread that locked it. A Semaphore acts mathematically as a signaling counter managing a pool of identical resources.
To securely debug a deadlock live:
1. Obtain the PID and attach `gdb -p [PID]`.
2. Execute `info threads` to list active thread allocations.
3. Rapidly execute `thread apply all bt` to dump all stack traces.
Find the two core threads structurally halted permanently inside `pthread_mutex_lock()`.

---

## Section 3: Distributed Systems & Resilience

**Q: How do you handle Data Redundancy and High Availability across Geographical sites?**
Implement a multi-master replication topology logically paired with a robust distributed consensus protocol (e.g., Raft).
Configure nodes to replicate mutations asynchronously to distant geographic sites maintaining disaster recovery, while strictly enforcing synchronous Quorum validation (`W + R > N`) locally to maintain strict ACID linearizability. 

**Q: Explain the architecture of a Write-Ahead Log (WAL).**
A database must protect mutations against immediate power failure.
Before mutating live data in unstable RAM, the database natively appends the atomic state change strictly to a sequential, purely append-only persistent WAL physical file.
Sequential disk writes are astronomically faster than random B-Tree disk sector updates. Upon restart after a crash, the engine systematically replays the WAL sequentially to restore complete integrity safely.

---

## Section 4: Algorithmic Complexity

**Q: Detect a cycle in a massively distributed dependency graph representing file backup sequences.**
Convert the backup topology into a Directed Acyclic Graph (DAG) explicitly.
Utilize a Depth First Search (DFS). Assign three distinct state colors to every node during traversal algorithmically:
0: Unvisited
1: Currently Visiting (Active on stack)
2: Completely Validated
If the traversal algorithm attempts to enter a node holding the `1: Currently Visiting` status, a deadly structural cycle inherently exists.
