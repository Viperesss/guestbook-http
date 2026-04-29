package handler

import (
	"fmt"
	"html/template"
	"net/http"
	"os"

	"github.com/Viperesss/guestbook-http/utils"
)

// Guestbook - структура, используемая при отображении view.htm
type guestbook struct {
	SignatureCount int
	Signatures     []string
}

// viewHandler читает записи гостевой книги и выводит их вместе со счетчиком записей
func ViewHandler(writer http.ResponseWriter, request *http.Request) {
	signatures := utils.GetString("signatures.txt") // Читает записи из файла
	html, err := template.ParseFiles("view.html")   // Содержимое view.html используется для создания нового значения Template
	utils.Check(err)
	guestbooks := guestbook{
		SignatureCount: len(signatures), // В поле SignatureCount сохраняется длина сегмента записей.
		Signatures:     signatures,      // В поле Signatures сохраняется сам сегмент записей
	}
	err = html.Execute(writer, guestbooks) // Содержимое шаблона записывается в ResponseWriter. Структура передается методу Execute значения Template
	utils.Check(err)
}

// newHandler отображает форму для ввода записи
func NewHandler(writer http.ResponseWriter, request *http.Request) {
	html, err := template.ParseFiles("new.html") // Загружает содержимое new.html как текст шаблона
	utils.Check(err)
	err = html.Execute(writer, nil) // Записываем шаблон в ответ
	utils.Check(err)
}

// createHandler получает запрос POST с добавляемой записью и присоединяет ее к файлу signatures
func CreateHandler(writer http.ResponseWriter, request *http.Request) {
	signature := request.FormValue("signature")        // Получает значение поля «signature» формы
	options := os.O_WRONLY | os.O_APPEND | os.O_CREATE // Параметры открытия файла
	file, err := os.OpenFile("signatures.txt", options, os.FileMode(0600))
	utils.Check(err)
	_, err = fmt.Fprintln(file, signature) // Записывает текст в новой строке файла
	utils.Check(err)
	err = file.Close() // Без defer потому что мы записываем данные в файл, а не читаем из него.
	utils.Check(err)
	http.Redirect(writer, request, "/guestbook", http.StatusFound) // StatusFound означает, что запрос был успешным.
}

// Можно добавить recover в каждую функуию, но net/http сам ловит panic внутри handler
