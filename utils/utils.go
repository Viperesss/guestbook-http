package utils

import (
	"bufio"
	"log"
	"os"
)

// getStrings возвращает сегмент строк, прочитанный из fileName, по одной строке на каждую строку файла.
func GetString(fileName string) []string {
	var lines []string
	file, err := os.Open(fileName) // Открывает файл
	if os.IsNotExist(err) {        // Если возвращается ошибка, указывающая на то, что файл не существует...
		return nil // ...вернуть nil вместо сегмента строк
	}
	Check(err)         // Для любой другой разновидности ошибки сообщить о ней и завершить работу
	defer file.Close() // После выхода из функции позаботиться о том, чтобы файл был закрыт
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	Check(scanner.Err()) // Сообщить о любых ошибках обработки файла и завершить работу
	return lines
}

// check вызывает log.Fatal для любых ошибок, отличных от nil
func Check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
