package grpc

import (
	"context"

	"github.com/lamsalsamip1/Protobuf/protogen/go/proto/hello"
)

func (a GrpcAdapter) SayHello(ctx context.Context, req *hello.HelloRequest) (*hello.HelloResponse, error) {

	greet := a.helloService.GenerateHello(req.GetName())

	return &hello.HelloResponse{Message: greet}, nil
}
