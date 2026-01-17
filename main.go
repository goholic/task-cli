package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

// task blueprint
type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// utility
func argExists(i int) bool {
	return len(os.Args) > i
}

// add utility
func addTask(filename string) error {
	if argExists(2) {
		description := os.Args[2]

		var tasks []Task
		tasks, err := loadTasks(filename)

		if err != nil {
			return err
		}

		newTaskId := 1
		if len(tasks) > 0 {
			lastTaskId := tasks[len(tasks)-1].ID
			newTaskId = lastTaskId + 1
		}

		newTask := Task{
			ID:          newTaskId,
			Description: description,
			Status:      "todo",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		tasks = append(tasks, newTask)
		err = saveTasks(filename, tasks)

		if err != nil {
			return err
		}

		return nil
	}

	return errors.New("No Task Description Provided.")
}

// find utility
func findTaskById(tasks *[]Task, strid string) (*Task, error) {
	id, err := strconv.Atoi(strid)

	if err != nil {
		return &Task{}, err
	}

	for i := range *tasks {
		if (*tasks)[i].ID == id {
			return &(*tasks)[i], nil
		}
	}

	return &Task{}, errors.New("Task Not Found")

}

// update utility
func updateTask(filename string) error {
	if len(os.Args) > 3 {
		var tasks []Task
		tasks, err := loadTasks(filename)

		if err != nil {
			return err
		}

		task, err := findTaskById(&tasks, os.Args[2])
		if err != nil {
			return err
		}

		data := Task{
			ID:          task.ID,
			Description: os.Args[3],
			Status:      task.Status,
			CreatedAt:   task.CreatedAt,
			UpdatedAt:   time.Now(),
		}

		*task = data

		saveTasks(filename, tasks)

		return nil
	}

	return errors.New("No Update Description Provided")
}

// delete utility
func deleteTask(filename string) error {
	if len(os.Args) > 2 {
		var tasks []Task
		tasks, err := loadTasks(filename)

		if err != nil {
			return err
		}

		taskid, err := strconv.Atoi(os.Args[2])
		if err != nil {
			return err
		}

		for i, task := range tasks {
			if task.ID == taskid {
				tasks = append(tasks[:i], tasks[i+1:]...)
				return saveTasks(filename, tasks)
			}
		}

	}

	return errors.New("Task Not Found")
}

func markTask(filename string, status string) error {
	if len(os.Args) > 2 {
		var tasks []Task
		tasks, err := loadTasks(filename)

		if err != nil {
			return err
		}

		task, err := findTaskById(&tasks, os.Args[2])
		if err != nil {
			return err
		}

		data := Task{
			ID:          task.ID,
			Description: task.Description,
			Status:      status,
			CreatedAt:   task.CreatedAt,
			UpdatedAt:   time.Now(),
		}

		*task = data

		saveTasks(filename, tasks)

		return nil
	}

	return errors.New("Command Not Found")
}

// list utility
func listTasks(filename string) error {
	filter := ""

	if argExists(2) {
		filter = os.Args[2]
	}

	var tasks []Task
	tasks, err := loadTasks(filename)

	if err != nil {
		return err
	}

	fmt.Println("ID  Status      Description")
	fmt.Println("--------------------------------")

	for _, task := range tasks {
		if filter != "" {
			if task.Status == filter {
				fmt.Printf("%d   %s   %s\n", task.ID, task.Status, task.Description)
			}
		} else {
			fmt.Printf("%d   %s   %s\n", task.ID, task.Status, task.Description)
		}
	}

	return nil
}

// load utility
func loadTasks(filename string) ([]Task, error) {

	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return []Task{}, nil
	}

	data, err := os.ReadFile(filename)

	if err != nil {
		return []Task{}, err
	}

	var tasks []Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return []Task{}, err
	}

	return tasks, nil
}

// save utility
func saveTasks(filename string, tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", " ")

	if err != nil {
		return err
	}

	err = os.WriteFile(filename, data, 0644)

	if err != nil {
		return err
	}

	return nil
}

func main() {
	filename := "tasks.json"
	if len(os.Args) < 2 {
		fmt.Println("Usage: task-cli <command> [arguments]")
		return
	}

	switch os.Args[1] {
	case "add":
		err := addTask(filename)
		if err != nil {
			fmt.Println("Error adding task:", err)
		} else {
			fmt.Println("Task added successfully!")
		}
	case "list":
		err := listTasks(filename)
		if err != nil {
			fmt.Println("Error listing tasks:", err)
		}
	case "update":
		err := updateTask(filename)
		if err != nil {
			fmt.Println("Error updating task:", err)
		} else {
			fmt.Println("Task updated successfully!")
		}

	case "delete":
		err := deleteTask(filename)
		if err != nil {
			fmt.Println("Error deleting task:", err)
		} else {
			fmt.Println("Task deleted successfully!")
		}

	case "mark-in-progress":
		err := markTask(filename, "in-progress")
		if err != nil {
			fmt.Println("Error updating status:", err)
		} else {
			fmt.Println("Task marked as in-progress!")
		}
	case "mark-done":
		err := markTask(filename, "done")
		if err != nil {
			fmt.Println("Error updating status:", err)
		} else {
			fmt.Println("Task marked as done!")
		}
	default:
		fmt.Println("Unknown Command!")
	}
}
