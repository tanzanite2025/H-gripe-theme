package repository

import (
	"commerce-platform/internal/domain/ops"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OpsGitHubRepositoryBindingRepository struct {
	db *gorm.DB
}

func NewOpsGitHubRepositoryBindingRepository(db *gorm.DB) *OpsGitHubRepositoryBindingRepository {
	return &OpsGitHubRepositoryBindingRepository{db: db}
}

func (repository *OpsGitHubRepositoryBindingRepository) ListByEnvironment(environment string) ([]ops.GitHubRepositoryBinding, error) {
	var bindings []ops.GitHubRepositoryBinding
	query := repository.db.Model(&ops.GitHubRepositoryBinding{}).
		Joins("JOIN ops_connectors AS connector ON connector.id = ops_github_repository_bindings.connector_id").
		Where("connector.deleted_at IS NULL")
	if environment != "" {
		query = query.Where("connector.environment = ?", environment)
	}
	err := query.Order("ops_github_repository_bindings.repository_full_name ASC").Find(&bindings).Error
	return bindings, err
}

func (repository *OpsGitHubRepositoryBindingRepository) FindByID(bindingID uint) (*ops.GitHubRepositoryBinding, error) {
	var binding ops.GitHubRepositoryBinding
	if err := repository.db.First(&binding, bindingID).Error; err != nil {
		return nil, err
	}
	return &binding, nil
}

func (repository *OpsGitHubRepositoryBindingRepository) FindByConnectorAndRepository(
	connectorID uint,
	repositoryFullName string,
) (*ops.GitHubRepositoryBinding, error) {
	var binding ops.GitHubRepositoryBinding
	err := repository.db.Where(
		"connector_id = ? AND LOWER(repository_full_name) = LOWER(?)",
		connectorID,
		repositoryFullName,
	).First(&binding).Error
	if err != nil {
		return nil, err
	}
	return &binding, nil
}

func (repository *OpsGitHubRepositoryBindingRepository) Upsert(binding *ops.GitHubRepositoryBinding) error {
	return repository.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "connector_id"}, {Name: "repository_full_name"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"branch",
			"updated_at",
		}),
	}).Create(binding).Error
}

func (repository *OpsGitHubRepositoryBindingRepository) DeleteByID(bindingID uint) error {
	return repository.db.Where("id = ?", bindingID).
		Delete(&ops.GitHubRepositoryBinding{}).Error
}
