package main

// main.go — каркас клиента (этап 1).
// Задача: просто подключиться к серверу по WebSocket и подтвердить, что связь есть.
// Регистрации и чата тут ещё нет — они появятся на следующих этапах.

import (
	"flag"
	"log"
	"net/url"

	"github.com/gorilla/websocket"
)

func main() {
	// Адрес сервера можно задать флагом: -addr 192.168.1.50:8080
	addr := flag.String("addr", "localhost:8080", "адрес сервера host:port")
	flag.Parse()

	// Собираем адрес вида ws://host:port/ws.
	u := url.URL{Scheme: "ws", Host: *addr, Path: "/ws"}
	log.Println("подключаемся к", u.String())

	// Апгрейд HTTP -> WebSocket на стороне клиента (Dial).
	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		log.Fatal("не удалось подключиться к серверу:", err)
	}
	defer conn.Close()

	log.Println("подключено к серверу! (нажмите Ctrl+C для выхода)")

	// Держим соединение открытым: читаем из него, пока сервер не закроет связь.
	// Так у сервера в логе будет видно, что клиент подключён.
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			log.Println("соединение закрыто:", err)
			return
		}
	}
}
