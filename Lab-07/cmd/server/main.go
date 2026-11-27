package main

import (
	"context"
	"log"
	"net"
	"sync"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	mediapb "media-service/proto"
)

const validAPIKey = "secret-media-token"

type jobRecord struct {
	jobID           string
	clientID        string
	filename        string
	targetFormat    mediapb.MediaFormat
	qualityLevel    int32
	status          string
	progressPercent int32
	createdAt       int64
	completedAt     int64
}

type server struct {
	mediapb.UnimplementedMediaServiceServer
	mu   sync.RWMutex
	jobs map[string]*jobRecord
}

func newServer() *server {
	return &server{
		jobs: make(map[string]*jobRecord),
	}
}

func (s *server) SubmitJob(ctx context.Context, req *mediapb.ProcessMediaRequest) (*mediapb.JobResponse, error) {
	if req.GetFilename() == "" {
		return nil, status.Error(codes.InvalidArgument, "filename is required")
	}

	jobID := uuid.NewString()
	now := time.Now().Unix()

	rec := &jobRecord{
		jobID:        jobID,
		clientID:     req.GetClientId(),
		filename:     req.GetFilename(),
		targetFormat: req.GetTargetFormat(),
		qualityLevel: req.GetQualityLevel(),
		status:       "QUEUED",
		createdAt:    now,
	}

	s.mu.Lock()
	s.jobs[jobID] = rec
	s.mu.Unlock()

	log.Printf("[STORAGE] Job registered: ID=%s Filename=%s TargetFormat=%s Status=%s",
		jobID, rec.filename, rec.targetFormat.String(), rec.status)

	return &mediapb.JobResponse{
		JobId:     jobID,
		Status:    rec.status,
		CreatedAt: now,
	}, nil
}

func (s *server) GetJobStatus(ctx context.Context, req *mediapb.GetJobStatusRequest) (*mediapb.JobStatusResponse, error) {
	s.mu.RLock()
	rec, ok := s.jobs[req.GetJobId()]
	if !ok {
		s.mu.RUnlock()
		return nil, status.Errorf(codes.NotFound, "job %s not found", req.GetJobId())
	}
	resp := &mediapb.JobStatusResponse{
		JobId:           rec.jobID,
		Status:          rec.status,
		ProgressPercent: rec.progressPercent,
		CompletedAt:     rec.completedAt,
	}
	s.mu.RUnlock()

	return resp, nil
}

func (s *server) TrackProgress(req *mediapb.GetJobStatusRequest, stream mediapb.MediaService_TrackProgressServer) error {
	jobID := req.GetJobId()

	s.mu.RLock()
	_, ok := s.jobs[jobID]
	s.mu.RUnlock()
	if !ok {
		return status.Errorf(codes.NotFound, "job %s not found", jobID)
	}

	log.Printf("[STREAM] Client connected to track progress for JobID=%s", jobID)

	stages := []struct {
		percent int32
		stage   string
	}{
		{25, "Demuxing input stream"},
		{50, "Encoding video frames"},
		{75, "Remuxing audio and headers"},
		{100, "Process completed successfully"},
	}

	for _, st := range stages {
		select {
		case <-stream.Context().Done():
			log.Printf("[STREAM] Client canceled tracking for JobID=%s", jobID)
			return status.Error(codes.Canceled, "Client canceled tracking")
		case <-time.After(400 * time.Millisecond):
			isDone := st.percent == 100

			s.mu.Lock()
			if rec, exists := s.jobs[jobID]; exists {
				rec.progressPercent = st.percent
				if isDone {
					rec.status = "COMPLETED"
					rec.completedAt = time.Now().Unix()
				} else {
					rec.status = "PROCESSING"
				}
			}
			s.mu.Unlock()

			update := &mediapb.ProgressUpdate{
				JobId:           jobID,
				CurrentStage:    st.stage,
				ProgressPercent: st.percent,
				IsCompleted:     isDone,
			}
			if err := stream.Send(update); err != nil {
				return err
			}
			log.Printf("[STREAM] JobID=%s -> Sent stage %q (%d%%)", jobID, st.stage, st.percent)
		}
	}

	log.Printf("[STREAM] Progress tracking finished for JobID=%s", jobID)
	return nil
}

func serverInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	start := time.Now()
	clientAddr := "unknown"
	if p, ok := peer.FromContext(ctx); ok && p.Addr != nil {
		clientAddr = p.Addr.String()
	}

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		err := status.Error(codes.Unauthenticated, "Invalid or missing API key")
		log.Printf("[INTERCEPTOR] Unary call Method=%s Client=%s Auth=REJECTED Status=%s Duration=%v",
			info.FullMethod, clientAddr, status.Code(err), time.Since(start))
		return nil, err
	}

	tokens := md.Get("x-api-key")
	if len(tokens) == 0 || tokens[0] != validAPIKey {
		err := status.Error(codes.Unauthenticated, "Invalid or missing API key")
		log.Printf("[INTERCEPTOR] Unary call Method=%s Client=%s Auth=REJECTED Status=%s Duration=%v",
			info.FullMethod, clientAddr, status.Code(err), time.Since(start))
		return nil, err
	}

	resp, err := handler(ctx, req)
	stCode := codes.OK
	if err != nil {
		stCode = status.Code(err)
	}

	log.Printf("[INTERCEPTOR] Unary call Method=%s Client=%s Auth=SUCCESS Status=%s Duration=%v",
		info.FullMethod, clientAddr, stCode, time.Since(start))
	return resp, err
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen on :50051: %v", err)
	}

	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(serverInterceptor))
	mediapb.RegisterMediaServiceServer(grpcServer, newServer())

	log.Println("[SERVER] Starting Media Processing gRPC service on :50051...")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve gRPC: %v", err)
	}
}
