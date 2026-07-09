package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"

	"github.com/Gkju-hoi/chat-lan-go/protocol"

	"github.com/gorilla/websocket"
)

func main() {


	addr := flag.String("addr", "localhost:8080", "адрес сервера в виде host:port")
	flag.Parse()


	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Ваше имя: ")
	firstName, _ := reader.ReadString('\n')
	fmt.Print("Ваша фамилия: ")
	lastName, _ := reader.ReadString('\n')
	firstName = strings.TrimSpace(firstName)
	lastName = strings.TrimSpace(lastName)


	u := url.URL{Scheme: "ws", Host: *addr, Path: "/ws"}
	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		log.Fatal("не удалось подключиться к серверу:", err)
	}
	defer conn.Close()


	conn.WriteJSON(protocol.Msg{
		Type: protocol.TypeRegister, FirstName: firstName, LastName: lastName,
	})


	app := NewApp(conn, firstName+" "+lastName)
	go app.receiveLoop()


	<-app.ready


	app.Run()
}
