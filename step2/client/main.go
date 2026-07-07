package main

// main.go — клиент этапа 2: регистрация.
// Новое: при старте спрашиваем имя и фамилию, отправляем register и ждём register_ok
// с нашим userID.

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"

	"lanchat/protocol"

	"github.com/gorilla/websocket"
)

func main() {
	// Адрес сервера можно задать флагом: -addr 192.168.1.50:8080
	addr := flag.String("addr", "localhost:8080", "адрес сервера host:port")
	flag.Parse()

	// Спрашиваем имя и фамилию — это данные для регистрации.
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Ваше имя: ")
	firstName, _ := reader.ReadString('\n')
	fmt.Print("Ваша фамилия: ")
	lastName, _ := reader.ReadString('\n')
	firstName = strings.TrimSpace(firstName)
	lastName = strings.TrimSpace(lastName)

	// Подключаемся к серверу.
	u := url.URL{Scheme: "ws", Host: *addr, Path: "/ws"}
	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		log.Fatal("не удалось подключиться к серверу:", err)
	}
	defer conn.Close()

	// Отправляем регистрацию (имя и фамилия).
	conn.WriteJSON(protocol.Msg{
		Type: protocol.TypeRegister, FirstName: firstName, LastName: lastName,
	})

	// Читаем ответы сервера. Ждём register_ok со своим userID.
	for {
		var m protocol.Msg
		if err := conn.ReadJSON(&m); err != nil {
			log.Println("соединение закрыто:", err)
			return
		}
		switch m.Type {
		case protocol.TypeRegisterOK:
			fmt.Printf("Регистрация прошла успешно! Ваш userID: %s\n", m.UserID)
			fmt.Println("(соединение держим открытым; Ctrl+C для выхода)")
		case protocol.TypeError:
			fmt.Println("Ошибка:", m.Message)
		}
	}
}
