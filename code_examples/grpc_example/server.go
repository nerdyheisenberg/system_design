package main

// ============================================================
// Go gRPC Server Example — Backup Service
// Demonstrates: Unary RPC, Server Streaming, Interceptors
// ============================================================

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// BackupServer implements the BackupService gRPC interface
type BackupServer struct {
	// UnimplementedBackupServiceServer   // Embed for forward compatibility
	mu   sync.RWMutex
	jobs map[string]*BackupJob
}

// --- Types (normally generated from proto) ---

type BackupType int
type BackupStatus int

const (
	BackupTypeFull        BackupType = 1
	BackupTypeIncremental BackupType = 2

	StatusQueued    BackupStatus = 1
	StatusRunning   BackupStatus = 2
	StatusCompleted BackupStatus = 3
	StatusFailed    BackupStatus = 4
)

type BackupJob struct {
	JobID          string
	SourcePath     string
	Destination    string
	Type           BackupType
	Status         BackupStatus
	TotalBytes     int64
	BytesTransferred int64
	DedupRatio     float64
	CreatedAt      time.Time
	ErrorMessage   string
}

// --- Unary RPC: CreateBackupJob ---

func (s *BackupServer) CreateBackupJob(ctx context.Context, req *CreateBackupJobRequest) (*BackupJob, error) {
	// Validate request
	if req.SourcePath == "" {
		return nil, status.Errorf(codes.InvalidArgument, "source_path is required")
	}
	if req.Destination == "" {
		return nil, status.Errorf(codes.InvalidArgument, "destination is required")
	}

	// Create job
	jobID := fmt.Sprintf("backup-%d", time.Now().UnixNano())
	job := &BackupJob{
		JobID:       jobID,
		SourcePath:  req.SourcePath,
		Destination: req.Destination,
		Type:        BackupType(req.Type),
		Status:      StatusQueued,
		CreatedAt:   time.Now(),
	}

	s.mu.Lock()
	s.jobs[jobID] = job
	s.mu.Unlock()

	log.Printf("Created backup job: %s (%s → %s)", jobID, req.SourcePath, req.Destination)

	// Start backup in background
	go s.runBackup(jobID)

	return job, nil
}

// --- Unary RPC: GetBackupJob ---

func (s *BackupServer) GetBackupJob(ctx context.Context, req *GetBackupJobRequest) (*BackupJob, error) {
	s.mu.RLock()
	job, exists := s.jobs[req.JobID]
	s.mu.RUnlock()

	if !exists {
		return nil, status.Errorf(codes.NotFound, "backup job %s not found", req.JobID)
	}

	return job, nil
}

// --- Background: Run backup simulation ---

func (s *BackupServer) runBackup(jobID string) {
	s.mu.Lock()
	job := s.jobs[jobID]
	job.Status = StatusRunning
	job.TotalBytes = 1024 * 1024 * 100 // 100MB
	s.mu.Unlock()

	// Simulate backup progress
	for i := 0; i <= 100; i += 10 {
		time.Sleep(500 * time.Millisecond)
		s.mu.Lock()
		job.BytesTransferred = job.TotalBytes * int64(i) / 100
		s.mu.Unlock()
	}

	s.mu.Lock()
	job.Status = StatusCompleted
	job.DedupRatio = 2.5 // 2.5x dedup savings
	s.mu.Unlock()

	log.Printf("Backup job %s completed", jobID)
}

// --- Interceptor (Middleware) ---

func loggingInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	start := time.Now()
	
	// Call the actual handler
	resp, err := handler(ctx, req)
	
	duration := time.Since(start)
	statusCode := codes.OK
	if err != nil {
		statusCode = status.Code(err)
	}
	
	log.Printf("[gRPC] %s | %s | %v", info.FullMethod, statusCode, duration)
	return resp, err
}

// --- Request types (normally auto-generated) ---

type CreateBackupJobRequest struct {
	SourcePath  string
	Destination string
	Type        int
}

type GetBackupJobRequest struct {
	JobID string
}

// --- Main ---

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// Create server with interceptor
	server := grpc.NewServer(
		grpc.UnaryInterceptor(loggingInterceptor),
	)

	backupServer := &BackupServer{
		jobs: make(map[string]*BackupJob),
	}

	// Register service (normally: pb.RegisterBackupServiceServer(server, backupServer))
	_ = backupServer

	log.Println("Backup gRPC server listening on :50051")
	log.Println("This is a conceptual example — run with actual proto-generated code")
	
	if err := server.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
