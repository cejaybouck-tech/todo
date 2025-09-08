package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
)

type Task struct {
	Description string;
	Completed bool;
}

func main() {
	tasks := loadTasksFromFile();

	//flagsets for sub commands
	addCmd := flag.NewFlagSet("add", flag.ExitOnError)
	listCmd := flag.NewFlagSet("list", flag.ExitOnError)
	completeCmd := flag.NewFlagSet("complete", flag.ExitOnError)
	deleteCmd := flag.NewFlagSet("delete", flag.ExitOnError)

	//flags for seach subcommand
	addTask := addCmd.String("task","","Task description to add")
	completeTask := completeCmd.Int("id",0,"Task id number to be completed")
	deleteTask := deleteCmd.Int("id",0,"Task id number to be deleted")
	
	//check if command is valid
	if len(os.Args) < 2 {
		fmt.Println("Usage: ./todo <command> [args]")
		os.Exit(1);
	}

	switch os.Args[1] {
	case "add":
		addCmd.Parse(os.Args[2:])
		if *addTask == "" {
			addCmd.Usage()
			os.Exit(1)
		}
		
		newTask := Task{Description: *addTask, Completed: false};
		addNewTask(tasks, newTask)

	case "list":
		listCmd.Parse((os.Args[2:]))
		fmt.Println("Listing Commands...")
		for index, value := range tasks {
			fmt.Printf("id: %d task: %s completed: %v\n", index+1, value.Description, value.Completed);
		}

	case "complete":
		completeCmd.Parse(os.Args[2:])
		if *completeTask == 0 {
			completeCmd.Usage();
			os.Exit(1)
		}
		updateCompletedTask(tasks, *completeTask);

	case "delete":
		deleteCmd.Parse(os.Args[2:])
		if *deleteTask == 0 {
			deleteCmd.Usage()
			os.Exit(1)
		}
		deleteFromTasks(tasks, *deleteTask)

	default:
		fmt.Println("Unknown command:", os.Args[1])
		fmt.Println("Usage: ./todo <command> [args]")
		fmt.Println("Commands: add, list, complete, delete")
		os.Exit(1)
	}
}

func loadTasksFromFile() []Task {
	file,err := os.ReadFile("Tasks.json")
	tasks := make([]Task, 0)

	if(err != nil){
		fmt.Println("No tasks exist, create file to store tasks")
		os.Create("Tasks.json")
		return tasks;
	}

	//set data in file to tasks
	json.Unmarshal(file, &tasks)

	//fmt.Printf("File Contents %+v\n", tasks)
	//todo: populate the tasks slice with the file contents after the add method is created
	return tasks
}

func addNewTask(tasks []Task, newTask Task) {
	fmt.Printf("New task: %+v\n", newTask)
	tasks = append(tasks,newTask);
	fmt.Printf("all Tasks: %+v\n", tasks)
	saveTasks(tasks);
}

func updateCompletedTask(tasks []Task, index int) {
	tasks[index].Completed = true;
	saveTasks(tasks);
}

func deleteFromTasks(tasks []Task, index int) {
	tasks = slices.Delete(tasks, index-1, index)
	saveTasks(tasks);
}

func saveTasks(tasks []Task) {

	convertedTasks, err := json.Marshal(tasks)

	if(err != nil){
		fmt.Println("Error while saving tasks")
		return;
	}

	os.WriteFile("Tasks.json", convertedTasks, 0644);
	fmt.Println("Tasks saved")

}