// Package grpc provides a gRPC server and client module for Nexgou applications.
// It wraps google.golang.org/grpc and exposes service registration, server lifecycle
// management, and a Dial helper for creating outbound gRPC connections.
//
// Configuration is read from environment variables:
//
//	GRPC_HOST      — bind address for the gRPC server (default: "0.0.0.0")
//	GRPC_PORT      — TCP port for the gRPC server    (default: "50051")
//	GRPC_TLS       — enable TLS transport             (default: false)
//	GRPC_CERT_FILE — path to TLS certificate (PEM)    (required if GRPC_TLS=true)
//	GRPC_KEY_FILE  — path to TLS private key (PEM)    (required if GRPC_TLS=true)
//
// Usage:
//
//	// Register a generated gRPC service implementation and start the server:
//	func NewOrderService(g *grpc.GRPCService) *OrderService {
//	    pb.RegisterOrderServiceServer(g.Server(), &orderImpl{})
//	    return &OrderService{g: g}
//	}
//
//	// In application bootstrap:
//	//   if err := orderSvc.g.Start(); err != nil { log.Fatal(err) }
//	//   defer orderSvc.g.Stop()
//
//	// Dial an outbound gRPC server:
//	func NewPaymentClient(g *grpc.GRPCService) *PaymentClient {
//	    conn, err := g.Dial("payment-svc:50051")
//	    // ...
//	    return &PaymentClient{cc: pb.NewPaymentClient(conn)}
//	}
package grpc

import (
	"crypto/tls"
	"fmt"
	"net"
	"sync"

	gogrpc "google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/nexgou/server/src/config"
	"github.com/nexgou/server/src/logger"
)

// GRPCService manages a gRPC server and provides a Dial helper for gRPC clients.
// It is safe for concurrent use.
type GRPCService struct {
	server *gogrpc.Server
	addr   string
	mu     sync.Mutex
	ln     net.Listener
	log    *logger.ScopedLogger
}

// NewGRPCService creates a GRPCService and configures the underlying gRPC server.
// The server is not started until Start is called.
// Depends on *config.ConfigService and *logger.LoggerService.
func NewGRPCService(cfg *config.ConfigService, log *logger.LoggerService) *GRPCService {
	host := cfg.GetOrDefault("GRPC_HOST", "0.0.0.0")
	port := cfg.GetOrDefault("GRPC_PORT", "50051")
	addr := net.JoinHostPort(host, port)

	useTLS := cfg.GetBool("GRPC_TLS", false)

	svc := &GRPCService{
		addr: addr,
		log:  log.WithContext("GRPCService"),
	}

	var serverOpts []gogrpc.ServerOption

	if useTLS {
		certFile := cfg.GetOrDefault("GRPC_CERT_FILE", "")
		keyFile := cfg.GetOrDefault("GRPC_KEY_FILE", "")

		if certFile == "" || keyFile == "" {
			svc.log.Warn("TLS enabled but GRPC_CERT_FILE or GRPC_KEY_FILE not set — falling back to insecure")
		} else {
			cert, err := tls.LoadX509KeyPair(certFile, keyFile)
			if err != nil {
				svc.log.Warn("failed to load TLS credentials — falling back to insecure",
					"cert", certFile, "key", keyFile, "err", err)
			} else {
				tlsCfg := &tls.Config{
					Certificates: []tls.Certificate{cert},
					MinVersion:   tls.VersionTLS12,
				}
				serverOpts = append(serverOpts, gogrpc.Creds(credentials.NewTLS(tlsCfg)))
				svc.log.Info("TLS enabled", "cert", certFile)
			}
		}
	}

	svc.server = gogrpc.NewServer(serverOpts...)
	svc.log.Info("configured", "addr", addr, "tls", useTLS)
	return svc
}

// Server returns the underlying *grpc.Server so callers can register
// generated service implementations:
//
//	pb.RegisterGreeterServer(g.Server(), &myGreeter{})
func (s *GRPCService) Server() *gogrpc.Server { return s.server }

// RegisterService registers a gRPC service descriptor and its implementation
// on the underlying server. This is a convenience wrapper around
// grpc.Server.RegisterService.
//
//	g.RegisterService(&pb.Greeter_ServiceDesc, &myGreeter{})
func (s *GRPCService) RegisterService(desc *gogrpc.ServiceDesc, impl any) {
	s.server.RegisterService(desc, impl)
	s.log.Debug("service registered", "service", desc.ServiceName)
}

// Start binds the TCP listener and starts serving gRPC requests in a new
// goroutine. It returns an error if the listener cannot be opened.
// Call Stop to perform a graceful shutdown.
func (s *GRPCService) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.ln != nil {
		return fmt.Errorf("grpc: server already started on %s", s.addr)
	}

	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("grpc: listen %s: %w", s.addr, err)
	}
	s.ln = ln

	go func() {
		s.log.Info("listening", "addr", s.addr)
		if err := s.server.Serve(ln); err != nil {
			s.log.Info("server stopped", "err", err)
		}
	}()

	return nil
}

// Stop performs a graceful shutdown: it stops accepting new RPCs and blocks
// until all pending RPCs have completed.
func (s *GRPCService) Stop() {
	s.server.GracefulStop()
	s.log.Info("stopped")
}

// ForceStop immediately closes all connections and terminates the server.
// Prefer Stop for graceful shutdown.
func (s *GRPCService) ForceStop() {
	s.server.Stop()
	s.log.Info("force stopped")
}

// Addr returns the listening address, e.g. "0.0.0.0:50051".
func (s *GRPCService) Addr() string { return s.addr }

// Dial creates a new gRPC client connection to the given target.
// By default the connection is insecure; pass grpc.WithTransportCredentials
// or other options to override.
//
//	conn, err := g.Dial("payment-svc:50051")
//	if err != nil { ... }
//	defer conn.Close()
//	client := pb.NewPaymentClient(conn)
func (s *GRPCService) Dial(target string, opts ...gogrpc.DialOption) (*gogrpc.ClientConn, error) {
	defaults := []gogrpc.DialOption{
		gogrpc.WithTransportCredentials(insecure.NewCredentials()),
	}
	// User-supplied options override defaults when they specify the same option.
	allOpts := append(defaults, opts...)

	conn, err := gogrpc.NewClient(target, allOpts...)
	if err != nil {
		return nil, fmt.Errorf("grpc: dial %q: %w", target, err)
	}
	s.log.Debug("client connected", "target", target)
	return conn, nil
}

// DialTLS creates a new gRPC client connection using TLS credentials loaded
// from the given certificate file (PEM). Pass an empty certFile to use the
// system CA pool.
//
//	conn, err := g.DialTLS("payment-svc:50051", "")  // system CA
//	conn, err := g.DialTLS("payment-svc:50051", "ca.pem")
func (s *GRPCService) DialTLS(target, certFile string, opts ...gogrpc.DialOption) (*gogrpc.ClientConn, error) {
	var creds credentials.TransportCredentials
	if certFile == "" {
		creds = credentials.NewClientTLSFromCert(nil, "")
	} else {
		var err error
		creds, err = credentials.NewClientTLSFromFile(certFile, "")
		if err != nil {
			return nil, fmt.Errorf("grpc: load TLS cert %q: %w", certFile, err)
		}
	}

	allOpts := append([]gogrpc.DialOption{gogrpc.WithTransportCredentials(creds)}, opts...)
	conn, err := gogrpc.NewClient(target, allOpts...)
	if err != nil {
		return nil, fmt.Errorf("grpc: dial TLS %q: %w", target, err)
	}
	s.log.Debug("client connected (TLS)", "target", target)
	return conn, nil
}
