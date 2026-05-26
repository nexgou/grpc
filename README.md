> **[English](#grpc-module)** | **[Español](#módulo-grpc)**

---

# gRPC Module

A gRPC server and client module for [Nexgou](https://github.com/nexgou/server) applications, built on top of [google.golang.org/grpc](https://pkg.go.dev/google.golang.org/grpc).

## When to use

- High-performance inter-service communication (microservices)
- Strongly-typed contracts via Protobuf schemas
- Bi-directional or server/client streaming RPCs
- When you need both a gRPC server and outbound gRPC clients in the same service

## Installation

```bash
go get github.com/nexgou/server/src/module/grpc
```

## Configuration

| Variable | Default | Description |
|---|---|---|
| `GRPC_HOST` | `0.0.0.0` | Bind address for the gRPC server |
| `GRPC_PORT` | `50051` | TCP port for the gRPC server |
| `GRPC_TLS` | `false` | Enable TLS (`true`/`1`/`yes`) |
| `GRPC_CERT_FILE` | — | Path to TLS certificate (PEM), required if TLS enabled |
| `GRPC_KEY_FILE` | — | Path to TLS private key (PEM), required if TLS enabled |

## Module wiring

```go
import "github.com/nexgou/server/src/module/grpc"

var AppModule = nexgou.Module(nexgou.ModuleOptions{
    Imports: []nexgou.IModule{
        nexgou.ConfigModule,
        nexgou.LogModule,
        grpc.Module,
    },
})
```

## API Reference

### `GRPCService`

#### Server side

| Method | Signature | Description |
|---|---|---|
| `Server` | `() *grpc.Server` | Returns the underlying `*grpc.Server` (escape hatch) |
| `RegisterService` | `(desc *grpc.ServiceDesc, impl any)` | Registers a generated service implementation |
| `Start` | `() error` | Opens the TCP listener and starts serving in a goroutine |
| `Stop` | `()` | Graceful shutdown — waits for in-flight RPCs to finish |
| `ForceStop` | `()` | Immediate shutdown — drops all connections |
| `Addr` | `() string` | Returns the bind address (`host:port`) |

#### Client side

| Method | Signature | Description |
|---|---|---|
| `Dial` | `(target string, opts ...grpc.DialOption) (*grpc.ClientConn, error)` | Creates an insecure client connection (override with opts) |
| `DialTLS` | `(target, certFile string, opts ...grpc.DialOption) (*grpc.ClientConn, error)` | Creates a TLS client connection |

## Usage examples

### Server — register and start

```go
// greeter.pb.go is generated from your .proto file
// pb.RegisterGreeterServer, pb.GreeterServer, etc. are generated types.

func NewGreeterController(g *grpc.GRPCService) *GreeterController {
    g.RegisterService(&pb.Greeter_ServiceDesc, &greeterImpl{})
    return &GreeterController{g: g}
}

type greeterImpl struct {
    pb.UnimplementedGreeterServer
}

func (s *greeterImpl) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
    return &pb.HelloReply{Message: "Hello, " + req.Name}, nil
}

// In application bootstrap:
func main() {
    app := nexgou.CreateApp(AppModule)
    grpcSvc := app.Get[*grpc.GRPCService]()
    if err := grpcSvc.Start(); err != nil {
        log.Fatal(err)
    }
    defer grpcSvc.Stop()
    app.Listen(":3000")
}
```

### Client — dial and call

```go
func NewPaymentService(g *grpc.GRPCService) *PaymentService {
    conn, err := g.Dial("payment-svc:50051")
    if err != nil {
        log.Fatal(err)
    }
    return &PaymentService{
        client: pb.NewPaymentServiceClient(conn),
        conn:   conn,
    }
}

func (s *PaymentService) Charge(ctx context.Context, amount int64) error {
    _, err := s.client.Charge(ctx, &pb.ChargeRequest{Amount: amount})
    return err
}
```

### Client with TLS

```go
conn, err := g.DialTLS("secure-svc:50051", "ca.pem")
// or with system CA pool:
conn, err := g.DialTLS("secure-svc:50051", "")
```

### Server with TLS (env-based)

```
GRPC_TLS=true
GRPC_CERT_FILE=/etc/certs/server.crt
GRPC_KEY_FILE=/etc/certs/server.key
```

---

---

# Módulo gRPC

Módulo gRPC servidor y cliente para aplicaciones [Nexgou](https://github.com/nexgou/server), construido sobre [google.golang.org/grpc](https://pkg.go.dev/google.golang.org/grpc).

## Cuándo usarlo

- Comunicación de alto rendimiento entre servicios (microservicios)
- Contratos fuertemente tipados mediante esquemas Protobuf
- RPCs de streaming bidireccional o server/client
- Cuando necesitas tanto un servidor gRPC como clientes gRPC salientes en el mismo servicio

## Instalación

```bash
go get github.com/nexgou/server/src/module/grpc
```

## Configuración

| Variable | Por defecto | Descripción |
|---|---|---|
| `GRPC_HOST` | `0.0.0.0` | Dirección de escucha del servidor gRPC |
| `GRPC_PORT` | `50051` | Puerto TCP del servidor gRPC |
| `GRPC_TLS` | `false` | Activar TLS (`true`/`1`/`yes`) |
| `GRPC_CERT_FILE` | — | Ruta al certificado TLS (PEM), requerido si TLS activado |
| `GRPC_KEY_FILE` | — | Ruta a la clave privada TLS (PEM), requerido si TLS activado |

## Registro del módulo

```go
import "github.com/nexgou/server/src/module/grpc"

var AppModule = nexgou.Module(nexgou.ModuleOptions{
    Imports: []nexgou.IModule{
        nexgou.ConfigModule,
        nexgou.LogModule,
        grpc.Module,
    },
})
```

## Referencia de la API

### `GRPCService`

#### Lado servidor

| Método | Firma | Descripción |
|---|---|---|
| `Server` | `() *grpc.Server` | Devuelve el `*grpc.Server` subyacente (escape hatch) |
| `RegisterService` | `(desc *grpc.ServiceDesc, impl any)` | Registra una implementación de servicio generada |
| `Start` | `() error` | Abre el listener TCP y comienza a servir en una goroutine |
| `Stop` | `()` | Apagado graceful — espera a que los RPCs en vuelo terminen |
| `ForceStop` | `()` | Apagado inmediato — cierra todas las conexiones |
| `Addr` | `() string` | Devuelve la dirección de escucha (`host:puerto`) |

#### Lado cliente

| Método | Firma | Descripción |
|---|---|---|
| `Dial` | `(target string, opts ...grpc.DialOption) (*grpc.ClientConn, error)` | Crea una conexión de cliente sin TLS (sobreescribible con opts) |
| `DialTLS` | `(target, certFile string, opts ...grpc.DialOption) (*grpc.ClientConn, error)` | Crea una conexión de cliente con TLS |

## Ejemplos de uso

### Servidor — registrar e iniciar

```go
func NewGreeterController(g *grpc.GRPCService) *GreeterController {
    g.RegisterService(&pb.Greeter_ServiceDesc, &greeterImpl{})
    return &GreeterController{g: g}
}

type greeterImpl struct {
    pb.UnimplementedGreeterServer
}

func (s *greeterImpl) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
    return &pb.HelloReply{Message: "Hola, " + req.Name}, nil
}

// En el bootstrap:
func main() {
    app := nexgou.CreateApp(AppModule)
    grpcSvc := app.Get[*grpc.GRPCService]()
    if err := grpcSvc.Start(); err != nil {
        log.Fatal(err)
    }
    defer grpcSvc.Stop()
    app.Listen(":3000")
}
```

### Cliente — marcar y llamar

```go
func NewPaymentService(g *grpc.GRPCService) *PaymentService {
    conn, err := g.Dial("payment-svc:50051")
    if err != nil {
        log.Fatal(err)
    }
    return &PaymentService{
        client: pb.NewPaymentServiceClient(conn),
        conn:   conn,
    }
}

func (s *PaymentService) Cobrar(ctx context.Context, monto int64) error {
    _, err := s.client.Charge(ctx, &pb.ChargeRequest{Amount: monto})
    return err
}
```

### Cliente con TLS

```go
// Con CA personalizada:
conn, err := g.DialTLS("secure-svc:50051", "ca.pem")
// Con CA del sistema:
conn, err := g.DialTLS("secure-svc:50051", "")
```

### Servidor con TLS (configurado por env)

```
GRPC_TLS=true
GRPC_CERT_FILE=/etc/certs/server.crt
GRPC_KEY_FILE=/etc/certs/server.key
```
