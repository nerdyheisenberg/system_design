# Cohesity & Veritas: The 100 Ultimate Questions

> Compiled for Senior/Staff (C++/Golang) architecture roles focusing on storage, concurrency, and real-time scaling limits.


## Part 1: Storage LLD & Distributed Systems

**Question 1. Design a multi-tier Cache.**
Implement an array of distinct mutexes to guard separate cache shards. This enables parallel concurrent reads across CPUs without blocking. Demote stale blocks down to SSD drives upon reaching threshold limits using an asynchronous LRU background thread.

**Question 2. Explain Write-Ahead Logging architectures.**
The state change must commit to sequential physical disk logs before updating volatile RAM. In a crash, restarting replays this log to repair the database state to perfect consistency. Sequential disk writes are faster than random B-Tree insertions.

**Question 3. Handle Geographic replication latency.**
Use asynchronous consensus across regions to ensure fast local response times. Combine this with strict synchronous quorum operations during local reads (W + R > N) to guarantee ACID linearizability is maintained during network partitions.

**Question 4. Difference between Copy on write and Redirect on write.**
Copy demands three distinct IO operations: reading the original block, writing to a reserve, then updating. Redirect just writes the new payload to an empty disk sector and shifts the pointer, making the operation $O(1)$ immediate.

**Question 5. Erasure Coding over RAID6.**
RAID caps failures at two absolute disks. Erasure coding utilizes polynomial math (e.g., 10 data chunks, 4 parity chunks) to scatter data across the cluster. If three drives fail, rebuild times are minutes instead of days because all surviving nodes share the read load.

**Question 6. What happens during Split Brain?**
A network partition bisects a 4-node cluster. Neither half commands a true majority (>2). Both halves stall and block incoming writes to prevent data divergence. A tie-breaker quorum disk acts as the fifth vote to restore availability to the 3-node segment.

**Question 7. Why LSM Trees vs B Trees?**
B Trees update records in place, triggering random write IO on SSD drives, killing NAND flash lifespans. LSM trees batch operations in a RAM MemTable, flushing immutable sequential SSTables to disk.

**Question 8. Vector Clocks vs NTP physical clocks.**
Physical clocks drift over time causing false overwrites. Vector mathematical integers track operations per node (e.g. NodeA:2, NodeB:1). If a vector supersedes another, absolute event causation is proven without querying unstable physical timestamps.

**Question 9. At Least Once vs Once messaging.**
Networks drop requests causing consumers to retry. At-least-once messaging yields duplicate payloads. -once messaging forces a backend check against a request ID UUID table to drop massive duplicate retry bursts.

**Question 10. Dynamo Hinted Handoff usage.**
A storage node crashes. A neighbor caches the incoming requests and buffers them in a precise 'Hint' table. When the dead node restarts, the neighbor pipelines the buffer back to ensure completeness without dropping the client's write.

**Question 11. Cassandra Read Repair background processes.**
A coordinator detects temporal divergence between two replica nodes during a read. The coordinator returns the newest value to the client, then signals an asynchronous background operation to overwrite and repair the stale data node.

**Question 12. Inodes against Dentries.**
An Inode manages structural metadata like permissions, file size, and physical sector tracking blocks on the disk. A Dentry maps human-readable text strings onto the integer Inode value.

**Question 13. Zero downtime schema upgrades.**
Use the Expand and Contract pattern to avoid exclusive table locks. Add a new database column. Double write application state to both columns. Backfill historical records via background script. Delete the old column.

**Question 14. PACELC compared to CAP.**
CAP handles strict partition operations. PACELC states that under standard normal operations (Else), architects must trade off between Latency and Consistency constraints (e.g., global replication kills latency).

**Question 15. Bloom filters in remote procedure calls.**
Executing full network queries forces massive 5ms penalties. Storage servers track remote keys via local compacted bit arrays. If the bit array evaluates to false, the network call is aborted in microseconds.

