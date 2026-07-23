package main

// ============================================================
// Producer-Consumer Pipeline — Go Implementation
// Simulates a backup data processing pipeline:
//   Read → Dedup → Compress → Encrypt → Write
// Uses goroutines + channels for pipeline stages
// ============================================================

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// DataChunk represents a chunk of backup data
type DataChunk struct {
	ID       int
	FileName string
	Data     []byte
	Checksum string
	Size     int
}

// ProcessedChunk has been through the pipeline
type ProcessedChunk struct {
	DataChunk
	Deduped    bool
	Compressed bool
	Encrypted  bool
	OrigSize   int
	FinalSize  int
}

// ============================================================
// Pipeline Stages (each runs as goroutine, connected by channels)
// ============================================================

// Stage 1: Read — simulate reading data chunks from source
func readStage(ctx context.Context, files []string) <-chan DataChunk {
	out := make(chan DataChunk, 10) // Buffered channel

	go func() {
		defer close(out)
		chunkID := 0

		for _, file := range files {
			// Simulate reading 3 chunks per file
			for i := 0; i < 3; i++ {
				select {
				case <-ctx.Done():
					fmt.Println("[Read] Cancelled!")
					return
				default:
				}

				chunkID++
				size := 1024 + rand.Intn(4096) // 1KB-5KB
				data := make([]byte, size)
				rand.Read(data)
				
				hash := sha256.Sum256(data)

				chunk := DataChunk{
					ID:       chunkID,
					FileName: file,
					Data:     data,
					Checksum: fmt.Sprintf("%x", hash[:8]),
					Size:     size,
				}

				fmt.Printf("[Read]    Chunk #%d from %s (%d bytes)\n", chunkID, file, size)
				out <- chunk

				time.Sleep(50 * time.Millisecond) // Simulate I/O
			}
		}
		fmt.Println("[Read]    ✅ All files read")
	}()

	return out
}

// Stage 2: Dedup — check if chunk already exists
func dedupStage(ctx context.Context, in <-chan DataChunk) <-chan DataChunk {
	out := make(chan DataChunk, 10)

	go func() {
		defer close(out)
		seen := make(map[string]bool) // Dedup index
		deduped := 0

		for chunk := range in {
			select {
			case <-ctx.Done():
				return
			default:
			}

			if seen[chunk.Checksum] {
				fmt.Printf("[Dedup]   Chunk #%d DUPLICATE (skipped) ♻️\n", chunk.ID)
				deduped++
				continue // Skip duplicate
			}

			seen[chunk.Checksum] = true
			fmt.Printf("[Dedup]   Chunk #%d unique ✓\n", chunk.ID)
			out <- chunk

			time.Sleep(20 * time.Millisecond)
		}
		fmt.Printf("[Dedup]   ✅ Done. Deduped %d chunks\n", deduped)
	}()

	return out
}

// Stage 3: Compress — simulate compression
func compressStage(ctx context.Context, in <-chan DataChunk) <-chan ProcessedChunk {
	out := make(chan ProcessedChunk, 10)

	go func() {
		defer close(out)

		for chunk := range in {
			select {
			case <-ctx.Done():
				return
			default:
			}

			// Simulate compression (50-80% of original size)
			ratio := 0.5 + rand.Float64()*0.3
			compressedSize := int(float64(chunk.Size) * ratio)

			processed := ProcessedChunk{
				DataChunk:  chunk,
				Compressed: true,
				OrigSize:   chunk.Size,
				FinalSize:  compressedSize,
			}

			fmt.Printf("[Compress] Chunk #%d: %d → %d bytes (%.0f%% ratio)\n",
				chunk.ID, chunk.Size, compressedSize, ratio*100)
			
			out <- processed
			time.Sleep(30 * time.Millisecond)
		}
		fmt.Println("[Compress] ✅ Done")
	}()

	return out
}

// Stage 4: Encrypt — simulate encryption
func encryptStage(ctx context.Context, in <-chan ProcessedChunk) <-chan ProcessedChunk {
	out := make(chan ProcessedChunk, 10)

	go func() {
		defer close(out)

		for chunk := range in {
			select {
			case <-ctx.Done():
				return
			default:
			}

			chunk.Encrypted = true
			// Encryption adds small overhead (~16 bytes for AES-GCM nonce/tag)
			chunk.FinalSize += 16

			fmt.Printf("[Encrypt]  Chunk #%d encrypted (AES-256-GCM) 🔒\n", chunk.ID)
			out <- chunk
			time.Sleep(10 * time.Millisecond)
		}
		fmt.Println("[Encrypt]  ✅ Done")
	}()

	return out
}

