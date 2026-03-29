package ui

import (
	"fmt"
	"net/http"
)

func StartServer() {

	http.Handle("/", http.FileServer(http.Dir("./ui/static")))
	http.HandleFunc("/ws", WsHandler)

	fmt.Println("🌐 Dashboard: http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}
