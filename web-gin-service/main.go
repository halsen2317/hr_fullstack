package main

import (
	"fmt"
	"log"

	"web-gin-service/config"
	grpcclient "web-gin-service/internal/grpc"
	"web-gin-service/internal/router"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := config.Load("config/config.yaml"); err != nil {
		log.Fatalf("load config: %v", err)
	}

	if err := grpcclient.Init(); err != nil {
		log.Fatalf("init grpc client: %v", err)
	}
	defer grpcclient.Close()

	r := gin.Default()
	router.Setup(r)

	addr := fmt.Sprintf(":%d", config.AppConfig.Server.HTTPPort)
	log.Printf("web-gin-service starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("run: %v", err)
	}
}
