package main

import (
	"log"
	"net/http"

	"github.com/Viperesss/guestbook-http/handler"
)

func main() {
	http.HandleFunc("/guestbook", handler.ViewHandler)          // Функция viewHandler вызывается для любых запросов с путем «/guestbook»
	http.HandleFunc("/guestbook/new", handler.NewHandler)       // Назначаем функцию newHandler для обработки запросов с путем «/guestbook/new»
	http.HandleFunc("/guestbook/create", handler.CreateHandler) // Вызывает createHandler для запросов с путем «/guestbook/create»
	err := http.ListenAndServe("localhost:8080", nil)           // Как обычно, сервер запускается для прослушивания с портом 8080
	log.Fatal(err)                                              // Ошибка никогда не равна nil, поэтому мы не вызываем для нее «check»
}
