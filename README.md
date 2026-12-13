# gRPC + OAuth2 Demo (Go)

This is a minimal working example showing how to secure a gRPC service using OAuth2-style bearer tokens.

## 🧩 Structure
```
grpc-oauth/
├── main.go
├── auth.go
├── hello.proto
└── pqsec/        # post-quantum mutual TLS
```

## 🛠️ Setup

Requires Go 1.27+ and `protoc`.

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
protoc --go_out=. --go_opt=module=grpc-oauth \
       --go-grpc_out=. --go-grpc_opt=module=grpc-oauth hello.proto
go mod tidy
go run . certs                     # once; certificates last 24 hours
go run . server
go run . client valid-demo-token   # in another terminal
go run . client bad-token
```

To reissue certificates, delete `certs/` and run `go run . certs` again.
Never commit `certs/`: it holds private keys.

✅ Expected output:
```
Response: Hello, OAuth2!
```

❌ Invalid token:
```
rpc error: code = Unauthenticated desc = invalid token
```

---
© 2025 gRPC OAuth Demo
