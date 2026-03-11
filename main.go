package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"task-cli/task"
)

func main() {
	manager := task.NewManager()
	scanner := bufio.NewScanner(os.Stdin)
	for {
		if scanner.Scan() {
			line := scanner.Text()
			if line == "" {
				break
			}
			user_command_split := strings.Split(line, " ")
			if string(user_command_split[0]) == "add-task" {
				task := task.CreateTask(user_command_split[1])
				manager.Add(task)
				fmt.Println("Task added")
			} else if string(user_command_split[0]) == "set-complete" {
				manager.SetComplete(user_command_split[1])
				fmt.Println("Status updated")
			} else if string(user_command_split[0]) == "display-tasks" {
				for _, v := range manager.Tasks {
					fmt.Printf("Name: %v\nCreated At: %v\nCompleted: %v\n", v.Name, v.CreatedAt, v.Completed)
				}
			} else {
				continue
			}

		}

	}

}
