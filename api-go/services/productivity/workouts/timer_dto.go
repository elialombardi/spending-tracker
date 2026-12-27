package workouts

import "time"

// CreateTimerRequest represents payload to create/add an interval timer
type CreateTimerRequest struct {
	Name        string `json:"name" validate:"required,min=1,max=100"`
	LookupName  string `json:"lookupName" validate:"omitempty,max=100"`
	Duration    int    `json:"duration" validate:"required,gt=0"` // duration in seconds
	Color       string `json:"color" validate:"omitempty,hexcolor"`
	Description string `json:"description" validate:"omitempty,max=1000"`
	ImageURL    string `json:"imageUrl" validate:"omitempty,max=2048,startswith=https://,http_url"`
}

// UpdateTimerRequest represents payload for updating an interval timer
type UpdateTimerRequest struct {
	Name        string `json:"name" validate:"omitempty,min=1,max=100"`
	LookupName  string `json:"lookupName" validate:"omitempty,max=100"`
	Duration    int    `json:"duration" validate:"omitempty,gt=0"`
	Color       string `json:"color" validate:"omitempty,hexcolor"`
	Description string `json:"description" validate:"omitempty,max=1000"`
	ImageURL    string `json:"imageUrl" validate:"omitempty,max=2048,startswith=https://,http_url"`
}

// TimerResponse represents JSON returned to the client
type TimerResponse struct {
	ID          uint      `json:"id"`
	SessionID   uint      `json:"sessionId"`
	Name        string    `json:"name"`
	LookupName  string    `json:"lookupName,omitempty"`
	Duration    int       `json:"duration"`
	Color       string    `json:"color"`
	Description string    `json:"description,omitempty"`
	ImageURL    string    `json:"imageUrl,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
