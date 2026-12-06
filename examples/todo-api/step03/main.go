package main

import (
	"os"

	"github.com/gin-gonic/gin"
)

// step02 のまま。auth の中身はできたが、まだ HTTP からは使っていない。
func main() {
	r := gin.New()

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	r.Run(addr)
}
