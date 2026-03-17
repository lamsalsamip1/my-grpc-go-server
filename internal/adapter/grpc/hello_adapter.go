package grpc

import (
	"context"
	"strings"
	"time"

	"github.com/lamsalsamip1/Protobuf/protogen/go/proto/hello"
	"google.golang.org/grpc"
)

func (a GrpcAdapter) SayHello(ctx context.Context, req *hello.HelloRequest) (*hello.HelloResponse, error) {

	greet := a.helloService.GenerateHello(req.GetName())

	return &hello.HelloResponse{Message: greet}, nil
}

func (a GrpcAdapter) SayHelloToEveryone(stream grpc.ClientStreamingServer[hello.HelloRequest, hello.HelloResponse]) error {
	var greetings []string

	for {
		req, err := stream.Recv()
		if err != nil {
			break
		}
		greetings = append(greetings, a.helloService.GenerateHello(req.GetName()))
	}

	return stream.SendAndClose(&hello.HelloResponse{Message: strings.Join(greetings, " ")})
}

func (a GrpcAdapter) SayManyHellos(req *hello.HelloRequest, stream grpc.ServerStreamingServer[hello.HelloResponse]) error {
	for i := 0; i < 10; i++ {
		greet := a.helloService.GenerateHello(req.GetName())
		if err := stream.Send(&hello.HelloResponse{Message: greet}); err != nil {
			return err
		}
		time.Sleep(500 * time.Millisecond)
	}
	return nil
}