**Question 16. Choreography vs Orchestration patterns.**
Choreography decoupled microservices act subscribing to event streams. Orchestration forces a centralized controller to manage complex transactional rollback steps for distributed sagas like order processing.

**Question 17. Two Phase Commit death scenarios.**
The coordinator requests commit promises (Phase 1), then issues the final commit (Phase 2). If the coordinator drops offline in between these acts, all nodes hold permanent transaction table locks.

**Question 18. Custom slab allocation in C++.**
Calling standard `malloc` hits the global heap lock, bottlenecking 64-core systems. Aggressive allocation triggers severe RAM fragmentation. Slab pools pre-allocate fixed size contiguous buffers, turning assignments into $O(1)$ indexing ops.

**Question 19. Salt sharding architecture.**
Hot keys dominate specific disk sectors creating IO bottlenecks. Appending a random integer suffix (01 to 99) distributes the heavy requests across the entire physical disk array, solving the bottleneck.

**Question 20. Circuit Breaker internal logic.**
When error rates breach threshold metrics (e.g. 50%), the breaker transitions Open, failing fast to spare the dying backend. After timeout, Half-Open permits one test request to verify backend health recovery before closing.


## Part 2: C++ & Memory Safety

**Question 21. Shared pointer increment overhead.**
The control block forces an atomic instruction (`lock xadd`) which synchronizes all hardware caches CPU-wide. This causes intense cache line bouncing that degrades IO systems. Using raw pointers in scope fixes this.

**Question 22. Eliminating False Sharing.**
Two unrelated variables sit on the same 64-byte hardware cache line. Updating one invalidates both. Padding the memory locations via explicit `alignas(64)` commands pushes them onto distinct hardware blocks.

**Question 23. Valgrind vs AddressSanitizer.**
Valgrind runs code inside an expensive virtual machine imposing a severe 30x penalty. ASan instruments binaries at the compiler level. ASan catches hyper-fast heap use-after-free issues during intense tests with just 2x overhead.

**Question 24. Priority Inversion scenarios.**
A medium priority thread preempts a low priority thread holding a lock that a high priority thread needs. The robust OS fixes this via Priority Inheritance, boosting the low thread so it drops the lock fast.

**Question 25. Unique lock vs Lock guard.**
`std::lock_guard` is strict RAII that locks on constructor and unlocks on destruction. `std::unique_lock` affords manual `unlock()` commands and deferred acquisition logic for complex state machine branching.

**Question 26. 24/7 Daemon memory fragmentation.**
Continuous running scatters chunks across the heap. Large monolithic allocations fail despite high total free RAM. The OS crashes the app via an OOM exception. Custom slab allocators or `jemalloc` circumvent this issue.

**Question 27. Segfault vs Stack overflow.**
Segfaults trigger when attempting dereferencing of null or unmapped memory regions. Infinite recursion stacks burst through the UNIX 8MB frame limit, throwing a stack overflow exception and crashing the thread.

**Question 28. Hardware memory barrier utilization.**
Processors reorder instructions to boost pipeline speeds. In threading, a core might commit flags to RAM while buffering payloads. Barriers mandate pipeline commit stalls to enforce cross-thread visibility constraints.

**Question 29. RAII resource acquisition in C++.**
System objects map resources like TCP sockets to their local stack lifespan. When the execution block ends via return or exception, the compiler triggers the destructor to close the socket constraint.

**Question 30. The volatile keyword misunderstanding.**
`volatile` prevents compilers from caching variable reads inside internal CPU registers. Programmers assume it synchronizes across threads. It fails to emit hardware memory barriers, providing zero lock-free concurrency guarantees.

**Question 31. Virtual destructors required in base classes.**
Calling `delete` on a polymorphic pointer to a base class object missing a virtual destructor forces the compiler to skip the derived destructor. This leaks allocated derived properties.

**Question 32. Under extreme scale pointers versus references.**
Compilers synthesize references as constant pointers underneath the hood. References mandate safer code structures because they forbid null assignments and cannot rebind their target definitions post-initialization.

