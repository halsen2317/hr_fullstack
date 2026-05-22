package main

import (
	"fmt"
	"log"

	"web-gin-service/config"
	"web-gin-service/internal/router"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := config.Load("config/config.yaml"); err != nil {
		log.Fatalf("load config: %v", err)
	}

	r := gin.Default()
	router.Setup(r)

	addr := fmt.Sprintf(":%d", config.AppConfig.Server.HTTPPort)
	log.Printf("web-gin-service starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("run: %v", err)
	}
}
