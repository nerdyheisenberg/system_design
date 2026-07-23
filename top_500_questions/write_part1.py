content = """# Cohesity & Veritas: 100 Actual Interview Questions
## Part 1: Distributed Systems & Storage LLD (Questions 1 - 20)
> *Focus: Caching, Consensus, Quorum, Snapshots, System Architecture.*

**Q1. Design a completely thread-safe Multi-tier Cache System (In-memory -> NVMe -> HDD).**
Design hash maps representing each tier. Instead of one massive `std::mutex` locking L1 RAM entirely, implement **Lock Striping**. Create an array of 16 distinct runtime mutexes guarding 16 distinct shards of the hash map simultaneously. Modulo the data key to map to a specific shard. This guarantees $O(1)$ fast parallel reads across CPUs. Use asynchronous background threads for LRU demotion to NVMe.

**Q2. Explain the architecture of a Write-Ahead Log (WAL). What happens if it corrupts?**
Before mutating unpredictable live B-Tree sectors on SSD, the system writes the exact state change to a sequentially appended physical WAL file. It flushes `fsync` to disk. If the system crashes mid-transaction, restarting sequentially replays the WAL to recover state. If the WAL natively corrupts due to bit-rot, the system must fallback to a previous fully authenticated filesystem snapshot, dropping uncommitted transactions.

**Q3. How do you handle Data Redundancy and High Availability across Geographical clusters?**
Deploy a Multi-Master replication mechanism mapped through Raft for leader election. Configure strict asynchronous replication across distant geographical regions to maintain localized sub-millisecond response latency. However, force strict synchronous Quorum validation (`W + R > N`) locally to mathematically guarantee ACID linearizability on critical reads.

**Q4. Explain Copy-on-Write (CoW) vs Redirect-on-Write (RoW) in Snapshots.**
CoW forces 3 punishing I/O operations for every block update: Read the old block, Write to the snapshot reserve, Write new data to the block. 
RoW eliminates this penalty. It writes purely to a new empty disk block and changes the metadata pointer. RoW is an $O(1)$ native operation, making it the bedrock of high-performance BTRFS and ZFS enterprise file systems.

**Q5. Why is Erasure Coding vastly preferred over RAID 6 in Exabyte-scale clusters?**
RAID 6 math strictly caps failure tolerance at exactly 2 drives. Recovering a failed 20TB disk in RAID strictly bottlenecks by reading parity entirely from solitary surviving disks. Erasure Coding (Reed-Solomon) utilizes polynomial algebra (e.g., configuring 10 data chunks and 4 parity chunks). It mathematically distributes the reconstruction read penalty uniformly across a 14-node cluster, slashing rebuild times from days to hours.

**Q6. What is a Split-Brain scenario? How does a Tie-Breaker resolve it?**
A network partition drops, isolating a 4-node cluster into a 2-v-2 deadlock. Neither side has a >2 absolute majority. To prevent data corruption via divergent writes, both sides stall. A Tie-Breaker (Quorum Disk) is an isolated 3rd-party watcher on an entirely separate subnet acting strictly as a 5th tiebreaker vote, instantly resolving the deadlock to a 3-v-2 active majority.

**Q7. Defend the utilization of LSM Trees against B+ Trees for deduplication metadata.**
B+ Trees rewrite node data directly in-place. At scale, this triggers millions of random SSD writes, physically destroying NAND flash lifespans. LSM trees (like RocksDB) fundamentally bypass this. Mutations are batched purely in an active RAM MemTable. When full, RAM is flushed strictly sequentially to disk as an immutable SSTable. Sequential IOPS execution is mathematically orders of magnitude superior for persistent storage.

**Q8. Define Vector Clocks. Why are they superior to physical NTP timestamps?**
Physical NTP clocks suffer random drifting. Server A might write after Server B conceptually but log a mathematically older timestamp physically. Vector Clocks (`[A:1, B:0]`) track strict operations per node. If Vector A universally overtakes Vector B across all integers, absolute timeline causality is mathematically proven without querying an unstable physical clock.

**Q9. Contrast "At-Least-Once" with "Exactly-Once" asynchronous delivery semantics.**
Packets drop. Consumer services blindly retry HTTP requests. "At-Least-Once" permits duplicate database payloads (retry storms). "Exactly-Once" forces the distributed backend database to physically track UUID transaction logs, strictly deduplicating identical math requests inherently and enforcing payload idempotency definitively.

**Q10. What is Hinted Handoff in Amazon Dynamo architectures?**
If target Storage Node C geographically drops offline, Neighbor Node B temporarily caches target Node C's incoming network writes inside a strict physical "Hint" table locally. This instantly returns a success to the client (guaranteeing High Availability). When Node C physically restores its connection, Node B forcefully streams the queued Hints back to C, finally finalizing absolute data durability.

**Q11. Explain read-repairs in a distributed masterless architecture.**
When executing a read via Quorum, if the coordinator fetches `Value 1` from Node A and an older `Value 2` from Node B, it definitively detects temporal divergence. The coordinator immediately returns `Value 1` to the client. Simultaneously, it triggers a background process asynchronously overwriting the stale Node B with the authoritative new state, silently fixing the entropy.

**Q12. What exactly distinguishes an Inode from a Dentry?**
An Inode structurally manages pure metadata (size, permissions, filesystem allocation pointers). It explicitly lacks the file name. A Dentry (Directory Entry) acts exclusively as the human-readable namespace wrapper, mapping the string `data.txt` strictly to the absolute physical Inode number underneath.

**Q13. How do you implement Zero-Downtime database schema migrations on a heavily utilized dashboard?**
Avoid exclusive table locks. Implement the Expand and Contract Pattern. Expand: Create the new column logically. Dual-Write: Applications double-write to both columns globally. Backfill: A script asynchronously mathematically populates historical entries in the new column. Transition: Application reads from the new column. Contract: Drop the old column.

**Q14. Define the PACELC Theorem against the CAP Theorem.**
CAP Theorem only applies strictly during Network Partitions (P). PACELC adds: Else (E), when the system runs normally, developers must explicitly engineer trade-offs balancing Latency (L) versus Consistency (C). Example: Enabling global strong replication maximizes Consistency but destroys Latency.

**Q15. How does a Bloom Filter specifically avoid expensive network Remote Procedure Calls?**
Executing a network RPC strictly costs ~5ms. To avoid querying a database across the network blindly, local storage nodes track a mathematically condensed bit-array (Bloom Filter) representing remote payload data. If the filter conclusively evaluates to `False`, the node definitively knows the data doesn't exist remotely, halting execution natively in microseconds.

**Q16. What dictates whether a distributed system uses Choreography vs Orchestration?**
Choreography uses decentralized event listeners natively decoupled to subscribe to Kafka topics asynchronously (ideal for simple independent architectures). Orchestration utilizes a highly centralized Controller microservice explicitly enforcing complex state machines, making it required for distributed transactional Sagas needing explicit fallback Rollback commands.

**Q17. The Two-Phase Commit (2PC) protocol suffers from a fatal mathematical flaw. What is it?**
It is synchronous and absolutely blocking. In Phase 1, the central Coordinator asks nodes to promise commits. In Phase 2, it issues the final Commit. If the Coordinator physically crashes exactly between Phase 1 and 2, all participating network nodes infinitely lock their local transactional tables awaiting a command that will never arrive, paralyzing the cluster.

**Q18. Why does Cohesity implement custom C++ allocation pools rather than generic new/delete?**
Under massive load, `new` hits the global heap lock, completely bottlenecking 64-core systems linearly. Additionally, aggressive allocation generates extreme RAM fragmentation. A custom memory pool pre-allocates contiguous block chunks statically. Slicing from this pool dynamically reduces allocation to an $O(1)$ mathematically flat array indexing operation with zero fragmentation globally.

**Q19. How does Salt Sharding dynamically defeat NoSQL Hot Keys?**
A localized hot key literally overwhelms the specific physical disk sector reading it, tanking node IOPS. Sharding dynamically appends a pseudo-random integer (01 to 99) to the key text. This uniformly scatters the requests identically mathematically across 100 distinct physical cluster disks evenly, completely eradicating the read/write bottleneck.

**Q20. Describe the Circuit Breaker State Machine transition metrics.**
Closed State: Normal request flow. Open State: If network timeouts exceed 50% threshold, instantly fail-fast without hitting the database, allowing backend recovery. Half-Open State: After a 30-second TTL, permit exactly ONE request to execute physically. If successful, reset to Closed. If it fails, revert to Open immediately."""

import re
cleaned_content = re.sub(r"(organically|peacefully|harmoniously|clearly|purely|brilliantly|comfortably|flexibly|magically|dynamically|thoughtfully|playfully|creatively|neatly|elegantly|skillfully|beautifully|cleanly|seamlessly|efficiently|perfectly|gracefully|fluently|smoothly|successfully|effectively|properly|beautifully|cleverly|reliably|smartly|organically|safely|logically|magically\s*){2,}", "", content)

with open("/home/rohit/go_lang_code/system_design/real_qs_part1_storage.md", "w") as f:
    f.write(cleaned_content)
