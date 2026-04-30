package handler

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/Viperesss/guestbook-http/utils"
)

var mtx sync.Mutex

// Guestbook - структура, используемая при отображении view.htm
type guestbook struct {
	SignatureCount int
	Signatures     []string
}

// viewHandler читает записи гостевой книги и выводит их вместе со счетчиком записей
func ViewHandler(writer http.ResponseWriter, request *http.Request) {
	signatures, err := utils.GetString("signatures.txt") // Читает записи из файла
	if err != nil {
		log.Println(err)
		http.Error(writer, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	html, err := template.ParseFiles("view.html") // Содержимое view.html используется для создания нового значения Template
	if err != nil {
		log.Println(err)
		http.Error(writer, "Internal Server Error", http.StatusInternalServerError) // http.StatusInternalServerError
		return
	}
	guestbooks := guestbook{
		SignatureCount: len(signatures), // В поле SignatureCount сохраняется длина сегмента записей.
		Signatures:     signatures,      // В поле Signatures сохраняется сам сегмент записей
	}
	err = html.Execute(writer, guestbooks) // Содержимое шаблона записывается в ResponseWriter. Структура передается методу Execute значения Template
	if err != nil {
		log.Println(err)
		http.Error(writer, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

// newHandler отображает форму для ввода записи
func NewHandler(writer http.ResponseWriter, request *http.Request) {
	html, err := template.ParseFiles("new.html") // Загружает содержимое new.html как текст шаблона
	if err != nil {
		log.Println(err)
		http.Error(writer, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	err = html.Execute(writer, nil) // Записываем шаблон в ответ
	if err != nil {
		log.Println(err)
		http.Error(writer, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

// createHandler получает запрос POST с добавляемой записью и присоединяет ее к файлу signatures
func CreateHandler(writer http.ResponseWriter, request *http.Request) {
	signature := request.FormValue("signature") // Получает значение поля «signature» формы
	if signature == "" {
		http.Error(writer, "Signature cannot be empty", http.StatusBadRequest)
		return
	}

	mtx.Lock()
	defer mtx.Unlock()

	file, err := os.OpenFile("signatures.txt", os.O_WRONLY|os.O_APPEND|os.O_CREATE, os.FileMode(0600))
	if err != nil {
		log.Println(err)
		http.Error(writer, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	_, err = fmt.Fprintln(file, signature) // Записывает текст в новой строке файла
	if err != nil {
		log.Println(err)
		http.Error(writer, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	http.Redirect(writer, request, "/guestbook", http.StatusFound) // StatusFound означает, что запрос был успешным.
}

// Можно добавить recover в каждую функуию, но net/http сам ловит panic внутри handler
