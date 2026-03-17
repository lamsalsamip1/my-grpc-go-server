package grpc

import (
	"fmt"
	"log"
	"net"

	"github.com/lamsalsamip1/Protobuf/protogen/go/proto/hello"
	"github.com/lamsalsamip1/my-grpc-go-server/internal/port"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type GrpcAdapter struct {
	helloService port.HelloServicePort
	grpcPort     int
	server       *grpc.Server
	hello.HelloServiceServer
}

func NewGrpcAdapter(helloService port.HelloServicePort, grpcPort int) *GrpcAdapter {
	return &GrpcAdapter{
		helloService: helloService,
		grpcPort:     grpcPort,
	}
}

func (a *GrpcAdapter) Run() error {
	var err error
	listen, err := net.Listen("tcp", fmt.Sprintf(":%d", a.grpcPort))
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %w", a.grpcPort, err)
	}
	log.Printf("gRPC server is listening on port %d\n", a.grpcPort)

	grpcServer := grpc.NewServer()
	a.server = grpcServer

	hello.RegisterHelloServiceServer(grpcServer, a)
	reflection.Register(grpcServer)

	if err = grpcServer.Serve(listen); err != nil {
		return fmt.Errorf("failed to serve gRPC server: %w", err)
	}

	return nil
}

func (a *GrpcAdapter) Stop() {
	a.server.GracefulStop()
}
