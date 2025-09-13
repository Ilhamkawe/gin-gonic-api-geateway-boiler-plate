package entities

import (
	"time"
)

// Project represents the project entity in the domain
type Project struct {
	ID           uint          `json:"id" gorm:"primaryKey"`
	Title        string        `json:"title" gorm:"not null"`
	Description  string        `json:"description"`
	GoalAmount   float64       `json:"goal_amount" gorm:"not null"`
	RaisedAmount float64       `json:"raised_amount" gorm:"default:0"`
	Status       ProjectStatus `json:"status" gorm:"default:'draft'"`
	UserID       uint          `json:"user_id" gorm:"not null"`
	User         User          `json:"user,omitempty" gorm:"foreignKey:UserID"`
	StartDate    *time.Time    `json:"start_date"`
	EndDate      *time.Time    `json:"end_date"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

// ProjectStatus defines the available project statuses
type ProjectStatus string

const (
	ProjectStatusDraft     ProjectStatus = "draft"
	ProjectStatusActive    ProjectStatus = "active"
	ProjectStatusCompleted ProjectStatus = "completed"
	ProjectStatusCancelled ProjectStatus = "cancelled"
)

// ProjectCreateRequest represents the request to create a new project
type ProjectCreateRequest struct {
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description"`
	GoalAmount  float64    `json:"goal_amount" binding:"required,gt=0"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
}

// ProjectUpdateRequest represents the request to update a project
type ProjectUpdateRequest struct {
	Title       string        `json:"title,omitempty"`
	Description string        `json:"description,omitempty"`
	GoalAmount  *float64      `json:"goal_amount,omitempty"`
	Status      ProjectStatus `json:"status,omitempty"`
	StartDate   *time.Time    `json:"start_date,omitempty"`
	EndDate     *time.Time    `json:"end_date,omitempty"`
}

// ProjectResponse represents the project response
type ProjectResponse struct {
	ID           uint          `json:"id"`
	Title        string        `json:"title"`
	Description  string        `json:"description"`
	GoalAmount   float64       `json:"goal_amount"`
	RaisedAmount float64       `json:"raised_amount"`
	Status       ProjectStatus `json:"status"`
	UserID       uint          `json:"user_id"`
	User         *UserResponse `json:"user,omitempty"`
	StartDate    *time.Time    `json:"start_date"`
	EndDate      *time.Time    `json:"end_date"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

// ToResponse converts Project entity to ProjectResponse
func (p *Project) ToResponse() ProjectResponse {
	response := ProjectResponse{
		ID:           p.ID,
		Title:        p.Title,
		Description:  p.Description,
		GoalAmount:   p.GoalAmount,
		RaisedAmount: p.RaisedAmount,
		Status:       p.Status,
		UserID:       p.UserID,
		StartDate:    p.StartDate,
		EndDate:      p.EndDate,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	}

	if p.User.ID != 0 {
		userResponse := p.User.ToResponse()
		response.User = &userResponse
	}

	return response
}
