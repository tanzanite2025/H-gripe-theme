package ops

import "time"

type GitHubRepositoryBinding struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	ConnectorID        uint      `gorm:"not null;uniqueIndex:idx_ops_github_repository_binding_connector_repository,priority:1" json:"connector_id"`
	RepositoryFullName string    `gorm:"size:255;not null;uniqueIndex:idx_ops_github_repository_binding_connector_repository,priority:2" json:"repository_full_name"`
	Branch             string    `gorm:"size:255;not null;default:''" json:"branch"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (GitHubRepositoryBinding) TableName() string {
	return "ops_github_repository_bindings"
}
