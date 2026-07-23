# Part 3: Golang Concurrency & Internals

Question 41 explains Go Scheduler internals. OS threads require massive static memory frames allocated deeply in the Kernel, and switching between them forces heavy CPU context switches causing TLB cache invalidation. Go uses an internal M:N scheduler in User-Space. It schedules M logical processor threads against N goroutines globally. Goroutines start with a tiny 2KB dynamic stack that grows seamlessly. You can spin up a million goroutines instantaneously with almost zero OS scheduling penalty.

Question 42 covers preventing Goroutine Leaks in pipelines. A leak happens when a child goroutine infinitely blocks on a channel that will never resolve. Because it is waiting, it is never Garbage Collected, draining RAM. To prevent this, every single Goroutine must explicitly ingest a context object. The parent must call cancel when its execution finishes natively. The child natively wraps its blocking syscall inside a select block monitoring the context cancellation trigger, ensuring immediate absolute cleanup.

Question 43 discusses Escape Analysis. By default, Go places variables locally on the internal function stack because popping off a stack is mathematically instant. However, if a developer returns a pointer physically or shares it across threads, the compiler guarantees it escapes the function scope. The compiler intercepts this and safely diverts the allocation dynamically to the Heap. The danger is that Heap allocations aggressively invoke the penalty of the Mark-and-Sweep Garbage Collector.

Question 44 details blocking syscall execution. If a goroutine strictly blocks the physical OS thread by executing native CGO code or massive IO, the Go Scheduler proactively detaches the entire blocked OS thread physically from the logical Processor thread pool. It immediately spawns or recruits a brand new OS Thread, attaching the remaining queued goroutines to the new thread, guaranteeing absolute concurrent availability.

Question 45 contrasts Unbuffered vs Buffered Channels. Unbuffered channels guarantee absolute synchronization. The sender completely blocks until the receiver literally accepts the specific byte natively. Buffered channels decouple this logically; the sender can physically push N messages asynchronously to a queue before actively blocking constraints apply.

Question 46 addresses CPU profiling. To profile CPU usage natively in Go, a developer imports net/http/pprof. They run a short trace natively via the injected HTTP endpoint, then analyze it locally compiling a Flame Graph visualizer to track specific CPU cycles per function.

Question 47 explains Data Races. This occurs when two Goroutines unconditionally write and read a single variable natively without locking. This creates non-deterministic panics in high-scale traffic. Developers find it via the explicit `-race` flag during compilation natively.

Question 48 outlines synchronizing parallel workers. A developer uses sync.WaitGroup to manage tens of thousands of routines. They send `wg.Add()` to increment tracking, pass the pointer strictly to the workers which execute `wg.Done()`, and mathematically await `wg.Wait()` on the main thread.

Question 49 defends sync.Pool utility. JSON struct allocation quickly destroys the heap. The Pool physically reuses struct memory buffers between sequential HTTP requests securely, strictly avoiding GC penalty allocations entirely inside high-throughput APIs.

Question 50 maps the Go Garbage Collector. Go strictly utilizes a Concurrent Mark-and-Sweep algorithm. It traverses object pointers natively marking reachable objects, and sweeping unreferenced RAM securely. It runs concurrently with application code, preventing deep latency stalls common to Java Stop The World collectors.