**Question 33. Placement new optimization.**
Standard heap allocations invoke deep kernel delays. `Placement new` circumvents this by carving out objects within a giant pre-allocated static character buffer array, bringing allocation to $O(1)$.

**Question 34. Virtual table dispatch overhead.**
Objects utilizing polymorphism carry a hidden `vptr` pointing to an operational dispatch array. Evaluating this pointer forces CPU branch prediction misses that flush hardware pipeline states.

**Question 35. Std atomic guarantees.**
Atomic variables ensure read and write access remains indivisible against CPU instruction sets. They operate lock-free, avoiding heavy OS context switches inherent to standard mutex locking features.

**Question 36. Condition Variables in multithread pools.**
Threads execute a sleep command while retaining the target mutex lock state. An atomic threshold change triggers a wake signal, bringing the thread back online to process the job queue.

**Question 37. Catching memory leaks in production.**
Applications utilize leak sanitizer flags during robust load testing to dump allocated metrics., one could trace `mallinfo()` glibc metric functions to inspect live buffer boundaries.

**Question 38. Move semantics impact.**
Passing multi-megabyte memory buffers via value triggers slow deep copies. Rvalue reference logic (`&&`) inside constructors steals the original pointer address, dropping operations down to constant time.

**Question 39. Constexpr runtime elimination.**
Marking functions with `constexpr` forces the C++ compiler to execute the mathematical sequences prior to building the binary. The executing application runs faster by bypassing calculations.

**Question 40. Deadlocks traversing graphs with mutexes.**
Threads acquire graph node locks out of standard specific ordering protocols. They block each other forming a strict circular wait. Enforcing strict lock acquisition alphabetical ordering terminates all deadlocks.


## Part 3: Golang Concurrency & Internals

**Question 41. Go scheduler abstraction over OS threads.**
Kernel threads require megabytes of static memory and context switching triggers TLB loss. Go utilizes an M:N User-Space scheduler routing millions of 2KB goroutines onto a small logical pool of machine threads.

**Question 42. Resolving goroutine leaks inside HTTP engines.**
Goroutines awaiting blocked network channels are never garbage collected, exhausting RAM. Developers must enforce context cancellation signals. Parent routines execute `defer cancel()` to terminate stuck children.

**Question 43. Escape analysis thresholds.**
The compiler decides if variables fit on the fast stack. Returning pointers across function scopes guarantees variables escape to the complex heap. Heap proliferation triggers harsh Stop-The-World garbage sweeps.

**Question 44. Blocking syscall execution inside Go.**
Standard IO blocks the OS machine thread. The Go scheduler detects this and detaches the thread from its logical processor. It spawns a fresh OS thread to execute the surviving goroutines.

**Question 45. Buffered channel behavior versus unbuffered.**
Unbuffered channels enforce absolute execution synchronization. The sender pauses until the receiver connects. Buffered limits allow the sender to push N payloads before pausing.

**Question 46. Generating CPU flame graphs.**
Developers import the standard `net/http/pprof` package into the HTTP router. Profiling requests return visual traces detailing which function scopes consume specific CPU millisecond counts.

**Question 47. Concurrent map write panics.**
Go forbids concurrent unauthorized writers to maps. Simultaneous writers without a mutex trigger a hard panic that crashes the application binary. Utilize `sync.Map` for parallel manipulation.

**Question 48. Race condition detection strategies.**
Multithreaded operations mutating a single variable corrupt the integer value over time without explicit boundaries. Running the Go test suite utilizing the `-race` flag tags precise memory boundary violations.

**Question 49. Sync waitgroup patterns for worker arrays.**
To parallelize processing, an application increments a `sync.WaitGroup` integer. Goroutines execute specific segments. The primary thread waits pending all workers decrementing the status integer to zero via `wg.Done()`.

