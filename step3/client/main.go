package main

// main.go — клиент этапа 3.
// Новое: после регистрации показываем МЕНЮ со списком онлайн и пунктом «Общий чат».
// Список обновляется сам, когда с сервера приходит user_list.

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
	addr := flag.String("addr", "localhost:8080", "адрес сервера host:port")
	flag.Parse()

	// Спрашиваем имя и фамилию.
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Ваше имя: ")
	firstName, _ := reader.ReadString('\n')
	fmt.Print("Ваша фамилия: ")
	lastName, _ := reader.ReadString('\n')
	firstName = strings.TrimSpace(firstName)
	lastName = strings.TrimSpace(lastName)

	// Подключаемся и регистрируемся.
	u := url.URL{Scheme: "ws", Host: *addr, Path: "/ws"}
	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		log.Fatal("не удалось подключиться к серверу:", err)
	}
	defer conn.Close()

	conn.WriteJSON(protocol.Msg{
		Type: protocol.TypeRegister, FirstName: firstName, LastName: lastName,
	})

	// Создаём приложение и фоновый приёмник сообщений.
	app := NewApp(conn, firstName+" "+lastName)
	go app.receiveLoop()

	// Ждём register_ok — чтобы знать свой userID.
	<-app.ready

	// Показываем меню и ждём ввод.
	app.Run()
}
