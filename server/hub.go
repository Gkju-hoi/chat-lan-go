package main

import (
	"encoding/json"

	"github.com/Gkju-hoi/chat-lan-go/protocol"

	"github.com/gorilla/websocket"
)

type Client struct {
	id        string
	firstName string
	lastName  string
	conn      *websocket.Conn
	send      chan []byte
}

type direct struct {
	to   string
	data []byte
}

type Hub struct {
	clients    map[string]*Client
	register   chan *Client
	unregister chan *Client
	broadcast  chan []byte
	directCh   chan direct
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan []byte),
		directCh:   make(chan direct),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.clients[c.id] = c
			h.sendUserList()

		case c := <-h.unregister:
			if _, ok := h.clients[c.id]; ok {
				delete(h.clients, c.id)
				close(c.send)
				h.sendUserList()
			}

		case data := <-h.broadcast:
			var dead []*Client
			for _, c := range h.clients {
				select {
				case c.send <- data:
				default:
					dead = append(dead, c)
				}
			}
			h.dropDead(dead)

		case d := <-h.directCh:
			if c, ok := h.clients[d.to]; ok {
				select {
				case c.send <- d.data:
				default:
					h.dropDead([]*Client{c})
				}
			}
		}
	}
}

func (h *Hub) dropDead(dead []*Client) {
	if len(dead) == 0 {
		return
	}
	for _, c := range dead {
		if _, ok := h.clients[c.id]; ok {
			delete(h.clients, c.id)
			close(c.send)
			c.conn.Close()
		}
	}
	h.sendUserList()
}

func (h *Hub) sendUserList() {
	users := make([]protocol.User, 0, len(h.clients))
	for _, c := range h.clients {
		users = append(users, protocol.User{
			ID:     c.id,
			Name:   c.firstName + " " + c.lastName,
			Online: true,
		})
	}
	data, _ := json.Marshal(protocol.Msg{Type: protocol.TypeUserList, Users: users})

	for _, c := range h.clients {
		select {
		case c.send <- data:
		default:
		}
	}
}
