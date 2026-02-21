package main

import (
	"fmt"
	"sort"
	"strings"
)

func main() {
	slice := []string{"пятак", "пятка", "тяпка", "листок", "стол", "слиток", "столик"}
	fmt.Println(Anagrams(slice))
}

func Anagrams(slice []string) map[string][]string {
	var arr []rune                             // Выделяем память под временный массив рун слова
	m := make(map[string][]string, len(slice)) // Промежуточный map для подсчета слов
	result := make(map[string][]string, len(slice))

	// Временная сложность этого цикла - O(n * m log(m))
	// n - кол-во слов, m - средняя длина слова, m * log(m) - сортировка слова
	// Конвертация строки в слайс рун O(n), но он упрощается
	// Благодаря заранее выделенному размеру слайс m не алоцируется при append - O(1)
	for _, val := range slice {
		val = strings.ToLower(val) // Приводим к нижнему регистру
		arr = []rune(val)          // Переводим слово в слайс рун
		// Сортируем слайс рун слова
		sort.Slice(arr, func(i, j int) bool {
			return arr[i] < arr[j]
		})
		// Анограммы, если внутри отсортировать буквы слова - одинаковые всегда
		// Добавляем слово по отсортированному ключу
		m[string(arr)] = append(m[string(arr)], val)
	}

	// O(n) - перебор всех значений
	// O(1) - работа с map в лучшем случае
	for k, v := range m {
		// Если запись встречается только 1 раз - пропускаем
		if len(v) == 1 {
			continue
		} else {
			// Иначе добавляем срез ключа в итоговый словарь и присваем в качестве ключа первый элемент словаря
			result[m[k][0]] = m[k]
		}
	}
	// Итого O(n * m log(m) + O(n)), но сумма упрощается.
	// O(n * m log(m))
	return result
}
