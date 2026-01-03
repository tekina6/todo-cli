package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

func generateUuid()(string,error){

	uuid,err_uuid := uuid.NewUUID()

	if err_uuid != nil {
		log.Fatal("Error generated while generating UUID", err_uuid)
		return "",err_uuid
	}

	return uuid.String(),nil
	
}

func writeToFile(file *os.File,task string)(string,error){
	
	writer := bufio.NewWriter(file);

	uuid,err_uuid := generateUuid()

	if err_uuid != nil {
		log.Fatal(err_uuid)
	}

    _,err := writer.WriteString(uuid + " -> " + task)

	if err != nil {
		log.Fatal("Error while writing to the file", err);
		return "404",err;
	}

	err = writer.Flush()

	if err != nil {
		log.Fatal("Error while flushing the file ", err);
		return "404",err;
	}

	return "200",nil;
}

func main() {

	fmt.Println("Welcome to CLI ToDo Application")

	path := "tasks/task.txt"

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		log.Fatal("Error while creating the file path", err);
	}

	// returns the pointer to file
	file,err_file := os.OpenFile(path,os.O_CREATE|os.O_RDWR | os.O_APPEND, 0644)

	if err_file != nil {
		log.Fatal("Error while creating the file", err_file);
	}

	defer file.Close()

	fmt.Printf("Please add a task:\n");
	
	reader := bufio.NewReader(os.Stdin);
	user_input, err := reader.ReadString('\n');
	
	if err != nil {
		log.Fatal(err)
	}

	success,err := writeToFile(file,user_input)

	if err != nil {
		log.Fatal("Error while writing to the file", err);

	}

	fmt.Println("Task added successfully", success);

}