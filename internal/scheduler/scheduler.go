package scheduler

import (
	"fmt"
	"task-api-golang/internal/db"
	"task-api-golang/internal/repositories"
	"time"
)

func NewTaskDueDateScheduler() {
	timer := time.NewTicker(time.Duration(10 * time.Hour))
	repo := repositories.NewTaskRepository(db.DBInstance)

	for {
		select {
		case <-timer.C:
			tasks, err := repo.GetAllTaskNearOverDue()
			if err != nil {
				//	TODO when error
			}

			if len(tasks) == 0 {
				fmt.Println("Tidak ada data")
			}

			for _, task := range tasks {
				fmt.Println(task.Title)
			}

		}
	}
}
