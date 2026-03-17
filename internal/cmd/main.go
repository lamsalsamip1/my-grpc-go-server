package main

import (
	"log"

	mygrpc "github.com/lamsalsamip1/my-grpc-go-server/internal/adapter/grpc"
	app "github.com/lamsalsamip1/my-grpc-go-server/internal/application"
)

func main() {
	log.SetFlags(0)
	log.SetOutput(log.Writer())

	helloService := &app.HelloService{}

	grpcAdapter := mygrpc.NewGrpcAdapter(helloService, 50051)

	grpcAdapter.Run()
}