**Question 50. Sync pool optimizations for JSON encoders.**
Parsing structs shreds heap allocations. The `sync.Pool` retaining structure preserves allocated structs from prior HTTP requests. Recycling these buffers slashes the garbage collector load down.

**Question 51. CGO invocation delays.**
Calling standard C code from Go functions disables the scheduler across that specific thread. This induces an explicit context switch penalty that throttles extreme IO performance system constraints.

**Question 52. Defer statement limitations inside for loops.**
`defer` pushes execution paths onto a stack. A loop traversing thousands of elements pushes thousands of commands. These commands trigger only upon complete function exit, causing massive memory spikes.

**Question 53. Interface struct implementation verification.**
Developers assign a dummy pointer of the struct to the explicit interface variable utilizing an underscore (`var _ Interface = (*Struct)(nil)`). This forces compiler validation prior to runtime.

**Question 54. Nil channel runtime repercussions.**
Transmitting or retrieving data to explicit nil channels halts that goroutine forever. Utilizing select statements wrapping the channel protects against infinite unresolvable program freezes.

**Question 55. Empty struct applications.**
An empty struct (`struct{}`) consumes zero bytes of RAM. Mapping key strings to an empty struct simulates an ultra-fast boolean mathematical Hash Set without allocating heavy integers.

**Question 56. GOMAXPROCS configuration limits.**
This explicit integer defines how many machine OS threads the scheduler targets for concurrent user-code execution. Developers align this integer to literal CPU hardware core limits.

**Question 57. Slice append capacity doubling mechanisms.**
When an `append` command breaches mathematical slice boundaries, Go provisions a massive contiguous RAM array doubling the previous dimensions. It copies the old memory across, inducing microsecond pauses.

**Question 58. Empty interface parameters.**
The empty interface (`interface{}`) implements zero specific methods. Therefore every single type matches the interface parameter. This enables functions to ingest any data object mimicking generic boundaries.

**Question 59. Time ticker leakage.**
Deploying infinite loop background tickers (`time.Tick`) without executing respective stop commands strands the timer objects in RAM forever. deferring stop commands eradicates the leakage problem.

**Question 60. Handling pipeline panics.**
Uncaught runtime panics obliterate the parent application. Defer statements deploying a `recover()` command inside specific goroutine functions trap and convert panics into standard error logs.


## Part 4: DSA & Algorithmic Complexities

**Question 61. Maintain median from a trillion integers.**
Deploy two balancing priority queues. The max-heap stores the lower partition. The min-heap stores the upper partition. Rebalance capacities when numerical differences exceed unity for $O(1)$ lookups.

**Question 62. Merge hundreds of sorted log files.**
Insert the initial index element from all file arrays into a Min-Heap. Extract the smallest result into the buffer while substituting the element with the subsequent value from that specific origin string array.

**Question 63. Graph duplication via recursion.**
Instantiate a Deep First Search approach combined with a Hash Map state tracker. Ensure prior visited nodes route to their novel twin copy to forestall infinite traversal loops.

**Question 64. Detect cyclic redundancies inside Directed graphs.**
Implement Kahn's Topological Algorithm. Track inbound edge counts across all vertices. If processed vertex execution counts mismatch the absolute integer node count, cyclic corruption dominates the design.

**Question 65. Quick select uncovers Kth targets.**
Instead of sorting the entire subset in $O(N \log N)$, pivot the target selection integer array via Hoare's partitioning sequence. Discard irrelevant array quadrants to lock the Kth pivot inside linear time benchmarks.

**Question 66. Trie prefix trees handle IP subnets.**
Construct structured node objects possessing subsequent 256 child references equating to potential routing byte pathways. Boolean terminal designations confirm absolute IP path matching successes.

**Question 67. Rate limiting token buckets.**
Grant execution tokens across a bucket tracking interface against the UNIX timestamp. Subtract tokens during requests while replenishing stock according to quota strict configurations.

