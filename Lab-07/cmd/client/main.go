package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	mediapb "media-service/proto"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to gRPC server: %v", err)
	}
	defer conn.Close()

	client := mediapb.NewMediaServiceClient(conn)

	fmt.Println("=== Media Processing Service CLI Client ===")
	fmt.Println()

	// Step 1: Negative scenario without authentication metadata
	fmt.Println("[Step 1] Attempting RPC call WITHOUT authentication metadata...")
	unauthCtx, cancelUnauth := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelUnauth()

	_, err = client.SubmitJob(unauthCtx, &mediapb.ProcessMediaRequest{
		ClientId:     "cli-client-01",
		Filename:     "input_video.mov",
		TargetFormat: mediapb.MediaFormat_MEDIA_FORMAT_MP4,
		QualityLevel: 85,
	})
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.Unauthenticated {
			fmt.Printf("[ERROR] Server responded with gRPC error: %v\n", err)
			fmt.Println("[INFO] Authentication enforcement verified successfully.")
		} else {
			log.Fatalf("Unexpected error during unauthenticated call: %v", err)
		}
	}
	fmt.Println()

	// Step 2: Authenticated SubmitJob call
	fmt.Println("[Step 2] Sending SubmitJob request with valid metadata (x-api-key: secret-media-token)...")
	authCtx := metadata.NewOutgoingContext(
		context.Background(),
		metadata.Pairs("x-api-key", "secret-media-token"),
	)

	submitResp, err := client.SubmitJob(authCtx, &mediapb.ProcessMediaRequest{
		ClientId:     "cli-client-01",
		Filename:     "input_video.mov",
		TargetFormat: mediapb.MediaFormat_MEDIA_FORMAT_MP4,
		QualityLevel: 85,
	})
	if err != nil {
		log.Fatalf("SubmitJob failed: %v", err)
	}

	fmt.Println("[SUCCESS] Job created successfully:")
	fmt.Printf("  - Job ID:       %s\n", submitResp.GetJobId())
	fmt.Printf("  - Initial State: %s\n", submitResp.GetStatus())
	fmt.Printf("  - Submitted At: %s\n\n", time.Unix(submitResp.GetCreatedAt(), 0).Format("2006-01-02 15:04:05"))

	// Step 3: Server Streaming TrackProgress
	fmt.Println("[Step 3] Subscribing to Server Streaming: TrackProgress...")
	stream, err := client.TrackProgress(authCtx, &mediapb.GetJobStatusRequest{
		JobId: submitResp.GetJobId(),
	})
	if err != nil {
		log.Fatalf("TrackProgress failed: %v", err)
	}

	for {
		update, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("Error receiving stream update: %v", err)
		}
		suffix := "..."
		if update.GetIsCompleted() {
			suffix = "!"
		}
		fmt.Printf("  [%d%%] %s%s\n", update.GetProgressPercent(), update.GetCurrentStage(), suffix)
	}
	fmt.Println()

	// Step 4: Final GetJobStatus check
	fmt.Println("[Step 4] Checking final job status via GetJobStatus RPC...")
	statusResp, err := client.GetJobStatus(authCtx, &mediapb.GetJobStatusRequest{
		JobId: submitResp.GetJobId(),
	})
	if err != nil {
		log.Fatalf("GetJobStatus failed: %v", err)
	}

	fmt.Printf("  - Current Status: %s\n", statusResp.GetStatus())
	fmt.Printf("  - Progress:       %d%%\n", statusResp.GetProgressPercent())
	fmt.Printf("  - Completed At:   %s\n\n", time.Unix(statusResp.GetCompletedAt(), 0).Format("2006-01-02 15:04:05"))

	fmt.Println("=== Processing pipeline finished successfully ===")
}
