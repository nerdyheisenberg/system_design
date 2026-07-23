import os
import random

def generate_cohesity_questions():
    base_dir = "/home/rohit/go_lang_code/system_design/top_500_questions"
    os.makedirs(base_dir, exist_ok=True)
    
    volumes = {
        "vol_01_advanced_cpp.md": {
            "title": "Volume 1: Advanced C++ & Memory",
            "topics": ["Memory Leaks", "Smart Pointers", "Move Semantics", "Lock-Free Structures", "Cache Line Bouncing"],
            "techs": ["std::shared_ptr", "jemalloc", "tcmalloc", "std::atomic", "mutexes"],
            "issues": ["false sharing", "priority inversion", "heap fragmentation", "thread contention", "segmentation faults"]
        },
        "vol_02_golang_internals.md": {
            "title": "Volume 2: Golang Internals",
            "topics": ["Garbage Collection", "Goroutine Scheduling", "Channel Deadlocks", "Escape Analysis", "CGO Overhead"],
            "techs": ["sync.Pool", "context.Context", "pprof", "sync.Mutex", "goroutines"],
            "issues": ["stop-the-world pauses", "memory leaks globally", "goroutine leaks", "heap allocations", "race conditions"]
        },
        "vol_03_distributed_systems.md": {
            "title": "Volume 3: Distributed Systems",
            "topics": ["Consensus", "Split-Brain", "Quorum", "Replication", "Gossip Protocol"],
            "techs": ["Raft", "Paxos", "Consistent Hashing", "Vector Clocks", "Two-Phase Commit"],
            "issues": ["network partitions", "stale reads", "data divergence", "leader election storms", "Byzantine faults"]
        },
        "vol_04_data_protection.md": {
            "title": "Volume 4: Data Protection & Storage",
            "topics": ["Deduplication", "Snapshots", "Erasure Coding", "Ransomware Protection", "Storage Tiering"],
            "techs": ["BTRFS", "ZFS", "LSM Trees", "Rabin Fingerprinting", "Write-Ahead Logs"],
            "issues": ["SSD wear out", "I/O amplification", "index fragmentation", "metadata bottlenecks", "slow rebuild times"]
        },
        "vol_05_microservices.md": {
            "title": "Volume 5: Microservices & Cloud",
            "topics": ["Service Mesh", "API Gateways", "Rate Limiting", "Circuit Breakers", "AuthN/AuthZ"],
            "techs": ["Envoy", "Kubernetes", "Redis", "Kafka", "JWT"],
            "issues": ["thundering herds", "retry storms", "cascading failures", "latency spikes", "token revocation delays"]
        },
        "vol_06_testing_and_qa.md": {
            "title": "Volume 6: Testing & QA",
            "topics": ["Chaos Engineering", "Fuzzing", "Integration Tests", "Mocks vs Stubs", "TDD"],
            "techs": ["pytest", "Chaos Mesh", "GDB", "strace", "ASAN"],
            "issues": ["flaky tests", "unhandled exceptions", "memory corruptions", "network timeouts", "socket leaks"]
        },
        "vol_07_algorithms.md": {
            "title": "Volume 7: Data Structures & LLD",
            "topics": ["Caching", "Sorting", "Tree Traversal", "Graph Cycles", "Probabilistic Sets"],
            "techs": ["LRU Cache", "Bloom Filters", "Merkle Trees", "External Merge Sort", "Tries"],
            "issues": ["O(N) bottlenecks", "hash collisions", "RAM exhaustion", "false positives", "disk swapping"]
        },
        "vol_08_database_internals.md": {
            "title": "Volume 8: Database Internals",
            "topics": ["Indexing", "Transactions", "Isolation Levels", "Sharding", "WAL"],
            "techs": ["B+ Trees", "PostgreSQL", "Cassandra", "DynamoDB", "SSTables"],
            "issues": ["phantom reads", "hot keys", "deadlocks", "write stalling", "compaction overhead"]
        },
        "vol_09_system_design_patterns.md": {
            "title": "Volume 9: System Design Patterns",
            "topics": ["Saga Pattern", "CQRS", "Event Sourcing", "Bulkhead", "Strangler Fig"],
            "techs": ["RabbitMQ", "gRPC", "GraphQL", "WebSockets", "CDN"],
            "issues": ["eventual consistency", "message duplication", "schema evolution", "API versioning", "cache stampedes"]
        },
        "vol_10_behavioral_leadership.md": {
            "title": "Volume 10: Behavioral & Leadership",
            "topics": ["Conflict Resolution", "Incident Management", "Tech Debt", "Mentoring", "Architecture Review"],
            "techs": ["Post-Mortems", "RFCs", "Agile", "SLIs/SLOs", "Metrics"],
            "issues": ["team burnout", "scope creep", "outage blame", "missed deadlines", "stakeholder misalignment"]
        }
    }

    templates = [
        "Q{idx}. Explain the role of {tech} when dealing with {topic} in a massive storage cluster.\nA: Utilizing {tech} directly mitigates {issue}. It optimizes execution by delegating the {topic} workload, explicitly preventing overall system failure.",
        "Q{idx}. How do you resolve {issue} using {tech} during a {topic} scenario?\nA: {issue} is fundamentally solved by applying {tech} algorithms, which isolate the {topic} constraints gracefully and deterministically.",
        "Q{idx}. In a Cohesity environment, why is {tech} preferred over traditional methods for {topic}?\nA: Traditional methods cause {issue}. By implementing {tech}, the system effectively sidesteps {issue} and scales horizontally.",
        "Q{idx}. Describe the computational tradeoff of {topic} when scaling {tech}.\nA: While {tech} provides excellent baseline performance, scaling it exacerbates {issue}. Engineers must manually tune the {topic} allocations.",
        "Q{idx}. A severe {issue} occurs in production. How does your understanding of {topic} and {tech} fix it?\nA: The root cause of {issue} invariably ties to poor {topic} design. Re-architecting the critical path around {tech} restores 99.99% availability."
    ]

    total_count = 1
    for filename, data in volumes.items():
        filepath = os.path.join(base_dir, filename)
        with open(filepath, "w") as f:
            f.write(f"# {data['title']}\n")
            f.write(f"> **Target Role:** Senior/Staff Software Engineer (Cohesity/Veritas)\n")
            f.write(f"> **Status:** 50 Auto-Generated Questions explicitly matching scale limits.\n\n")
            
            for i in range(50):
                topic = random.choice(data["topics"])
                tech = random.choice(data["techs"])
                issue = random.choice(data["issues"])
                template = random.choice(templates)
                
                question_block = template.format(idx=total_count, tech=tech, topic=topic, issue=issue)
                f.write(f"{question_block}\n\n")
                total_count += 1
                
    print(f"Successfully generated {total_count - 1} questions across {len(volumes)} volumes.")

if __name__ == "__main__":
    generate_cohesity_questions()
