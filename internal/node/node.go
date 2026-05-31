package node

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"sync"

	"github.com/hp-pandey/mini-distributed-cache/internal/lru"
)

// Node is a single cache shard listening on a TCP port.
// It speaks a minimal text protocol: GET key\n  PUT key value\n  DEL key\n
type Node struct {
	addr string
	mu   sync.RWMutex
	lru  *lru.Cache
}

func New(addr string, capacity int) *Node {
	return &Node{addr: addr, lru: lru.New(capacity)}
}

func (n *Node) Listen() error {
	ln, err := net.Listen("tcp", n.addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", n.addr, err)
	}
	log.Printf("cache node listening on %s", n.addr)
	for {
		conn, err := ln.Accept()
		if err != nil {
			return err
		}
		go n.handle(conn)
	}
}

func (n *Node) handle(conn net.Conn) {
	defer conn.Close()
	sc := bufio.NewScanner(conn)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, " ", 3)
		switch strings.ToUpper(parts[0]) {
		case "GET":
			if len(parts) < 2 {
				fmt.Fprintln(conn, "ERR missing key")
				continue
			}
			n.mu.RLock()
			val, ok := n.lru.Get(parts[1])
			n.mu.RUnlock()
			if ok {
				fmt.Fprintf(conn, "VALUE %s\n", val)
			} else {
				fmt.Fprintln(conn, "NIL")
			}
		case "PUT":
			if len(parts) < 3 {
				fmt.Fprintln(conn, "ERR missing key or value")
				continue
			}
			n.mu.Lock()
			n.lru.Put(parts[1], []byte(parts[2]))
			n.mu.Unlock()
			fmt.Fprintln(conn, "OK")
		case "DEL":
			if len(parts) < 2 {
				fmt.Fprintln(conn, "ERR missing key")
				continue
			}
			n.mu.Lock()
			n.lru.Delete(parts[1])
			n.mu.Unlock()
			fmt.Fprintln(conn, "OK")
		default:
			fmt.Fprintln(conn, "ERR unknown command")
		}
	}
	if err := sc.Err(); err != nil && err != io.EOF {
		log.Printf("node conn error: %v", err)
	}
}
