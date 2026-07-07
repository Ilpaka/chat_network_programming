package main

// main.go — каркас сервера (этап 1).
// Задача этапа: поднять HTTP-сервер на Gin, отдать маршрут GET /ws, апгрейдить
// соединение в WebSocket через gorilla и логировать подключения. Плюс — подключить
// SQLite и создать таблицы. Пока никакой логики чата нет: только «скелет».

import (
	"log"
	"net/http"

	"lanchat/protocol"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// upgrader превращает обычный HTTP-запрос в WebSocket-соединение.
// CheckOrigin разрешает любой источник — для учебного проекта это удобно.
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func main() {
	// Открываем базу и создаём таблицы (файл chat.db появится рядом с сервером).
	if _, err := OpenStore("chat.db"); err != nil {
		log.Fatal("не удалось открыть базу:", err)
	}

	// Поднимаем HTTP-сервер на Gin и вешаем маршрут WebSocket.
	r := gin.Default()
	r.GET("/ws", wsHandler)

	log.Println("Сервер запущен на http://localhost:8080 (WebSocket: /ws)")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

// wsHandler вызывается Gin на каждый запрос GET /ws.
func wsHandler(c *gin.Context) {
	// Апгрейдим HTTP -> WebSocket.
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("не удалось апгрейдить соединение:", err)
		return
	}
	defer conn.Close()

	log.Println("клиент подключился:", conn.RemoteAddr())

	// Читаем сообщения от клиента в цикле и просто логируем их.
	// Ошибка чтения означает, что клиент отключился — выходим.
	for {
		var m protocol.Msg
		if err := conn.ReadJSON(&m); err != nil {
			log.Println("клиент отключился:", conn.RemoteAddr())
			return
		}
		log.Printf("получено сообщение от %s: type=%q %+v", conn.RemoteAddr(), m.Type, m)
	}
}
