package services

import (
	"task-api-golang/internal/model/domain/task"
	"task-api-golang/internal/repositories"
)

type TaskService interface {
	Create(task task.TaskRequest) (string, error)
	GetById(userId string, id string) (task.TaskResponse, error)
	Update(id string, request task.TaskRequest) (string, error)
	Delete(userId string, id string) error
	GetAll(query task.GetAllTaskQuery) ([]task.TaskResponse, error)
	AdminGetAll(query task.GetAllTaskQuery) ([]task.AdminTaskResponse, error)
}

type TaskServiceImpl struct {
	repo repositories.TaskRepository
}

func NewTaskService(repo repositories.TaskRepository) TaskService {
	return &TaskServiceImpl{
		repo,
	}
}

func (service *TaskServiceImpl) Create(task task.TaskRequest) (string, error) {
	id, err := service.repo.Create(task)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (service *TaskServiceImpl) GetById(userId string, id string) (task.TaskResponse, error) {
	res, err := service.repo.GetById(userId, id)
	if err != nil {
		return task.TaskResponse{}, err
	}
	return res, nil
}

func (service *TaskServiceImpl) Update(id string, task task.TaskRequest) (string, error) {
	return service.repo.Update(id, task)
}

func (service *TaskServiceImpl) Delete(userId string, id string) error {
	return service.repo.Delete(userId, id)
}

func (service *TaskServiceImpl) GetAll(query task.GetAllTaskQuery) ([]task.TaskResponse, error) {
	return service.repo.GetAll(query)
}

func (service *TaskServiceImpl) AdminGetAll(query task.GetAllTaskQuery) ([]task.AdminTaskResponse, error) {
	return service.repo.AdminGetAll(query)
}
