package network

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"sync"
	"sync/atomic"
)

// Server hosts the game and relays player states.
type Server struct {
	listener net.Listener
	mu       sync.RWMutex
	clients  map[uint32]*clientConn
	nextID   atomic.Uint32
	states   map[uint32]PlayerState // latest state per player
}

type clientConn struct {
	id   uint32
	conn net.Conn
}

func NewServer() (*Server, error) {
	ln, err := net.Listen("tcp", ":"+DefaultPort)
	if err != nil {
		return nil, fmt.Errorf("failed to listen: %w", err)
	}
	s := &Server{
		listener: ln,
		clients:  make(map[uint32]*clientConn),
		states:   make(map[uint32]PlayerState),
	}
	s.nextID.Store(1) // 0 is reserved for host
	log.Printf("[server] listening on %s", ln.Addr())
	go s.acceptLoop()
	return s, nil
}

func (s *Server) acceptLoop() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return // listener closed
		}
		id := s.nextID.Add(1) - 1
		cc := &clientConn{id: id, conn: conn}

		s.mu.Lock()
		s.clients[id] = cc
		s.mu.Unlock()

		log.Printf("[server] client %d connected from %s", id, conn.RemoteAddr())

		// Send the client their assigned ID
		data, _ := EncodePacket(MsgAssignID, id)
		_, _ = conn.Write(data)

		// Send existing player states so the new client sees everyone
		s.mu.RLock()
		for _, st := range s.states {
			pkt, _ := EncodePacket(MsgPlayerState, st)
			_, _ = conn.Write(pkt)
		}
		s.mu.RUnlock()

		go s.handleClient(cc)
	}
}

func (s *Server) handleClient(cc *clientConn) {
	defer func() {
		cc.conn.Close()
		s.mu.Lock()
		delete(s.clients, cc.id)
		delete(s.states, cc.id)
		s.mu.Unlock()

		// Notify others of disconnect
		pkt, _ := EncodePacket(MsgPlayerLeave, cc.id)
		s.broadcast(pkt, cc.id)
		log.Printf("[server] client %d disconnected", cc.id)
	}()

	scanner := bufio.NewScanner(cc.conn)
	scanner.Buffer(make([]byte, 64*1024), 64*1024)
	for scanner.Scan() {
		line := scanner.Bytes()
		pkt, err := DecodePacket(line)
		if err != nil {
			continue
		}
		switch pkt.Type {
		case MsgPlayerState:
			var state PlayerState
			if err := json.Unmarshal(pkt.Data, &state); err != nil {
				continue
			}
			state.ID = cc.id // enforce correct ID

			s.mu.Lock()
			s.states[cc.id] = state
			s.mu.Unlock()

			// Re-encode with enforced ID and broadcast
			out, _ := EncodePacket(MsgPlayerState, state)
			s.broadcast(out, cc.id)
		}
	}
}

// broadcast sends data to all clients except excludeID.
func (s *Server) broadcast(data []byte, excludeID uint32) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for id, cc := range s.clients {
		if id == excludeID {
			continue
		}
		_, _ = cc.conn.Write(data)
	}
}

// UpdateHostState lets the host inject its own state into the server for broadcasting.
func (s *Server) UpdateHostState(state PlayerState) {
	s.mu.Lock()
	s.states[0] = state
	s.mu.Unlock()

	data, _ := EncodePacket(MsgPlayerState, state)
	s.broadcast(data, 0)
}

func (s *Server) Close() {
	s.listener.Close()
	s.mu.Lock()
	for _, cc := range s.clients {
		cc.conn.Close()
	}
	s.mu.Unlock()
}

// GetClientStates returns a snapshot of all connected client states (excludes host ID 0).
func (s *Server) GetClientStates() map[uint32]PlayerState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[uint32]PlayerState, len(s.states))
	for id, st := range s.states {
		if id == 0 {
			continue
		}
		out[id] = st
	}
	return out
}
