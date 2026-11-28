package main

import (
	"log"
	"net/url"
	"os"

	"github.com/gin-gonic/gin"

	"github.com/tomimulhartono/cache-capture-proxy/internal/proxy"
)

const defaultTarget = "https://ordera.id/"

func main() {
	target := os.Getenv("PROXY_TARGET")
	if target == "" {
		target = defaultTarget
	}

	targetURL, err := url.Parse(target)
	if err != nil {
		log.Fatalf("parse target url: %v", err)
	}

	router := gin.Default()
	if err := router.SetTrustedProxies(nil); err != nil {
		log.Fatal(err)
	}
	router.GET("/*path", proxy.New(targetURL, proxy.NewCache()).Handle)

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
