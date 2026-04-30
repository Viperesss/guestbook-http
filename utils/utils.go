package utils

import (
	"bufio"
	"os"
)

// getStrings возвращает сегмент строк, прочитанный из fileName, по одной строке на каждую строку файла.
func GetString(fileName string) ([]string, error) {
	var lines []string

	file, err := os.Open(fileName) // Открывает файл
	if err != nil {
		if os.IsNotExist(err) { // Если возвращается ошибка, указывающая на то, что файл не существует...
			return nil, nil // ...вернуть nil вместо сегмента строк
		}
		return nil, err
	}

	defer file.Close() // После выхода из функции позаботиться о том, чтобы файл был закрыт

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}
