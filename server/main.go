package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/Gkju-hoi/chat-lan-go/protocol"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

var (
	store       *Store
	hub         *Hub
	userCounter int64
)

func main() {

	var err error
	store, err = OpenStore("chat.db")
	if err != nil {
		log.Fatal("не удалось открыть базу:", err)
	}


	n, _ := store.CountUsers()
	atomic.StoreInt64(&userCounter, int64(n))


	hub = NewHub()
	go hub.Run()


	r := gin.Default()
	r.GET("/ws", wsHandler)

	log.Println("Сервер запущен на http://localhost:8080 (WebSocket: /ws)")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

func wsHandler(c *gin.Context) {

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("не удалось апгрейдить соединение:", err)
		return
	}
	log.Println("клиент подключился:", conn.RemoteAddr())
	handleConn(conn)
}

func handleConn(conn *websocket.Conn) {

	var first protocol.Msg
	if err := conn.ReadJSON(&first); err != nil {
		conn.Close()
		return
	}
	if first.Type != protocol.TypeRegister {
		sendErr(conn, "ожидалась регистрация (register)")
		conn.Close()
		return
	}


	id := fmt.Sprintf("u%d", atomic.AddInt64(&userCounter, 1))
	if err := store.SaveUser(id, first.FirstName, first.LastName); err != nil {
		log.Println("не удалось сохранить пользователя:", err)
	}


	client := &Client{
		id:        id,
		firstName: first.FirstName,
		lastName:  first.LastName,
		conn:      conn,
		send:      make(chan []byte, 64),
	}


	go writePump(client)



	okBytes, _ := json.Marshal(protocol.Msg{Type: protocol.TypeRegisterOK, UserID: id})
	client.send <- okBytes


	hub.register <- client


	readPump(client)
}

func writePump(c *Client) {
	for data := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
			break
		}
	}

	c.conn.Close()
}

func readPump(c *Client) {

	defer func() {
		hub.unregister <- c
		store.SetOnline(c.id, false)
	}()

	for {
		var m protocol.Msg

		if err := c.conn.ReadJSON(&m); err != nil {
			return
		}

		switch m.Type {

		case protocol.TypeGroupMsg:
			ts := time.Now().UTC().Format(time.RFC3339)
			store.SaveMessage(c.id, "", true, m.Text, ts)
			out, _ := json.Marshal(protocol.Msg{
				Type: protocol.TypeGroupMsg, From: c.id, FromName: c.firstName, Text: m.Text, Ts: ts,
			})
			hub.broadcast <- out


		case protocol.TypePrivateMsg:
			ts := time.Now().UTC().Format(time.RFC3339)
			store.SaveMessage(c.id, m.To, false, m.Text, ts)
			out, _ := json.Marshal(protocol.Msg{
				Type: protocol.TypePrivateMsg, From: c.id, FromName: c.firstName, To: m.To, Text: m.Text, Ts: ts,
			})
			hub.directCh <- direct{to: m.To, data: out}
			hub.directCh <- direct{to: c.id, data: out}


		case protocol.TypeHistoryRequest:
			var msgs []protocol.Message
			if m.Chat == "group" {
				msgs, _ = store.GroupHistory()
			} else {
				msgs, _ = store.PrivateHistory(c.id, m.Peer)
			}
			out, _ := json.Marshal(protocol.Msg{
				Type: protocol.TypeHistory, Chat: m.Chat, Peer: m.Peer, Messages: msgs,
			})
			hub.directCh <- direct{to: c.id, data: out}
		}
	}
}

func sendErr(conn *websocket.Conn, text string) {
	b, _ := json.Marshal(protocol.Msg{Type: protocol.TypeError, Message: text})
	conn.WriteMessage(websocket.TextMessage, b)
}
