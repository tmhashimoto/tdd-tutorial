package main

import (
	"os"

	"github.com/gin-gonic/gin"
)

// ルートはまだ1つもない。E2E テストを走らせて失敗させるためのサーバー。
func main() {
	r := gin.New()

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	r.Run(addr)
}
