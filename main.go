package main

import (
	"flag"
	"fmt"
	"shortlink/console"
	"shortlink/handlers"
	"shortlink/storage"
)

func main() {
	mode := flag.String("mode", "console", "Режим запуска: console или server")
	port := flag.Int("port", 8080, "Порт HTTP сервера (для режима server)")
	flag.Parse()

	store := storage.NewStorage()

	switch *mode {
	case "console":
		console.Run(store)
	case "server":
		handlers.StartServer(store, *port)
	default:
		fmt.Println("Неизвестный режим. Используйте: console или server")
	}
}
