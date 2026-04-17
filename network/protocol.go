package network

import (
	"encoding/json"
)

const (
	DefaultPort = "7777"
	DefaultAddr = "127.0.0.1:" + DefaultPort
)

// MsgType identifies the kind of network message.
type MsgType byte

const (
	MsgPlayerState MsgType = iota
	MsgPlayerJoin
	MsgPlayerLeave
	MsgAssignID
)

// PlayerState is the position/animation snapshot sent over the wire.
type PlayerState struct {
	ID     uint32  `json:"id"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Dir    int     `json:"dir"`
	Frame  int     `json:"frame"`
	Moving bool    `json:"moving"`
}

// Packet is a single network message.
type Packet struct {
	Type MsgType         `json:"type"`
	Data json.RawMessage `json:"data"`
}

func EncodePacket(t MsgType, v any) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	pkt := Packet{Type: t, Data: data}
	b, err := json.Marshal(pkt)
	if err != nil {
		return nil, err
	}
	// Append newline as delimiter
	return append(b, '\n'), nil
}

func DecodePacket(b []byte) (Packet, error) {
	var pkt Packet
	err := json.Unmarshal(b, &pkt)
	return pkt, err
}
