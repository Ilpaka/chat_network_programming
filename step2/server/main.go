package main

// main.go — сервер этапа 2: регистрация и подключение.
// Новое по сравнению с этапом 1: клиент присылает register (имя и фамилия),
// сервер сохраняет пользователя в базу, генерирует ему userID и отвечает register_ok.
//
// Хаба и рассылки сообщений тут ещё нет: каждое соединение живёт само по себе,
// поэтому в сокет пишет только его собственная горутина — гонок нет.

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"

	"lanchat/protocol"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// upgrader превращает HTTP-запрос в WebSocket-соединение.
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Глобальные объекты: база и счётчик для генерации id (u1, u2, ...).
var (
	store       *Store
	userCounter int64
)

func main() {
	// Открываем базу и создаём таблицы.
	var err error
	store, err = OpenStore("chat.db")
	if err != nil {
		log.Fatal("не удалось открыть базу:", err)
	}

	// Продолжаем нумерацию id с того места, где остановились в прошлый запуск.
	n, _ := store.CountUsers()
	atomic.StoreInt64(&userCounter, int64(n))

	// Поднимаем HTTP-сервер на Gin и вешаем маршрут WebSocket.
	r := gin.Default()
	r.GET("/ws", wsHandler)

	log.Println("Сервер запущен на http://localhost:8080 (WebSocket: /ws)")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

// wsHandler апгрейдит соединение и передаёт его в обработчик.
func wsHandler(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("не удалось апгрейдить соединение:", err)
		return
	}
	log.Println("клиент подключился:", conn.RemoteAddr())
	handleConn(conn)
}

// handleConn обслуживает одно соединение: сначала регистрация, потом ожидание.
func handleConn(conn *websocket.Conn) {
	defer conn.Close()

	// Первое сообщение обязано быть регистрацией.
	var first protocol.Msg
	if err := conn.ReadJSON(&first); err != nil {
		return
	}
	if first.Type != protocol.TypeRegister {
		sendErr(conn, "ожидалась регистрация (register)")
		return
	}

	// Генерируем уникальный id вида "u1", "u2", ... и сохраняем пользователя (online = 1).
	id := fmt.Sprintf("u%d", atomic.AddInt64(&userCounter, 1))
	if err := store.SaveUser(id, first.FirstName, first.LastName); err != nil {
		log.Println("не удалось сохранить пользователя:", err)
	}
	log.Printf("зарегистрирован %s %s -> %s", first.FirstName, first.LastName, id)

	// Отвечаем register_ok с выданным userID.
	conn.WriteJSON(protocol.Msg{Type: protocol.TypeRegisterOK, UserID: id})

	// Когда клиент отключится — пометим его офлайн.
	defer store.SetOnline(id, false)

	// Дальше просто ждём: читаем сообщения и логируем их (чат появится на след. этапах).
	for {
		var m protocol.Msg
		if err := conn.ReadJSON(&m); err != nil {
			log.Printf("клиент %s отключился", id)
			return
		}
		log.Printf("сообщение от %s: type=%q %+v", id, m.Type, m)
	}
}

// sendErr отправляет клиенту сообщение об ошибке.
func sendErr(conn *websocket.Conn, text string) {
	conn.WriteJSON(protocol.Msg{Type: protocol.TypeError, Message: text})
}
