package main

import (
	"bufio"
	"fmt"
	"os"
)

type Task struct {
	task   string
	status string
}

const AVAILABLE_COMMANDS string = "Для просмотра доступных команд введите info"

func main() {
	todoList := make([]Task, 0)

	todoList = append(todoList, Task{"изучение Go", "В процессе"}, Task{"чтение", "В процессе"})


	fmt.Println("Добро пожаловать в мою первую программу на Golang")
	fmt.Println(AVAILABLE_COMMANDS)

	fmt.Println("		Список дел!")
	fmt.Println("Для просмотра доступных команд введите info")
	fmt.Println("")

	scanner := bufio.NewScanner(os.Stdin)

	for {
		if ok := scanner.Scan(); !ok {
			fmt.Println("Ошибка ввода!")
		}	

		text:= scanner.Text()

		switch text {
		case "info":
			fmt.Println("")
			fmt.Println("Список доступных комнад")
			fmt.Println("info - отображает все доступные команды")
			fmt.Println("show - показывает список дел")
			fmt.Println("add - переход к добавленю задачи в список дел")
			fmt.Println("delete - переход к удалению задачи")
			fmt.Println("exit - выход")
			fmt.Println("")
		case "show": 
			fmt.Println("")

			if len(todoList) == 0 {
				fmt.Println("Список пуст")
			} else {
				showTodo(todoList)
			}
		case "add": {
			fmt.Println("")
			fmt.Println("Введите название задачи!")

			if ok := scanner.Scan(); !ok {
				fmt.Println("Ошибка ввода!")
			}

			taskName:= scanner.Text()

			if taskName == "" {
				fmt.Println("")
				fmt.Println("Некоректное значение")
				fmt.Println("Возврат в главное меню...")
				continue
			}

			fmt.Println("Теперь введите статус задачи, если ввести пустую строку буде присвоен статус по умолчанию \"Не выполнена\"")

			if ok := scanner.Scan(); !ok {
				fmt.Println("Ошибка ввода!")
			}

			statusTask:= scanner.Text()

			if statusTask == "" {
				fmt.Println("")
				fmt.Println("Присвоен статус по умолчанию")

				statusTask = "Не выполнена"
			}

			todoList = append(todoList, Task{taskName, statusTask})
			fmt.Println("")
			fmt.Println("Задача :", taskName, " успешно добавлена, список обновлен")
			fmt.Println("")
			
		}
		case "delete": 
			fmt.Println("")
			fmt.Println("Введите название задачи которую хотите удалить!")

			if ok := scanner.Scan(); !ok {
				fmt.Println("Ошибка ввода!")
			}

			taskName:= scanner.Text()
			ind:= indexOfTask(taskName, todoList)

			if  taskName == "" || ind == -1 {
				fmt.Println("")
				fmt.Println("Некоректное значение")
				fmt.Println("Обратите внимание на регистр")
				fmt.Println("Возврат в главное меню...")
				continue
			}

			todoList = append(todoList[:ind], todoList[ind+1:]...)
			fmt.Println("")
			fmt.Println("Задача успешно удалена")

		case "exit":
			return
		default:
			fmt.Println("Вы ввели неизвестную команду попробуйте еще раз :(")
			fmt.Println(AVAILABLE_COMMANDS)
			fmt.Println("")
		}
	}
}

func showTodo(list []Task) {
	for _, todo:= range list {
		fmt.Println("Задача: ", todo.task)
		fmt.Println("Статус: ", todo.status)
		fmt.Println("")
	}
}

func indexOfTask(nameTask string, list []Task) int {
	for i:= 0; i < len(list); i++ {
		if list[i].task == nameTask {
			return i
		}
	}

	return -1
}