**Question 68. Determine longest unique character sequence.**
Construct an extending sliding interval boundary. When a letter matches previous internal indices, constrict the trailing edge position until the duplicated string segment vanishes.

**Question 69. Find smallest integer unseen in unsorted list.**
Iterate over positive dynamic elements, swapping values to indices corresponding to numerical integers. A subsequent pass determines the missing integer based upon positional mismatch constraints.

**Question 70. Construct an LRU eviction schema.**
Fuse an unordered map reference architecture mapping key values pointing to physical nodes residing deep within a strict doubly linked list interval. This ensures constant time operations.

**Question 71. Binary searching rotated server identifiers.**
Calculate specific midpoints in the array subset. Determine which hemisphere maintains numerical adherence criteria prior to restricting the searching boundaries further.

**Question 72. Evaluate maximal substring accumulation sums.**
Utilize Kadane's dynamic approach. Produce a running sum accumulator while traversing the algorithmic components. Reposition accumulator boundaries to zero whenever negative saturation limits occur.

**Question 73. Merge overlapping time range schedules.**
Enact an ascending sort procedure regarding start periods. Traverse sequential dynamic ranges merging boundary endpoints whenever chronological sequence spans overlap architectural boundaries.

**Question 74. Detect tree minimum common ancestors.**
Explore recursive internal paths extending to targeted children points. Unveil intersecting positions assessing matching origins stemming from initial structural physical genesis locations.

**Question 75. Execute parallel binary searches for file boundaries.**
Distribute the logarithmic subset boundary calculations amongst independent machine threading routines. Recombine binary validation indicators toward global strict synchronization checks.

**Question 76. Level order BFS search mechanisms.**
Implement standard FIFO queue arrays injecting root origins. Process nodes popping logical boundaries until all sibling level structural elements pass examination queues.

**Question 77. Validate valid bracket closing intervals.**
Utilize standard rear-loaded stack collections. Push commencing bracket mathematical symbols. Evaluate ending bracket pairs against peak elements prior to stack removal maneuvers.

**Question 78. Compute edit distances via matrix paths.**
Provision a two-dimensional coordinate architecture matrix evaluating tracking addition, substitution and removal modification action counts across subsequent string matrix parameters.

**Question 79. Serialize complete N-ary node branching trees.**
Deploy a preorder route traversal generating character string values. Incorporate a sentinel null symbol mathematical notation ensuring decoding routines discern leaf termini boundaries.

**Question 80. Extract distinct graph islands across coordinate planes.**
Discover individual coordinate binary ones triggering expansive deep DFS searches wiping adjoining terrain vectors mapping back toward state zero oceanic conditions to catalog landmass elements.


## Part 5: Staff-Level Behavioral & Production

**Question 81. STAR strategy fixing a cache stampede outage.**
I built a caching tier to buffer database network loads. Static expiration timers triggered precise synchronous cache invalidation. A massive herd crushed the database tier. I injected mathematical physical jitter algorithms dispersing expiration windows.

**Question 82. Choosing C++ over Go constraints.**
Remove team bias via metric data benchmarking. Assign engineers extreme load testing tasks mapping critical IO paths across both languages. Data validation confirms explicit GC stalls render Go non-viable for sub-millisecond limits.

**Question 83. Managing absurd stakeholder deadlines.**
Develop extreme tradeoff matrix documents outlining MVPs alongside full feature launch charts. Present quantitative choices to stakeholders forcing strict decisions regarding feature subtraction versus missed project timelines.

**Question 84. Local AI deployment over public LLMs.**
Transmitting enterprise scale code into public learning nodes destroys IP NDAs. Implement strict air gapped GPU server architectures running localized internal models ensuring complete compliance during code review cycles.

**Question 85. Diagnosing extreme network degradation alerts.**
Freeze environment code deployments avoiding state mutation. Isolate metrics identifying localized node degradation constraints. Launch packet sniffing network metrics isolating flaws. Reroute DNS pathways prior to fixing node configurations.