// Stage 5: Write — simulate writing to object storage
func writeStage(ctx context.Context, in <-chan ProcessedChunk) <-chan ProcessedChunk {
	out := make(chan ProcessedChunk, 10)

	go func() {
		defer close(out)
		totalOriginal := 0
		totalFinal := 0

		for chunk := range in {
			select {
			case <-ctx.Done():
				return
			default:
			}

			fmt.Printf("[Write]    Chunk #%d written to storage (%d bytes) 💾\n",
				chunk.ID, chunk.FinalSize)
			
			totalOriginal += chunk.OrigSize
			totalFinal += chunk.FinalSize
			out <- chunk
			time.Sleep(40 * time.Millisecond)
		}

		savings := 100 - (float64(totalFinal)/float64(totalOriginal))*100
		fmt.Printf("[Write]    ✅ Done. Total: %d → %d bytes (%.0f%% savings)\n",
			totalOriginal, totalFinal, savings)
	}()

	return out
}

// ============================================================
// Fan-Out Pattern: Multiple workers for a single stage
// ============================================================

func fanOutCompress(ctx context.Context, in <-chan DataChunk, workers int) <-chan ProcessedChunk {
	out := make(chan ProcessedChunk, 10)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		workerID := i + 1

		go func(id int) {
			defer wg.Done()

			for chunk := range in {
				select {
				case <-ctx.Done():
					return
				default:
				}

				ratio := 0.5 + rand.Float64()*0.3
				compressedSize := int(float64(chunk.Size) * ratio)

				processed := ProcessedChunk{
					DataChunk:  chunk,
					Compressed: true,
					OrigSize:   chunk.Size,
					FinalSize:  compressedSize,
				}

				fmt.Printf("[Compress-W%d] Chunk #%d: %d → %d bytes\n",
					id, chunk.ID, chunk.Size, compressedSize)

				out <- processed
				time.Sleep(30 * time.Millisecond)
			}
		}(workerID)
	}

	// Close output channel when all workers done
	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

// ============================================================
// Main — Run the backup pipeline
// ============================================================

func main() {
	fmt.Println("╔══════════════════════════════════════════════════╗")
	fmt.Println("║    BACKUP DATA PROCESSING PIPELINE               ║")
	fmt.Println("║    Read → Dedup → Compress → Encrypt → Write    ║")
	fmt.Println("╚══════════════════════════════════════════════════╝")
	fmt.Println()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	start := time.Now()

	// Source files to backup
	files := []string{
		"database.sql",
		"application.log",
		"config.yaml",
	}

	// Build the pipeline (each stage connected by channels)
	// Data flows: Read → Dedup → Compress → Encrypt → Write
	readCh := readStage(ctx, files)
	dedupCh := dedupStage(ctx, readCh)
	compressCh := compressStage(ctx, dedupCh)
	encryptCh := encryptStage(ctx, compressCh)
	writeCh := writeStage(ctx, encryptCh)

	// Consume the final output
	chunksProcessed := 0
	for range writeCh {
		chunksProcessed++
	}

	elapsed := time.Since(start)
	fmt.Println()
	fmt.Printf("═══ Pipeline Complete ═══\n")
	fmt.Printf("  Chunks processed: %d\n", chunksProcessed)
	fmt.Printf("  Total time: %v\n", elapsed)
	fmt.Printf("  Throughput: %.1f chunks/sec\n", float64(chunksProcessed)/elapsed.Seconds())
	fmt.Println()

	fmt.Println("KEY CONCEPTS DEMONSTRATED:")
	fmt.Println("  1. Pipeline pattern: Each stage runs as a goroutine")
	fmt.Println("  2. Channels connect stages (like Unix pipes)")
	fmt.Println("  3. Backpressure: Buffered channels limit stage speed")
	fmt.Println("  4. Context: Supports cancellation and timeouts")
	fmt.Println("  5. Fan-out: Multiple workers for CPU-heavy stages")
	fmt.Println("  6. close(channel): Signals downstream that no more data")
}
