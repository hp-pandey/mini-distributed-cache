package main

import (
	"log"
	"os"
	"strconv"

	"github.com/hp-pandey/mini-distributed-cache/internal/node"
)

func main() {
	addr := getEnv("ADDR", ":7001")
	cap, _ := strconv.Atoi(getEnv("CAPACITY", "10000"))

	n := node.New(addr, cap)
	if err := n.Listen(); err != nil {
		log.Fatal(err)
	}
}

func getEnv(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
