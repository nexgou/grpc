package grpc

import (
	"github.com/nexgou/server/src/common"
	"github.com/nexgou/server/src/config"
	"github.com/nexgou/server/src/core"
	"github.com/nexgou/server/src/logger"
)

// Module is a ready-to-use Nexgou module that registers and exports GRPCService.
// GRPCService manages a gRPC server (for registering service implementations and
// starting the listener) and provides a Dial helper for creating gRPC clients.
//
// Required/optional environment variables:
//
//	GRPC_HOST      = "0.0.0.0"   (default) — bind address for the gRPC server
//	GRPC_PORT      = "50051"      (default) — TCP port for the gRPC server
//	GRPC_TLS       = "false"      (default) — enable TLS ("true"/"1"/"yes")
//	GRPC_CERT_FILE = ""           — path to TLS certificate file (PEM)
//	GRPC_KEY_FILE  = ""           — path to TLS private key file (PEM)
//
// Usage:
//
//	var AppModule = nexgou.Module(nexgou.ModuleOptions{
//	    Imports: []nexgou.IModule{
//	        nexgou.ConfigModule,
//	        nexgou.LogModule,
//	        grpc.Module,
//	    },
//	})
//
//	func NewGreeterController(g *grpc.GRPCService) *GreeterController {
//	    pb.RegisterGreeterServer(g.Server(), &GreeterImpl{})
//	    return &GreeterController{g: g}
//	}
//
//	// In your bootstrap:
//	//   g.Start()
//	//   defer g.Stop()
var Module common.IModule = core.NewModule(common.ModuleOptions{
	Imports: []common.IModule{
		config.ConfigModule,
		logger.LogModule,
	},
	Providers: []any{NewGRPCService},
	Exports:   []any{NewGRPCService},
})