**Question 86. Routing around API blocks from adjacent teams.**
Ascertain critical integration timing dependencies early during agile planning. Direct local teams toward constructing JSON internal stubs modeling API schema interactions. Proceed software paths decoupling downstream limitations.

**Question 87. Taming extreme monolithic tech debt limits.**
Halt massive aggressive system rewrite campaigns. Deploy secure Strangler Fig architectural microservice proxies intercepting traffic from specific core APIs. Delete monolithic elements upon achieving proxy integration validation.

**Question 88. Automating extreme zero defect coding protocols.**
Extinguish human peer code review requirements assessing formatting or memory logic leakages. Integrate rigorous CI/CD pipeline gates deploying syntax format checking and AddressSanitizer tests imposing strict metric coverage floors.

**Question 89. Running a post mortem after database purges.**
Enforce blameless retrospective meetings analyzing specific root sequence causes. Determine environmental security deficiencies granting execute commands deleting tables absent protective checks rather than pursuing employee terminations.

**Question 90. Communicating critical feature timeline slips.**
Ascertain risk factors months prior to projected release dates. Engage product managers displaying factual tracking matrix diagrams showcasing insufficient engineering logic resources. Remove non-critical scope preserving core application deployment.

**Question 91. Resolving senior engineer architectural conflicts.**
Assemble isolated engineering teams inside design environments utilizing explicit whiteboard structural mapping systems. Outline specific architectural dependencies isolating points of friction. Delegate prototyping tasks supplying execution metrics guiding definitive architectural closure.

**Question 92. Responding to sudden unapproved scope creep.**
Document unapproved structural requirements highlighting specific internal engineering delays. Provide product teams documentation displaying explicit launch timeline extensions regarding inclusion factors. Obtain formal approvals validating modified timeline trajectories.

**Question 93. Mentoring struggling junior remote engineers.**
Identify knowledge logic deficiencies early within standard deployment cycles. Establish strict remote screen pair programming sessions reviewing critical codebase explorations. Grant targeted smaller deployment tickets building architectural confidence.

**Question 94. Evaluating novel unknown tech stack inclusions.**
Inhibit rapid unverified adoption phases regarding experimental software nodes. Engineer narrow specific sandbox testing boundary parameters assessing documentation constraints and integration bugs prior to authorizing widespread infrastructure decisions.

**Question 95. Mitigating sudden data loss across storage regions.**
Execute rehearsed geographic failover architectural commands routing ingress traffic onto intact secondary server racks. Pull disaster recovery AWS snapshot instances analyzing transaction log integrity preceding data synchronization recovery actions.

**Question 96. Defending strict test driven development requirements.**
Acknowledge initial execution prototype speed reductions. Emphasize subsequent drastic defect reduction architectural statistics tracking integration faults. Document mathematical metrics highlighting detection speed increases preventing catastrophic downstream integration breakdowns.

**Question 97. Negotiating promotion based on architectural impact.**
Compile exhaustive metric system databases charting backend execution IOPS timing and throughput improvements caused by specific architectural structural redesigns. Present tangible analytical data outlining organizational monetary impacts warranting immediate position escalations.

**Question 98. Overcoming cultural resistance inside legacy teams.**
Empathize regarding extensive legacy code familiarity limitations. Deploy minimal targeted scope modernization proof of concepts exhibiting massive performance benchmark optimizations. Establish thorough operational training architectural documentation bridging knowledge deficits absent judgment.

**Question 99. Balancing feature development against security patches.**
Quantify severe theoretical vulnerability impacts assessing potential explicit data infiltration vectors. Halt active feature pipeline workflows prioritizing immediate core architectural dependency stability patches enforcing extreme network security across deployment clusters.

**Question 100. Delivering negative critical feedback to peers.**
Utilize secure private constructive protocol documentation highlighting technical logic architecture bugs rather than expressing subjective behavioral disappointment. Target specific coding metric deficiencies supplying absolute precise corrective explicit architectural design standard examples fostering growth.

