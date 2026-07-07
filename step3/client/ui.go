package main

// ui.go — экранный интерфейс клиента (этап 3): пока только МЕНЮ.
// Меню показывает список онлайн + пункт «Общий чат» и автоматически
// перерисовывается, когда с сервера приходит новый user_list.
//
// Про конкурентность: в сокет пишет только главная горутина, из сокета читает
// только receiveLoop. Общие поля (users, myID) защищаем мьютексом.

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"

	"lanchat/protocol"

	"github.com/gorilla/websocket"
)

// App хранит состояние клиента.
type App struct {
	conn   *websocket.Conn
	myID   string
	myName string

	mu    sync.Mutex
	users []protocol.User // список онлайн без нас самих, отсортирован по имени

	ready chan struct{} // закрывается, когда пришёл register_ok
}

// NewApp создаёт приложение.
func NewApp(conn *websocket.Conn, myName string) *App {
	return &App{
		conn:   conn,
		myName: myName,
		ready:  make(chan struct{}),
	}
}

// clear очищает экран терминала (ANSI-последовательность).
func (a *App) clear() {
	fmt.Print("\033[2J\033[3J\033[H")
}

// Run рисует меню и обрабатывает ввод.
func (a *App) Run() {
	a.renderMenu()
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "q" {
			fmt.Println("Пока!")
			a.conn.Close()
			os.Exit(0)
		}
		// Чаты открывать пока нельзя (появятся на следующем этапе) — просто перерисуем меню.
		a.renderMenu()
	}
}

// renderMenu рисует меню: «Общий чат» + список онлайн.
func (a *App) renderMenu() {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.clear()
	fmt.Printf("=== МЕНЮ ===   вы вошли как %s (%s)\n", a.myName, a.myID)
	fmt.Println(strings.Repeat("-", 50))
	fmt.Println(" 0) Общий чат   (заработает на этапе 4)")
	if len(a.users) == 0 {
		fmt.Println("    (пока никого больше нет онлайн)")
	}
	for i, u := range a.users {
		fmt.Printf("%2d) %s\n", i+1, u.Name)
	}
	fmt.Println(strings.Repeat("-", 50))
	fmt.Println("Список онлайн обновляется автоматически. q — выход.")
}

// receiveLoop постоянно читает сообщения от сервера.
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

// handleIncoming обрабатывает пришедшее сообщение.
func (a *App) handleIncoming(m protocol.Msg) {
	switch m.Type {
	// Регистрация принята — запоминаем id и разблокируем главную горутину.
	case protocol.TypeRegisterOK:
		a.mu.Lock()
		a.myID = m.UserID
		a.mu.Unlock()
		close(a.ready)

	// Новый список онлайн — сохраняем (без себя) и перерисовываем меню.
	case protocol.TypeUserList:
		a.mu.Lock()
		a.users = filterAndSort(m.Users, a.myID)
		a.mu.Unlock()
		a.renderMenu()
	}
}

// filterAndSort убирает нас самих из списка и сортирует по имени.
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
