package client

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"

	"github.com/hp-pandey/mini-distributed-cache/internal/ring"
)

// Client is a consistent-hashing cache client.
// It routes each key to the correct node using the hash ring.
type Client struct {
	ring    *ring.Ring
	mu      sync.Mutex
	conns   map[string]net.Conn
}

func New(nodes ...string) (*Client, error) {
	r := ring.New(150)
	c := &Client{ring: r, conns: make(map[string]net.Conn)}
	for _, n := range nodes {
		r.AddNode(n)
		conn, err := net.Dial("tcp", n)
		if err != nil {
			return nil, fmt.Errorf("connect to %s: %w", n, err)
		}
		c.conns[n] = conn
	}
	return c, nil
}

func (c *Client) Get(key string) (string, bool, error) {
	conn, err := c.connFor(key)
	if err != nil {
		return "", false, err
	}
	fmt.Fprintf(conn, "GET %s\n", key)
	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return "", false, err
	}
	line = strings.TrimSpace(line)
	if line == "NIL" {
		return "", false, nil
	}
	if strings.HasPrefix(line, "VALUE ") {
		return strings.TrimPrefix(line, "VALUE "), true, nil
	}
	return "", false, fmt.Errorf("unexpected response: %s", line)
}

func (c *Client) Put(key, value string) error {
	conn, err := c.connFor(key)
	if err != nil {
		return err
	}
	fmt.Fprintf(conn, "PUT %s %s\n", key, value)
	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return err
	}
	if strings.TrimSpace(line) != "OK" {
		return fmt.Errorf("unexpected response: %s", line)
	}
	return nil
}

func (c *Client) connFor(key string) (net.Conn, error) {
	node, ok := c.ring.Get(key)
	if !ok {
		return nil, fmt.Errorf("no nodes available")
	}
	c.mu.Lock()
	conn := c.conns[node]
	c.mu.Unlock()
	return conn, nil
}
