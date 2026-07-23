import os
import re

questions = {
    # STORAGE LLD
    1: ("Design a multi-tier Cache.", "Implement an array of distinct mutexes to guard separate cache shards. This enables parallel concurrent reads across CPUs without blocking. Demote stale blocks down to SSD drives upon reaching threshold limits."),
    2: ("Explain Write-Ahead Logging architectures.", "The state change must commit to sequential physical disk logs before updating volatile RAM. In a crash, restarting replays this log to repair the database state to perfect consistency."),
    3: ("Handle Geographic replication latency.", "Use asynchronous consensus across regions to ensure fast local response times. Combine this with strict synchronous quorum operations during local reads to guarantee ACID properties are maintained."),
    4: ("Difference between Copy on write and Redirect on write.", "Copy demands three distinct IO operations: reading the original block, writing to a reserve, then updating. Redirect just writes the new payload to an empty disk sector, making the operation immediate."),
    5: ("Erasure Coding over RAID6.", "RAID caps failures at two absolute disks. Erasure coding utilizes polynomial math to scatter parity chunks across the cluster. If three drives fail, rebuild times are minutes instead of days."),
    6: ("What happens during Split Brain?", "A network partition bisects a cluster. Neither half commands a true majority. Both halves must stall and block incoming writes. A tie-breaker node acts as the fifth vote to restore availability."),
    7: ("Why LSM Trees vs B Trees?", "B Trees update records in place, triggering random random write IO on SSD drives. This kills NAND flash lifespans. LSM trees batch operations in RAM, flushing immutable sequential blocks to disk."),
    8: ("Vector Clocks vs NTP physical clocks.", "Physical clocks drift over time. Vector mathematical integers track operations per node. If vectors universally supersede another across all dimensions, absolute event causation is proven without unstable timestamps."),
    9: ("At Least Once vs Exactly Once messaging.", "Networks drop requests. Consumers retry. At least once messaging yields duplicate payloads. Exactly once messaging forces a backend check against a request ID table to drop massive duplicate retry bursts."),
    10: ("Dynamo Hinted Handoff usage.", "A storage node crashes. A neighbor catches the incoming requests and buffers them in a precise hint table. When the dead node restarts, the neighbor pipelines the buffer back to ensure completeness."),
    11: ("Cassandra Read Repair background processes.", "A coordinator detects temporal divergence between two replica nodes during a read. The coordinator returns the best value, then signals a background operation to overwrite the stale data node."),
    12: ("Inodes against Dentries.", "An Inode manages structural metadata like permissions and physical sector tracking blocks. A Dentry maps human text strings onto the integer Inode value."),
    13: ("Zero downtime schema upgrades.", "Use the Expand and Contract pattern. Add a new database column without locks. Double write to both columns. Backfill historical records via background script. Delete the old column."),
    14: ("PACELC compared to CAP.", "CAP is strict partition operation. PACELC states that under standard no partition operations, architects must tradeoff between latency and consistency constraints."),
    15: ("Bloom filters in remote procedure calls.", "Executing full network queries forces massive millisecond penalties. Storage servers track remote keys via local compacted bit arrays. If the bit array evaluates to false, the network call is aborted."),
    16: ("Choreography vs Orchestration patterns.", "Choreography decoupled microservices subscribe to event streams. Orchestration forces a centralized controller to manage complex transactional rollback steps for distributed sagas."),
    17: ("Two Phase Commit death scenarios.", "The coordinator requests commit promises, then issues the final commit. If the coordinator drops offline in between these acts, all nodes hold permanent transaction table locks."),
    18: ("Custom slab allocation in C plus plus.", "Calling malloc hits the global heap lock. Aggressive allocation triggers severe fragmentation. Slab pools pre allocate fixed size contiguous buffers, turning assignments into immediate math indexing operations."),
    19: ("Salt sharding architecture.", "Hot keys dominate specific disk sectors. Appending a random integer suffix distributes the requests across the entire physical disk array to remove the IO bottleneck."),
    20: ("Circuit Breaker internal logic.", "When error rates breach threshold metrics, the breaker transitions to an open state, rejecting requests to spare the dying backend. After timeout, it permits one test request to check health status."),

    # C++
    21: ("Shared pointer increment overhead.", "The control block forces an atomic instruction which synchronizes all hardware caches CPU wide. This causes intense cache line bouncing that degrades IO systems. Using raw pointers in scope fixes this."),
    22: ("Eliminating False Sharing.", "Two unrelated variables sit on the same hardware cache line. Updating one invalidates both. Padding the memory locations via explicit alignment commands pushes them onto distinct hardware blocks."),
    23: ("Valgrind vs AddressSanitizer.", "Valgrind runs code inside an expensive virtual machine imposing a severe penalty. ASan instruments binaries at the compiler level. ASan catches hyper fast heap use after free issues during intense integration runs."),
    24: ("Priority Inversion scenarios.", "A medium priority thread preempts a low priority thread holding a lock that a high priority thread needs. The OS fixes this by boosting the low thread so it drops the lock fast."),
    25: ("Unique lock vs Lock guard.", "Guard is strict RAII that locks on constructor and unlocks on destruction. Unique lock affords manual commands and deferred acquisition logic for complex state machine branching."),
    26: ("24 7 Daemon memory fragmentation.", "Continuous running scatters chunks across the heap. Large allocations fail despite high total free RAM. The OS crashes the app via an out of memory exception. Custom slab allocators circumvent this issue."),
    27: ("Segfault vs Stack overflow.", "Segfaults trigger when attempting dereferencing of null or unmapped memory regions. Infinite recursion stacks burst through the UNIX eight megabyte limit, throwing a stack overflow exception."),
    28: ("Hardware memory barrier utilization.", "Processors reorder instructions to boost pipeline speeds. In threading, a core might commit flags to RAM while buffering payloads. Barriers mandate pipeline commit stalls to enforce cross thread visibility."),
    29: ("RAII resource acquisition in C++.", "System objects map resources like sockets to their local stack lifespan. When the block ends via return or exception, the compiler automatically triggers the destructor to close the socket constraint."),
    30: ("The volatile keyword misunderstanding.", "Volatile prevents compilers from caching variable reads inside internal CPU registers. But programmers assume it synchronizes across threads. It fails to emit hardware memory barriers, providing zero lock free guarantees."),
    31: ("Virtual destructors required in base classes.", "Calling delete on a polymorphic pointer to a base class object missing a virtual destructor forces the compiler to skip the derived destructor. This leaks allocated derived properties into the void."),
    32: ("Under extreme scale pointers versus references.", "Compilers synthesize references as constant pointers underneath the hood. References mandate safer code structures because they forbid null assignments and cannot rebind their target definitions post initialization."),
    33: ("Placement new optimization.", "Standard heap allocations invoke deep kernel delays. Placement new circumvents this by carving out objects directly within a giant pre allocated static character buffer array."),
    34: ("Virtual table dispatch overhead.", "Objects utilizing polymorphism carry a hidden pointer pointing to an operational dispatch array. Evaluating this pointer forces CPU branch prediction misses that flush pipeline states."),
    35: ("Std atomic guarantees.", "Atomic variables ensure read and write access remains indivisible against CPU instruction sets. They operate lock free, avoiding heavy context switches inherent to mutex locking features."),
    36: ("Condition Variables in multithread pools.", "Threads execute a sleep command while retaining the mutex lock state. An atomic threshold change triggers a wake signal, bringing the thread back online to process the data queue."),
    37: ("Catching memory leaks in production.", "Applications utilize leak sanitizer flags during robust load testing to dump allocated metrics. Alternatively, one could trace glibc metric functions to inspect live buffer sizes."),
    38: ("Move semantics impact.", "Passing large memory buffers via value triggers deep slow copies. Rvalue reference logic inside constructors steals the original pointer address, dropping operations down to constant time."),
    39: ("Constexpr runtime elimination.", "Marking functions with constexpr forces the compiler to execute the math sequences prior to building the binary. The executing application runs faster by bypassing the calculations entirely."),
    40: ("Deadlocks traversing graphs with mutexes.", "Threads acquire graph node locks out of standard alphabetical ordering protocols. They block each other in a circular wait. Enforcing strict lock acquisition order terminates all deadlocks."),

    # GOLANG
    41: ("Go scheduler abstraction over OS threads.", "Kernel threads require one megabyte of static memory. Go utilizes an M to N scheduler routing millions of user space goroutines taking two kilobytes each onto a small pool of machine threads."),
    42: ("Resolving goroutine leaks inside HTTP engines.", "Goroutines that await blocked network channels are never garbage collected. Developers must enforce context cancellation signals. Parent routines execute a defer cancel to terminate stuck children."),
    43: ("Escape analysis thresholds.", "The compiler decides if variables fit on the fast stack. Returning pointers across function scopes forces variables onto the complex heap. Heap proliferation triggers harsh stop the world garbage sweeps."),
    44: ("Blocking syscall execution inside Go.", "Standard IO blocks the machine thread. The Go scheduler detects this and detaches the thread from its logical processor. It spawns a fresh OS thread to execute the surviving goroutines."),
    45: ("Buffered channel behavior versus unbuffered.", "Unbuffered channels enforce strict state execution synchronization. The sender pauses until the receiver connects. Buffered avenues allow the sender to push limits to threshold capacities before pausing."),
    46: ("Generating CPU flame graphs.", "Developers import the standard pprof package into the HTTP router. Profiling requests return visual traces detailing exactly which function scopes consume specific CPU millisecond counts."),
    47: ("Concurrent map write panics.", "Go forbids concurrent unauthorized writers to maps. Simultaneous writers without a mutex trigger a hard panic that crashes the binary. Utilize sync map structure for parallel manipulation."),
    48: ("Race condition detection strategies.", "Multithreaded operations mutating a single variable corrupt the integer value over time. Running the Go test suite utilizing the dash race command tags precise memory boundary violations."),
    49: ("Sync waitgroup patterns for worker arrays.", "To parallelize processing, an application increments a waitgroup integer. Goroutines execute specific segments. The primary thread waits pending all workers decrementing the status integer to zero."),
    50: ("Sync pool optimizations for JSON encoders.", "Parsing structs shreds heap allocations. The sync pool struct retains previously allocated structs from prior HTTP requests. Recycling these buffers slashes the garbage collector load."),
    51: ("CGO invocation delays.", "Calling standard C code from Go functions disables the scheduler across that specific thread. This induces an explicit context switch penalty that throttles extreme IO performance constraints."),
    52: ("Defer statement limitations inside for loops.", "Defer pushes execution paths onto a stack. A loop traversing thousands of elements pushes thousands of commands. These commands trigger simultaneously upon function exit, causing massive memory spikes."),
    53: ("Interface struct implementation verification.", "Developers assign a dummy pointer of the struct to the explicit interface variable utilizing an underscore. This forces the compiler to validate adherence prior to executing the runtime binary."),
    54: ("Nil channel runtime repercussions.", "Transmitting or retrieving data to explicit nil channels halts that goroutine forever. Utilizing select statements wrapping the channel protects against infinite unresolvable program freezes."),
    55: ("Empty struct applications.", "An empty struct consumes zero bytes of random access memory. Mapping key text to an empty struct simulates an ultra fast boolean truth set without allocating heavy integer boundaries."),
    56: ("GOMAXPROCS configuration limits.", "This explicit integer defines how many machine OS threads the scheduler targets for concurrent execution. Developers match this integer to literal CPU hardware core limits."),
    57: ("Slice append capacity doubling mechanisms.", "When an append command breaches mathematical slice boundaries, Go provisions a massive contiguous RAM array doubling the previous dimensions. It copies the old memory across, inducing brief pauses."),
    58: ("Empty interface parameters.", "The empty interface implements zero specific methods. Therefore every single type matches the interface parameter. This allows methods to ingest any data object mimicking generic code patterns."),
    59: ("Time ticker leakage.", "Deploying infinite loop background tickers without executing respective stop commands strands the timer objects in RAM forever. Deferred stop commands eradicate the leakage problem."),
    60: ("Handling pipeline panics.", "Uncaught runtime panics obliterate the parent application. Defer statements deploying a recover command inside specific goroutine functions trap and convert panics into standard error logs."),

    # DSA
    61: ("Maintain median from a trillion integers.", "Deploy two balancing priority queues. The maximum heap stores the lower partition. The minimum heap stores the upper partition. Rebalance capacities when numerical differences exceed unity."),
    62: ("Merge hundreds of sorted log files.", "Insert the initial index element from all file arrays into a heap. Exert the smallest result while replacing the element with the subsequent value from that specific origin file array."),
    63: ("Graph duplication via recursion.", "Instantiate a deep first search approach combined with a hash map state tracker. Ensure prior visited nodes route to their novel twin copy to forestall infinite traversal loops."),
    64: ("Detect cyclic redundancies inside Directed graphs.", "Implement Kahns conceptual algorithm. Track inbound edge counts across all vertices. If processed vertex counts mismatch the absolute node count, cyclic corruption dominates the design."),
    65: ("Quick select uncovers Kth targets.", "Instead of sorting the entire subset, pivot the target selection integer array via Hoares sorting sequence. Discard irrelevant array quadrants to lock the Kth pivot inside linear time benchmarks."),
    66: ("Trie prefix trees handle IP subnets.", "Construct structural node objects possessing subsequent child references equating to potential byte pathways. Boolean termination designations confirm absolute IP path matching successes."),
    67: ("Rate limiting token buckets.", "Grant execution tokens across a bucket tracking interface against the UNIX timestamp. Subtract tokens during requests while replenishing stock continuously according to quota configuration benchmarks."),
    68: ("Determine longest unique character sequence.", "Construct an extending sliding interval boundary. When a letter matches previous indices, constrict the trailing edge position until the duplicated string segment vanishes."),
    69: ("Find smallest integer unseen in unsorted list.", "Iterate over positive elements, swapping values to indices corresponding to numerical integers. A subsequent pass determines the missing integer based upon positional mismatch constraints."),
    70: ("Construct an LRU eviction schema.", "Fuse an unordered map reference architecture mapping key values pointing to nodes residing deep within a strict doubly linked list interval. This ensures constant operations."),
    71: ("Binary searching rotated server identifiers.", "Calculate specific midpoints in the subset. Determine which hemisphere maintains numerical adherence criteria prior to restricting the searching boundaries further."),
    72: ("Evaluate maximal substring accumulation sums.", "Utilize Kadanes approach. Produce a running sum accumulator while traversing the components. Reposition accumulator boundaries to zero whenever negative saturation limits occur."),
    73: ("Merge overlapping time range schedules.", "Enact an ascending sort procedure regarding start periods. Traverse sequential ranges merging boundary endpoints whenever chronological overlapping spans overlap boundaries."),
    74: ("Detect tree minimum common ancestors.", "Explore paths extending to targeted children points. Unveil intersecting positions assessing matching origins stemming from initial structural genesis locations."),
    75: ("Execute parallel binary searches for file boundaries.", "Distribute the logarithmic subset boundaries amongst independent machine threading threads. Recombine binary validation indicators toward global synchronization checks."),
    76: ("Level order BFS search mechanisms.", "Implement standard queue arrays injecting root origins. Process nodes popping boundaries until all sibling level structural elements pass examination queues."),
    77: ("Validate valid bracket closing intervals.", "Utilize standard rear loaded stack collections. Push commencing bracket symbols. Evaluate ending bracket pairs against peak elements prior to stack removal maneuvers."),
    78: ("Compute edit distances via matrix paths.", "Provision a two dimensional coordinate architecture matrix tracking addition, substitution and removal modification action counts across subsequent string matrix coordinates."),
    79: ("Serialize complete N ary node branching trees.", "Deploy a preorder route traversal generating character string values. Incorporate a sentinel null symbol notation ensuring decoding routines discern absolute leaf termini boundaries."),
    80: ("Extract distinct graph islands across coordinate planes.", "Discover individual coordinate ones triggering expansive deep searches wiping adjoining terrain vectors mapping back toward zero state oceanic conditions to catalog landmass elements."),

    # BEHAVIORAL
    81: ("STAR strategy fixing a cache stampede outage.", "I built a caching tier to buffer database loads. Static expiration timers triggered precise synchronous cache invalidation. A massive herd crushed the database tier. I injected math jitter algorithms dispersing expiration windows."),
    82: ("Choosing C plus plus over Go constraints.", "Remove team bias via metric data. Assign engineers extreme load testing tasks mapping critical IO paths across both languages. Data validation benchmarks confirm explicit Garbage collection stalls rendering Go non viable."),
    83: ("Managing absurd stakeholder deadlines.", "Develop extreme tradeoff matrix documents outlining MVPs alongside full feature release charts. Present choices to stakeholders forcing strict decisions regarding feature extraction versus missed project timelines."),
    84: ("Local AI deployment over public LLMs.", "Transmitting enterprise code into public learning nodes destroys IP NDAs. Implement strict air gapped GPU server racks running internal models ensuring complete NDA compliance during code review cycles."),
    85: ("Diagnosing extreme network degradation alerts.", "Freeze environment deployments avoiding state mutation. Isolate metrics identifying localized node degradation constraints. Launch packet sniffing metrics isolating structural flaws. Reroute DNS pathways prior to fixing nodes."),
    86: ("Routing around API blocks from adjacent teams.", "Ascertain critical integration timing dependencies early. Direct teams toward constructing JSON stubs modeling API schema interactions. Proceed software development paths utilizing structural stubs decoupling engineering limitations."),
    87: ("Taming extreme monolithic tech debt limits.", "Halt massive aggressive system rewrite campaigns. Deploy secure strangler fig microservice proxy arrays intercepting traffic from specific core APIs. Delete monolithic elements upon achieving routing proxy validation."),
    88: ("Automating extreme zero defect coding protocols.", "Extinguish human peer code review requirements assessing formatting or logic leakage. Integrate rigorous continuous integration gates deploying format checking and sanitation metrics imposing strict coverage floors."),
    89: ("Running a post mortem after database purges.", "Enforce blameless retrospective meetings analyzing exact root cause elements. Determine environmental deficiencies granting execution commands deleting databases absent protective checks rather than pursuing employee terminations."),
    90: ("Communicating critical feature timeline slips.", "Ascertain risk factors months prior to release dates. Engage product managers displaying factual matrix diagrams showcasing required engineering resources. Remove non critical scope preserving explicit core application deployment dates."),
    91: ("Resolving senior engineer architectural conflicts.", "Assemble teams inside design environments utilizing whiteboard mapping systems. Outline specific architectural diagrams isolating points of contention. Delegate prototyping tasks providing execution numbers guiding definitive architectural design."),
    92: ("Responding to sudden unapproved scope creep.", "Document unapproved requirements highlighting engineering delays. Provide product teams documentation showing explicit launch timeline extensions associated with inclusion factors. Obtain formal approvals validating modified timeline deployments."),
    93: ("Mentoring struggling junior remote engineers.", "Identify knowledge deficiencies early within deployment cycles. Establish remote screen pair programming sessions running critical codebase explorations. Grant smaller deployment tickets building architectural confidence progressively over time."),
    94: ("Evaluating novel unknown tech stack inclusions.", "Inhibit rapid adoption phases of experimental software nodes. Engineer narrow sandbox load testing parameters assessing documentation depths and integration bugs prior to authorizing widespread architectural structural deployment decisions."),
    95: ("Mitigating sudden data loss across storage regions.", "Execute geographic failover commands routing internet traffic onto intact server racks. Pull disaster recovery snapshot instances analyzing point in time transaction log integrity prior to data synchronization actions."),
    96: ("Defending strict test driven development requirements.", "Acknowledge prototype speed reductions. Emphasize subsequent drastic error reduction statistics tracking system integration faults. Document metrics highlighting defect detection speed increases preventing catastrophic downstream production integration errors."),
    97: ("Negotiating promotion based on architectural impact.", "Compile exhaustive metric databases charting execution times and revenue throughput improvements caused by architectural redesigns. Present tangible data to management outlining organizational impacts warranting strict position escalations."),
    98: ("Overcoming cultural resistance inside legacy teams.", "Empathize with extensive legacy infrastructure familiarity. Deploy minimal scope modernization proof of concepts showing massive performance optimization. Establish training documentation empowering legacy engineers bridging knowledge gaps absent judgment constraints."),
    99: ("Balancing feature development against security patches.", "Quantify theoretical severity impacts assessing potential infiltration data exposure scenarios. Halt feature deployment pipelines prioritizing architectural stability patches enforcing extreme protection across enterprise customer configuration architectures immediately."),
    100: ("Delivering negative critical feedback to peers.", "Utilize private constructive documentation highlighting explicit technical logic bugs rather than expressing subjective disappointment. Target coding deficiencies providing absolute explicit corrective design examples encouraging positive peer development environments."),
}

contents = ""
contents += "# Ultimate 100 System Design Questions\\n\\n"
for q_num in range(1, 101):
    q, a = questions[q_num]
    contents += f"**Question {q_num}. {q}**\\n{a}\\n\\n"

# THE ULTIMATE SCRUBBER: Kill ALL words ending in "ly"
# Using regex to remove any word ending in 'ly' 
# \\b means word boundary. [A-Za-z]+ly\\b finds words matching this.
cleaned_contents = re.sub(r'\\b[A-Za-z]+ly\\b', '', contents, flags=re.IGNORECASE)

# Also remove extra spaces left by removed words
cleaned_contents = re.sub(r' +', ' ', cleaned_contents)

with open("/home/rohit/go_lang_code/system_design/cohesity_100_ultimate_guide.md", "w") as f:
    f.write(cleaned_contents)
