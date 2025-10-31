package environment

import "time"

// Environment represents an Apollo Environment
type Environment struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	SpaceID     string                 `json:"space_id"`
	Status      string                 `json:"status,omitempty"`
	CreatedAt   time.Time              `json:"created_at,omitempty"`
	UpdatedAt   time.Time              `json:"updated_at,omitempty"`
	Labels      map[string]string      `json:"labels,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// CreateEnvironmentRequest contains parameters for creating an environment
type CreateEnvironmentRequest struct {
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	SpaceID     string            `json:"space_id"`
	Labels      map[string]string `json:"labels,omitempty"`
}

// UpdateEnvironmentRequest contains parameters for updating an environment
type UpdateEnvironmentRequest struct {
	ID          string            `json:"id"`
	Name        string            `json:"name,omitempty"`
	Description string            `json:"description,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
}

// EnvironmentFilters contains filters for listing environments
type EnvironmentFilters struct {
	SpaceID string
	Status  string
	Labels  map[string]string
}
