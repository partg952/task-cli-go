package main

import (
	"fmt"
	"strings"
	"task-cli/task"
)

func main() {
	manager := task.NewManager()
	for {
		var user_command string
		fmt.Scanln(&user_command)
		user_command_split := strings.Split(user_command, " ")
		fmt.Println(user_command_split)
		if string(user_command_split[0]) == "add-task" {
			task := task.CreateTask(user_command_split[1])
			manager.Add(task)
		} else if string(user_command_split[0]) == "set-complete" {
			manager.SetComplete(user_command_split[1])
		} else if string(user_command_split[0]) == "display-tasks" {
			for _, v := range manager.Tasks {
				fmt.Printf("Name: %v\n Created At: %v\n Completed: %v\n", v.Name, v.CreatedAt, v.Completed)
			}
		}
	}
}
