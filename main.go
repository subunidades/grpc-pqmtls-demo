package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net"
	"os"

	"grpc-oauth/pqsec"
	pb "grpc-oauth/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
)

// ==== Certificates ====

const certDir = "certs/"

// issueCerts writes a fresh CA certificate plus server and client key pairs.
func issueCerts() error {
	if err := os.MkdirAll(certDir, 0o700); err != nil {
		return err
	}
	ca, err := pqsec.NewCA("demo-ca")
	if err != nil {
		return err
	}
	srv, err := ca.IssueServer("localhost")
	if err != nil {
		return err
	}
	cli, err := ca.IssueClient("demo-client")
	if err != nil {
		return err
	}
	if err := ca.SaveCert(certDir + "ca.pem"); err != nil {
		return err
	}
	if err := pqsec.Save(srv, certDir+"server.pem", certDir+"server.key"); err != nil {
		return err
	}
	return pqsec.Save(cli, certDir+"client.pem", certDir+"client.key")
}

func loadCerts(name string) (tls.Certificate, *x509.CertPool) {
	cert, err := tls.LoadX509KeyPair(certDir+name+".pem", certDir+name+".key")
	if err != nil {
		log.Fatalf("Failed to load certificate: %v", err)
	}
	caPEM, err := os.ReadFile(certDir + "ca.pem")
	if err != nil {
		log.Fatalf("Failed to load CA: %v", err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caPEM) {
		log.Fatal("Invalid CA file")
	}
	return cert, roots
}

// ==== Server implementation ====

type greeterServer struct {
	pb.UnimplementedGreeterServer
}

func (s *greeterServer) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	return &pb.HelloReply{Message: "Hello, " + req.Name + "!"}, nil
}

func startServer() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	cert, roots := loadCerts("server")
	s := grpc.NewServer(
		grpc.Creds(credentials.NewTLS(pqsec.ServerConfig(cert, roots))),
		grpc.UnaryInterceptor(authInterceptor),
	)
	pb.RegisterGreeterServer(s, &greeterServer{})

	log.Println("Server running on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

// ==== Client ====

func startClient(token string) {
	cert, roots := loadCerts("client")
	creds := credentials.NewTLS(pqsec.ClientConfig(cert, roots, "localhost"))
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(creds))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewGreeterClient(conn)

	md := metadata.Pairs("authorization", fmt.Sprintf("Bearer %s", token))
	ctx := metadata.NewOutgoingContext(context.Background(), md)

	resp, err := client.SayHello(ctx, &pb.HelloRequest{Name: "OAuth2"})
	if err != nil {
		log.Fatalf("RPC failed: %v", err)
	}

	fmt.Println("Response:", resp.Message)
}

// ==== Main ====

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . [certs|server|client <token>]")
		return
	}

	switch os.Args[1] {
	case "certs":
		if err := issueCerts(); err != nil {
			log.Fatalf("Failed to issue certificates: %v", err)
		}
	case "server":
		startServer()
	case "client":
		if len(os.Args) < 3 {
			fmt.Println("Usage: go run . client <token>")
			return
		}
		startClient(os.Args[2])
	default:
		fmt.Println("Unknown command")
	}
}
