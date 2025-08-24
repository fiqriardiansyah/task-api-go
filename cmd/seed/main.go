package main

import (
	"fmt"
	"task-api-golang/internal/db/seeders"
)

func main() {
	fmt.Println("SEEDING THE DATABASE 🌱")
	seeders.RolesSeed()
	fmt.Println("SEED SUCCESS 💯")
}
