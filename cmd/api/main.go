package main

import (
	"fmt"
	_ "github.com/joho/godotenv/autoload"
	"os"
	"task-api-golang/internal/db"
	"task-api-golang/internal/scheduler"
	"task-api-golang/internal/server"
)

func main() {
	db.New()
	serverInstance := server.New()
	serverInstance.RegisterFiberRoutes()

	go scheduler.NewTaskDueDateScheduler()

	port := os.Getenv("PORT")
	host := os.Getenv("HOST")
	fmt.Printf("Server is running on %s %s \n", host, port)
	err := serverInstance.Listen(fmt.Sprintf("%s:%s", host, port))
	if err != nil {
		panic(fmt.Sprintf("http server error: %s", err))
	}
}
