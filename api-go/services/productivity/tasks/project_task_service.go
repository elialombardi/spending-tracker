package tasks

import (
	"github.com/google/uuid"

	"gorm.io/gorm"
)

type ProjectTaskService struct {
	db *gorm.DB
}

type TaskWithProject struct {
	Task    TaskEntity
	Project ProjectEntity
}

func NewProjectTaskService(database *gorm.DB) *ProjectTaskService {
	return &ProjectTaskService{db: database}
}

func (s *ProjectTaskService) ListProjects() ([]ProjectEntity, error) {
	var projects []ProjectEntity
	err := s.db.Order("name ASC, id ASC").Find(&projects).Error
	return projects, err
}

func (s *ProjectTaskService) GetProject(id uuid.UUID) (ProjectEntity, error) {
	var project ProjectEntity
	err := s.db.First(&project, "id = ?", id).Error
	return project, err
}

func (s *ProjectTaskService) CreateProject(payload ProjectEntity) (ProjectEntity, error) {
	payload.ID = uuid.UUID{}
	if err := s.db.Create(&payload).Error; err != nil {
		return ProjectEntity{}, err
	}
	return payload, nil
}

func (s *ProjectTaskService) UpdateProject(id uuid.UUID, payload ProjectEntity) (ProjectEntity, error) {
	var existing ProjectEntity
	if err := s.db.First(&existing, "id = ?", id).Error; err != nil {
		return ProjectEntity{}, err
	}
	existing.Name = payload.Name
	existing.Description = payload.Description
	if err := s.db.Save(&existing).Error; err != nil {
		return ProjectEntity{}, err
	}
	return existing, nil
}

func (s *ProjectTaskService) DeleteProject(id uuid.UUID) (bool, error) {
	result := s.db.Delete(&ProjectEntity{}, "id = ?", id)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (s *ProjectTaskService) ListTasks() ([]TaskWithProject, error) {
	var tasks []TaskEntity
	err := s.db.Preload("Project").Order("task_date DESC, id DESC").Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	result := make([]TaskWithProject, 0, len(tasks))
	for _, task := range tasks {
		result = append(result, TaskWithProject{Task: task, Project: task.Project})
	}
	return result, nil
}

func (s *ProjectTaskService) GetTask(id uuid.UUID) (TaskWithProject, error) {
	var task TaskEntity
	if err := s.db.Preload("Project").First(&task, "id = ?", id).Error; err != nil {
		return TaskWithProject{}, err
	}
	return TaskWithProject{Task: task, Project: task.Project}, nil
}

func (s *ProjectTaskService) CreateTask(payload TaskEntity) (TaskWithProject, error) {
	// Don't set ID, let GORM handle it
	// payload.ID = 0
	if err := s.db.Create(&payload).Error; err != nil {
		return TaskWithProject{}, err
	}
	return s.GetTask(payload.ID)
}

func (s *ProjectTaskService) UpdateTask(id uuid.UUID, payload TaskEntity) (TaskWithProject, error) {
	var existing TaskEntity
	if err := s.db.First(&existing, "id = ?", id).Error; err != nil {
		return TaskWithProject{}, err
	}
	existing.ProjectID = payload.ProjectID
	existing.Name = payload.Name
	existing.Cost = payload.Cost
	existing.TaskDate = payload.TaskDate
	existing.SentOn = payload.SentOn
	existing.Description = payload.Description
	if err := s.db.Save(&existing).Error; err != nil {
		return TaskWithProject{}, err
	}
	return s.GetTask(id)
}

func (s *ProjectTaskService) DeleteTask(id uuid.UUID) (bool, error) {
	result := s.db.Delete(&TaskEntity{}, "id = ?", id)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (s *ProjectTaskService) AssignProjectToTasks(projectId uuid.UUID, taskIds []uuid.UUID) (bool, error) {
	result := s.db.Model(&TaskEntity{}).Where("id IN ?", taskIds).Update("project_id", projectId)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}
