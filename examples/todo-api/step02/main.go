package main

import (
	"os"

	"github.com/gin-gonic/gin"
)

// step01 のまま。auth はまだ HTTP からは使っていない。
func main() {
	r := gin.New()

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	r.Run(addr)
}
