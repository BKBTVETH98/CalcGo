package service

import (
	"fmt"
	"github.com/Knetic/govaluate"
	"strconv"
)

var UIIDs int

// initDB функция для работы с бд

// IdForCalc сделал вспомогательную функцию для ID записи
func IdForCalc(calcId *int) string {
	*calcId++
	fmt.Println("ID - ", *calcId)
	return strconv.Itoa(*calcId)
}

// CalcExp функция, для того чтобы считать выражения
func CalcExp(exp string) (string, error) {
	expr, err := govaluate.NewEvaluableExpression(exp) // объявляем метод для вычислений
	if err != nil {
		return "", err // если выражение неправильное
	}
	result, err := expr.Evaluate(nil) // считаем и записываем ответ
	if err != nil {
		return "", err // если какая то ошибка деление на 0
	}
	return fmt.Sprintf("%v", result), nil // возвращаем ответ результат
}
