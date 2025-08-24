package repositories

import (
	"errors"
	"github.com/jinzhu/copier"
	"gorm.io/gorm"
	"task-api-golang/internal/exception"
	"task-api-golang/internal/model/domain/task"
	"time"
)

type TaskRepository interface {
	Create(task task.TaskRequest) (string, error)
	GetById(userId string, id string) (task.TaskResponse, error)
	Update(id string, request task.TaskRequest) (string, error)
	Delete(userId string, id string) error
	GetAll(query task.GetAllTaskQuery) ([]task.TaskResponse, error)
	GetAllTaskNearOverDue() ([]task.Task, error)
	AdminGetAll(query task.GetAllTaskQuery) ([]task.AdminTaskResponse, error)
}

type TaskRepositoryImpl struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) TaskRepository {
	return &TaskRepositoryImpl{
		db: db,
	}
}

func (repo *TaskRepositoryImpl) Create(data task.TaskRequest) (string, error) {
	var taskCopy = task.Task{}

	if err := copier.Copy(&taskCopy, &data); err != nil {
		return "", err
	}

	if err := repo.db.Create(&taskCopy).Error; err != nil {
		return "", exception.Internal(err.Error())
	}

	return taskCopy.Id, nil
}

func (repo *TaskRepositoryImpl) GetById(userId string, id string) (task.TaskResponse, error) {
	data := task.Task{}
	taskResponse := task.TaskResponse{}

	result := repo.db.Where("id = ?", id).Where("user_id = ?", userId).First(&data)

	err := copier.Copy(&taskResponse, &data)
	if err != nil {
		return taskResponse, err
	}

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return taskResponse, exception.NotFound("Task not found")
		}

		return taskResponse, result.Error
	}

	return taskResponse, nil
}

func (repo *TaskRepositoryImpl) Update(id string, data task.TaskRequest) (string, error) {
	var taskCopy = task.Task{}

	if err := copier.Copy(&taskCopy, &data); err != nil {
		return "", err
	}

	var currentTask = task.Task{}

	if err := repo.db.Where("id = ?", id).Where("user_id = ?", data.UserId).First(&currentTask).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", exception.NotFound("Task not found")
		}
		return "", err
	}

	update := repo.db.Model(&task.Task{}).Where("id = ?", id).Updates(&taskCopy)
	if update.Error != nil {
		return "", update.Error
	}

	return taskCopy.Id, nil
}

func (repo *TaskRepositoryImpl) Delete(userId string, id string) error {
	result := repo.db.Where("id = ?", id).Where("user_id = ?", userId).Delete(&task.Task{})

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("task not found")
	}

	return nil
}

func (repo *TaskRepositoryImpl) GetAll(query task.GetAllTaskQuery) ([]task.TaskResponse, error) {
	tasks := []task.Task{}
	taskResponses := []task.TaskResponse{}

	db := repo.db.Model(&task.Task{})

	db.Where("user_id = ?", query.UserId)

	if query.Query != "" {
		db = db.Where("title ILIKE ? OR description ILIKE ? ", "%"+query.Query+"%", "%"+query.Query+"%")
	}

	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}

	if query.Priority != "" {
		db = db.Where("priority = ?", query.Priority)
	}

	if query.Completed != nil {
		db = db.Where("completed = ?", query.Completed)
	}

	if err := db.Find(&tasks).Error; err != nil {
		return nil, err
	}

	if err := copier.Copy(&taskResponses, &tasks); err != nil {
		return nil, err
	}

	return taskResponses, nil
}

func (repo *TaskRepositoryImpl) GetAllTaskNearOverDue() ([]task.Task, error) {
	tasks := []task.Task{}

	now := time.Now()
	reminderWindow := now.Add(1 * time.Hour)

	db := repo.db.Model(&task.Task{})

	db = db.Where("status = ?", task.InProgress.String()).Where("due_date_at BETWEEN ? AND ?", now, reminderWindow)

	if err := db.Find(&tasks).Error; err != nil {
		return tasks, err
	}

	return tasks, nil
}

func (repo *TaskRepositoryImpl) AdminGetAll(query task.GetAllTaskQuery) ([]task.AdminTaskResponse, error) {
	tasks := []task.Task{}
	taskResponses := []task.AdminTaskResponse{}

	db := repo.db.Model(&task.Task{})

	db = db.Preload("User", func(userCol *gorm.DB) *gorm.DB {
		return userCol.Select("*")
	})

	if query.Query != "" {
		db = db.Where("title ILIKE ? OR description ILIKE ? ", "%"+query.Query+"%", "%"+query.Query+"%")
	}

	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}

	if query.Priority != "" {
		db = db.Where("priority = ?", query.Priority)
	}

	if query.Completed != nil {
		db = db.Where("completed = ?", query.Completed)
	}

	if err := db.Find(&tasks).Error; err != nil {
		return nil, err
	}

	if err := copier.Copy(&taskResponses, &tasks); err != nil {
		return nil, err
	}

	return taskResponses, nil
}
