package main

import (
	"fmt"
	"time"
)

func main() {
	var x float64
	var y float64
	var operator string
	fmt.Print("Введите выражение через пробел, например 6 + 7 и нажмите ENTER: ")
	fmt.Scan(&x, &operator, &y)
	switch operator {
	case "+":
		result := x + y
		fmt.Println(result)
		fmt.Print("Нажмите Enter для выхода...")
		fmt.Scanln()
	case "-":
		result := x - y
		fmt.Println(result)
	case "*":
		result := x * y
		fmt.Println(result)
	case "/":
		if y == 0 {
			fmt.Println("Если разделить на 0 то получим бесконечность!")
			break
		}
		result := x / y
		fmt.Println(result)
	default:
		fmt.Println("Работают только +, -, *, /")
	}
	time.Sleep(5 * time.Second)
}
