# Практична робота № 7: Реалізація міжсервісної взаємодії за протоколом gRPC

Виконав: студент групи КН-43 Коштура Нікіта Богданович

## Опис проєкту

Мікросервіс **Media Processing Service** (`media-service`) на мові Go, що реалізує міжсервісну взаємодію за протоколом **gRPC** із використанням **Protocol Buffers (proto3)**:

- **Unary RPC**:
  - `SubmitJob(ProcessMediaRequest) returns (JobResponse)` — реєстрація завдання на конвертацію медіафайлу в потокобезпечному сховищі (`sync.RWMutex`).
  - `GetJobStatus(GetJobStatusRequest) returns (JobStatusResponse)` — отримання поточного стану завдання або стандартизованої помилки `codes.NotFound`.
- **Server Streaming RPC**:
  - `TrackProgress(GetJobStatusRequest) returns (stream ProgressUpdate)` — потокове надсилання етапів обробки (25%, 50%, 75%, 100%) з відстеженням скасування клієнтського контексту (`stream.Context().Done()`).
- **Unary Interceptor**:
  - Перевірка сервісного токена `x-api-key: secret-media-token` через gRPC Metadata (`codes.Unauthenticated` при відсутності чи помилковому ключі).
  - Логування методу, адреси клієнта (`peer.FromContext`), статусу та тривалості обробки (`time.Since`).

## Структура проєкту

```text
Lab-07/
├── cmd/
│   ├── client/main.go        # Консольний Go-клієнт (негативний + позитивний сценарії)
│   └── server/main.go        # gRPC-сервер на :50051 з Unary Interceptor
├── proto/
│   ├── media.proto           # Protobuf-контракт
│   ├── media.pb.go           # Згенеровані структури повідомлень
│   └── media_grpc.pb.go      # Згенеровані клієнтський стаб та серверний інтерфейс
├── go.mod
├── go.sum
└── README.md
```

## Інструкція із запуску

1. (Опційно) Повторна генерація коду з `.proto`:
   ```bash
   protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/media.proto
   ```
2. Запуск gRPC-сервера:
   ```bash
   go run ./cmd/server
   ```
3. В іншому терміналі — запуск консольного клієнта:
   ```bash
   go run ./cmd/client
   ```

## Результат роботи програми

### Вивід клієнта (`cmd/client/main.go`)

```text
=== Media Processing Service CLI Client ===

[Step 1] Attempting RPC call WITHOUT authentication metadata...
[ERROR] Server responded with gRPC error: rpc error: code = Unauthenticated desc = Invalid or missing API key
[INFO] Authentication enforcement verified successfully.

[Step 2] Sending SubmitJob request with valid metadata (x-api-key: secret-media-token)...
[SUCCESS] Job created successfully:
  - Job ID:       c693c6d7-d5e2-4a6d-bdc7-f25d4c4bf6de
  - Initial State: QUEUED
  - Submitted At: 2026-11-27 21:32:19

[Step 3] Subscribing to Server Streaming: TrackProgress...
  [25%] Demuxing input stream...
  [50%] Encoding video frames...
  [75%] Remuxing audio and headers...
  [100%] Process completed successfully!

[Step 4] Checking final job status via GetJobStatus RPC...
  - Current Status: COMPLETED
  - Progress:       100%
  - Completed At:   2026-11-27 21:32:20

=== Processing pipeline finished successfully ===
```

### Логи сервера (`cmd/server/main.go`)

```text
2026/11/27 21:32:17 [SERVER] Starting Media Processing gRPC service on :50051...
2026/11/27 21:32:19 [INTERCEPTOR] Unary call Method=/media.MediaService/SubmitJob Client=[::1]:52810 Auth=REJECTED Status=Unauthenticated Duration=0s
2026/11/27 21:32:19 [STORAGE] Job registered: ID=c693c6d7-d5e2-4a6d-bdc7-f25d4c4bf6de Filename=input_video.mov TargetFormat=MEDIA_FORMAT_MP4 Status=QUEUED
2026/11/27 21:32:19 [INTERCEPTOR] Unary call Method=/media.MediaService/SubmitJob Client=[::1]:52810 Auth=SUCCESS Status=OK Duration=509.2µs
2026/11/27 21:32:19 [STREAM] Client connected to track progress for JobID=c693c6d7-d5e2-4a6d-bdc7-f25d4c4bf6de
2026/11/27 21:32:19 [STREAM] JobID=c693c6d7-d5e2-4a6d-bdc7-f25d4c4bf6de -> Sent stage "Demuxing input stream" (25%)
2026/11/27 21:32:19 [STREAM] JobID=c693c6d7-d5e2-4a6d-bdc7-f25d4c4bf6de -> Sent stage "Encoding video frames" (50%)
2026/11/27 21:32:20 [STREAM] JobID=c693c6d7-d5e2-4a6d-bdc7-f25d4c4bf6de -> Sent stage "Remuxing audio and headers" (75%)
2026/11/27 21:32:20 [STREAM] JobID=c693c6d7-d5e2-4a6d-bdc7-f25d4c4bf6de -> Sent stage "Process completed successfully" (100%)
2026/11/27 21:32:20 [STREAM] Progress tracking finished for JobID=c693c6d7-d5e2-4a6d-bdc7-f25d4c4bf6de
2026/11/27 21:32:20 [INTERCEPTOR] Unary call Method=/media.MediaService/GetJobStatus Client=[::1]:52810 Auth=SUCCESS Status=OK Duration=0s
```
