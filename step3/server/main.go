package main

// main.go — сервер этапа 3: список онлайн и меню.
// Новое: сервер ведёт РЕЕСТР онлайн-пользователей и при каждом подключении/отключении
// рассылает всем свежий user_list.
//
// Важное правило gorilla: в одно соединение нельзя писать из нескольких горутин.
// Поэтому у каждого клиента появляется личная очередь send и одна горутина-писатель
// (writePump). Рассылку user_list делаем, кладя байты в эти очереди — это безопасно.
//
// Реестр защищён мьютексом (простой вариант). На следующем этапе мы заменим его
// на HUB — одну горутину-владельца, которая общается через каналы.

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"sync/atomic"

	"lanchat/protocol"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Client — один подключённый пользователь на стороне сервера.
type Client struct {
	id        string
	firstName string
	lastName  string
	conn      *websocket.Conn
	send      chan []byte // личная очередь исходящих
}

// Registry — реестр онлайн-клиентов, защищённый мьютексом.
type Registry struct {
	mu      sync.RWMutex
	clients map[string]*Client
}

func NewRegistry() *Registry {
	return &Registry{clients: make(map[string]*Client)}
}

// add добавляет клиента в реестр и рассылает всем обновлённый список онлайн.
func (r *Registry) add(c *Client) {
	r.mu.Lock()
	r.clients[c.id] = c
	r.mu.Unlock()
	r.broadcastUserList()
}

// remove убирает клиента, закрывает его очередь и рассылает обновлённый список.
func (r *Registry) remove(c *Client) {
	r.mu.Lock()
	if _, ok := r.clients[c.id]; ok {
		delete(r.clients, c.id)
		close(c.send) // горутина-писатель завершится, увидев закрытый канал
	}
	r.mu.Unlock()
	r.broadcastUserList()
}

// broadcastUserList собирает список онлайн и кладёт его в очередь каждому клиенту.
func (r *Registry) broadcastUserList() {
	r.mu.RLock()
	defer r.mu.RUnlock()

	users := make([]protocol.User, 0, len(r.clients))
	for _, c := range r.clients {
		users = append(users, protocol.User{
			ID: c.id, Name: c.firstName + " " + c.lastName, Online: true,
		})
	}
	data, _ := json.Marshal(protocol.Msg{Type: protocol.TypeUserList, Users: users})

	// Кладём без блокировки: если очередь переполнена, клиент получит следующий список.
	for _, c := range r.clients {
		select {
		case c.send <- data:
		default:
		}
	}
}

// Глобальные объекты сервера.
var (
	store       *Store
	registry    *Registry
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

	registry = NewRegistry()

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

// handleConn обслуживает соединение: регистрация, добавление в реестр, чтение.
func handleConn(conn *websocket.Conn) {
	// Ждём регистрацию.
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

	// Генерируем id и сохраняем пользователя.
	id := fmt.Sprintf("u%d", atomic.AddInt64(&userCounter, 1))
	if err := store.SaveUser(id, first.FirstName, first.LastName); err != nil {
		log.Println("не удалось сохранить пользователя:", err)
	}

	// Создаём клиента с личной очередью и запускаем писателя.
	client := &Client{
		id: id, firstName: first.FirstName, lastName: first.LastName,
		conn: conn, send: make(chan []byte, 16),
	}
	go writePump(client)

	// Отвечаем register_ok (клиент ещё не в реестре — писать в его очередь безопасно).
	okBytes, _ := json.Marshal(protocol.Msg{Type: protocol.TypeRegisterOK, UserID: id})
	client.send <- okBytes

	// Добавляем в реестр — это разошлёт всем обновлённый user_list.
	registry.add(client)
	log.Printf("%s онлайн", id)

	// При выходе — убрать из реестра (разошлёт user_list) и пометить офлайн.
	defer func() {
		registry.remove(client)
		store.SetOnline(id, false)
		log.Printf("%s офлайн", id)
	}()

	// Читаем сообщения. Логику чата добавим на следующем этапе.
	for {
		var m protocol.Msg
		if err := conn.ReadJSON(&m); err != nil {
			return
		}
		log.Printf("сообщение от %s: type=%q", id, m.Type)
	}
}

// writePump — единственная горутина, которая пишет в сокет клиента.
func writePump(c *Client) {
	for data := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
			break
		}
	}
	c.conn.Close()
}

// sendErr пишет ошибку прямо в сокет (используется до старта writePump — безопасно).
func sendErr(conn *websocket.Conn, text string) {
	b, _ := json.Marshal(protocol.Msg{Type: protocol.TypeError, Message: text})
	conn.WriteMessage(websocket.TextMessage, b)
}
