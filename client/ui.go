package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Gkju-hoi/chat-lan-go/protocol"

	"github.com/gorilla/websocket"
)

const (
	screenMenu = iota
	screenGroup
	screenPrivate
)

type App struct {
	conn   *websocket.Conn
	myID   string
	myName string

	mu       sync.Mutex
	users    []protocol.User
	unread   map[string]int
	screen   int
	peerID   string
	peerName string

	ready chan struct{}
}

func NewApp(conn *websocket.Conn, myName string) *App {
	return &App{
		conn:   conn,
		myName: myName,
		unread: make(map[string]int),
		screen: screenMenu,
		ready:  make(chan struct{}),
	}
}

func (a *App) clear() {
	fmt.Print("\033[2J\033[3J\033[H")
}

func (a *App) Run() {
	a.renderMenu()
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		a.mu.Lock()
		screen := a.screen
		a.mu.Unlock()

		if scanner.Err() != nil {
		}
		if screen == screenMenu {
			a.handleMenuInput(line)
		} else {
			a.handleChatInput(line)
		}
	}
}

func (a *App) handleMenuInput(line string) {

	if line == "q" {
		fmt.Println("Пока!")
		a.conn.Close()
		os.Exit(0)
	}

	if line == "0" {
		a.enterGroup()
		return
	}

	a.mu.Lock()
	users := a.users
	a.mu.Unlock()

	n, err := strconv.Atoi(line)
	if err == nil && n >= 1 && n <= len(users) {
		a.enterPrivate(users[n-1])
		return
	}

	a.renderMenu()
}

func (a *App) handleChatInput(line string) {

	if line == "/back" {
		a.mu.Lock()
		a.screen = screenMenu
		a.mu.Unlock()
		a.renderMenu()
		return
	}

	if line == "" {
		return
	}

	a.mu.Lock()
	screen := a.screen
	peer := a.peerID
	a.mu.Unlock()

	switch screen {
	case screenGroup:
		a.conn.WriteJSON(protocol.Msg{Type: protocol.TypeGroupMsg, Text: line})
	case screenPrivate:
		a.conn.WriteJSON(protocol.Msg{Type: protocol.TypePrivateMsg, To: peer, Text: line})
	}
}

func (a *App) enterGroup() {
	a.mu.Lock()
	a.screen = screenGroup
	a.unread["group"] = 0
	a.mu.Unlock()

	a.clear()
	fmt.Println("=== Общий чат ===   (введите /back чтобы вернуться в меню)")
	fmt.Println(strings.Repeat("-", 50))

	a.conn.WriteJSON(protocol.Msg{Type: protocol.TypeHistoryRequest, Chat: "group"})
}

func (a *App) enterPrivate(u protocol.User) {
	a.mu.Lock()
	a.screen = screenPrivate
	a.peerID = u.ID
	a.peerName = u.Name
	a.unread[u.ID] = 0
	a.mu.Unlock()

	a.clear()
	fmt.Printf("=== Личный чат с %s ===   (введите /back чтобы вернуться в меню)\n", u.Name)
	fmt.Println(strings.Repeat("-", 50))

	a.conn.WriteJSON(protocol.Msg{Type: protocol.TypeHistoryRequest, Chat: "private", Peer: u.ID})
}

func (a *App) renderMenu() {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.clear()
	fmt.Printf("=== МЕНЮ ===   вы вошли как %s (%s)\n", a.myName, a.myID)
	fmt.Println(strings.Repeat("-", 50))

	fmt.Printf(" 0) Общий чат%s\n", unreadMark(a.unread["group"]))

	if len(a.users) == 0 {
		fmt.Println("    (пока никого больше нет онлайн)")
	}
	for i, u := range a.users {
		fmt.Printf("%2d) %s%s\n", i+1, u.Name, unreadMark(a.unread[u.ID]))
	}
	fmt.Println(strings.Repeat("-", 50))
	fmt.Println("Введите номер собеседника, 0 — общий чат, q — выход:")
}

func (a *App) receiveLoop() {
	for {
		var m protocol.Msg
		if err := a.conn.ReadJSON(&m); err != nil {
			fmt.Println("\nСоединение с сервером закрыто.")
			os.Exit(0)
		}
		a.handleIncoming(m)
	}
}

func (a *App) handleIncoming(m protocol.Msg) {
	switch m.Type {

	case protocol.TypeRegisterOK:
		a.mu.Lock()
		a.myID = m.UserID
		a.mu.Unlock()
		close(a.ready)

	case protocol.TypeUserList:
		a.mu.Lock()
		a.users = filterAndSort(m.Users, a.myID)
		onMenu := a.screen == screenMenu
		a.mu.Unlock()
		if onMenu {
			a.renderMenu()
		}

	case protocol.TypeGroupMsg:
		a.mu.Lock()
		if a.screen == screenGroup {
			a.mu.Unlock()
			a.printMsg(m)
		} else {
			a.unread["group"]++
			onMenu := a.screen == screenMenu
			a.mu.Unlock()
			if onMenu {
				a.renderMenu()
			}
		}

	case protocol.TypePrivateMsg:
		a.mu.Lock()
		other := m.From
		if m.From == a.myID {
			other = m.To
		}
		if a.screen == screenPrivate && a.peerID == other {
			a.mu.Unlock()
			a.printMsg(m)
		} else {
			a.unread[other]++
			onMenu := a.screen == screenMenu
			a.mu.Unlock()
			if onMenu {
				a.renderMenu()
			}
		}

	case protocol.TypeHistory:
		if len(m.Messages) == 0 {
			fmt.Println("(история пуста)")
			fmt.Println(strings.Repeat("-", 50))
			return
		}
		fmt.Println("--- история ---")
		for _, msg := range m.Messages {
			a.printMsg(protocol.Msg{
				Type: msg.Type, From: msg.From, FromName: msg.FromName,
				To: msg.To, Text: msg.Text, Ts: msg.Ts,
			})
		}
		fmt.Println("--- новые сообщения ниже ---")

	case protocol.TypeError:
		fmt.Println("Ошибка:", m.Message)
	}
}

func (a *App) printMsg(m protocol.Msg) {

	name := m.FromName
	if m.From == a.myID {
		name = "Вы"
	}
	if name == "" {
		name = m.From
	}
	fmt.Printf("[%s] %s: %s\n", shortTime(m.Ts), name, m.Text)
}

func filterAndSort(users []protocol.User, myID string) []protocol.User {
	out := make([]protocol.User, 0, len(users))
	for _, u := range users {
		if u.ID != myID {
			out = append(out, u)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func unreadMark(n int) string {
	if n > 0 {
		return fmt.Sprintf("   ● %d новых", n)
	}
	return ""
}

func shortTime(ts string) string {
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return ts
	}
	return t.Local().Format("15:04")
}
