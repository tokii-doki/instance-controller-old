package main

import (
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"instance-controller/internal"
	"instance-controller/internal/handlers/api"
	rpc "instance-controller/proto"
	"log"
	"net"
	"net/http"
)

func main() {
	registry := internal.NewRegistry()
	apiHandlerFactory := api.NewHandlerFactory(registry)
	engine := gin.Default()

	apiHandler := internal.NewAPIHandler(engine)
	internal.WebsocketHandler = internal.NewWSHandler(registry)
	go internal.WebsocketHandler.Run()

	go func() {
		list, err := net.Listen("tcp", "localhost:9001")
		if err != nil {
			log.Fatalln(err)
		}
		var opts []grpc.ServerOption
		grpcServer := grpc.NewServer(opts...)
		rpc.RegisterServiceServer(grpcServer, internal.Services)
		err = grpcServer.Serve(list)
		if err != nil {
			log.Fatalln(err)
		}
	}()

	apiHandler.Register(http.MethodGet, "/ws", apiHandlerFactory.WSHandler())
	apiHandler.Register(http.MethodPost, "/register", apiHandlerFactory.RegisterHandler())

	if err := engine.Run(":9000"); err != nil {
		log.Fatalln(err)
	}
}
