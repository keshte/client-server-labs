# Розробка застосувань клієнт-серверної архітектури

Виконав: студент групи КН-43 Коштура Нікіта Богданович

Репозиторій містить практичні та лабораторні роботи з дисципліни «Розробка застосувань клієнт-серверної архітектури».

## Структура робіт

| Робота | Тема | Стек |
| :--- | :--- | :--- |
| [Lab-01](./Lab-01) | Базові конструкції, структури даних та конкурентність у Go (HTTP URL Health Checker) | Go (goroutines, channels, sync) |
| [Lab-02](./Lab-02) | Сокетне програмування та обмін повідомленнями по TCP/UDP (Device & Dispatcher Gateway) | Go (net, TCP/UDP sockets, Broadcast, Graceful Shutdown) |
| [Lab-03](./Lab-03) | Налаштування захищеного каналу mTLS та протокол SMTP (Secure Alert Gateway) | Go (crypto/tls, PKI X.509, mTLS, net/smtp, MIME, Base64) |
| [Lab-04](./Lab-04) | Побудова REST API з використанням маршрутизатора Chi (Device Registry API) | Go, Chi v5, REST CRUD, Middleware, RWMutex, RFC 7807 |
| [Lab-05](./Lab-05) | Розробка REST-сервісу на базі фреймворку Gin та СУБД PostgreSQL (Incident Tracker API) | Go, Gin, GORM, PostgreSQL/SQLite, bcrypt, JWT Auth Middleware, Swagger UI |
| [Lab-06](./Lab-06) | Комунікація в реальному часі засобами SSE та WebSockets (Real-Time Operations Gateway) | Go, Gorilla WebSocket, SSE Flusher, Hub Pattern, Rooms, Heartbeat Ping/Pong, Web UI |
| [Lab-07](./Lab-07) | Реалізація міжсервісної взаємодії за протоколом gRPC (Media Processing Service) | Go, gRPC, Protocol Buffers (proto3), Server Streaming, Unary Interceptors, Metadata |
