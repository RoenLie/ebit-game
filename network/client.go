package network

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"sync"
)

// Client connects to a host server.
type Client struct {
	conn   net.Conn
	MyID   uint32
	mu     sync.RWMutex
	peers  map[uint32]PlayerState
	closed bool
}

func NewClient(addr string) (*Client, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}
	c := &Client{
		conn:  conn,
		peers: make(map[uint32]PlayerState),
	}

	// Read first message: our assigned ID
	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 64*1024), 64*1024)
	if scanner.Scan() {
		pkt, err := DecodePacket(scanner.Bytes())
		if err == nil && pkt.Type == MsgAssignID {
			var id uint32
			if err := json.Unmarshal(pkt.Data, &id); err == nil {
				c.MyID = id
			}
		}
	}

	log.Printf("[client] connected to %s, assigned ID %d", addr, c.MyID)
	go c.readLoop(scanner)
	return c, nil
}

func (c *Client) readLoop(scanner *bufio.Scanner) {
	for scanner.Scan() {
		pkt, err := DecodePacket(scanner.Bytes())
		if err != nil {
			continue
		}
		switch pkt.Type {
		case MsgPlayerState:
			var state PlayerState
			if err := json.Unmarshal(pkt.Data, &state); err != nil {
				continue
			}
			c.mu.Lock()
			c.peers[state.ID] = state
			c.mu.Unlock()

		case MsgPlayerLeave:
			var id uint32
			if err := json.Unmarshal(pkt.Data, &id); err != nil {
				continue
			}
			c.mu.Lock()
			delete(c.peers, id)
			c.mu.Unlock()
			log.Printf("[client] player %d left", id)
		}
	}
	log.Println("[client] disconnected from server")
	c.mu.Lock()
	c.closed = true
	c.mu.Unlock()
}

// SendState sends the local player's state to the server.
func (c *Client) SendState(state PlayerState) {
	data, err := EncodePacket(MsgPlayerState, state)
	if err != nil {
		return
	}
	_, _ = c.conn.Write(data)
}

// GetPeers returns a snapshot of all remote player states.
func (c *Client) GetPeers() map[uint32]PlayerState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[uint32]PlayerState, len(c.peers))
	for k, v := range c.peers {
		out[k] = v
	}
	return out
}

func (c *Client) Close() {
	c.conn.Close()
}

// CanConnect checks if a server is reachable at the given address.
func CanConnect(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, 500_000_000) // 500ms
	if err != nil {
		return false
	}
	conn.Close()
	return true
}
