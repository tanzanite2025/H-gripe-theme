package repository

import (
	"testing"

	"commerce-platform/internal/domain/ops"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestOpsGitHubRepositoryBindingRepositoryUpsertsAndFiltersByConnectorEnvironment(t *testing.T) {
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := database.AutoMigrate(&ops.Connector{}, &ops.GitHubRepositoryBinding{}); err != nil {
		t.Fatal(err)
	}

	connector := ops.Connector{
		Name:        "GitHub Local",
		Provider:    ops.ConnectorProviderGitHub,
		Environment: ops.ConnectorEnvironmentLocal,
		Endpoint:    "https://api.github.com/user",
		AuthType:    ops.ConnectorAuthBearer,
		Status:      ops.ConnectorStatusActive,
		Enabled:     true,
	}
	if err := database.Create(&connector).Error; err != nil {
		t.Fatal(err)
	}

	bindingRepository := NewOpsGitHubRepositoryBindingRepository(database)
	binding := &ops.GitHubRepositoryBinding{
		ConnectorID:        connector.ID,
		RepositoryFullName: "owner/repository",
		Branch:             "main",
	}
	if err := bindingRepository.Upsert(binding); err != nil {
		t.Fatal(err)
	}
	createdBinding, err := bindingRepository.FindByConnectorAndRepository(connector.ID, binding.RepositoryFullName)
	if err != nil {
		t.Fatal(err)
	}
	if createdBinding.ID == 0 || createdBinding.Branch != "main" {
		t.Fatalf("created binding = %#v, want an identified main branch binding", createdBinding)
	}

	updatedBinding := &ops.GitHubRepositoryBinding{
		ConnectorID:        connector.ID,
		RepositoryFullName: "owner/repository",
		Branch:             "develop",
	}
	if err := bindingRepository.Upsert(updatedBinding); err != nil {
		t.Fatal(err)
	}
	storedBinding, err := bindingRepository.FindByConnectorAndRepository(connector.ID, binding.RepositoryFullName)
	if err != nil {
		t.Fatal(err)
	}
	if storedBinding.ID != createdBinding.ID || storedBinding.Branch != "develop" {
		t.Fatalf("upserted binding = %#v, want same ID and updated branch", storedBinding)
	}

	localBindings, err := bindingRepository.ListByEnvironment(ops.ConnectorEnvironmentLocal)
	if err != nil {
		t.Fatal(err)
	}
	if len(localBindings) != 1 || localBindings[0].ID != createdBinding.ID {
		t.Fatalf("local bindings = %#v, want the stored binding", localBindings)
	}
	productionBindings, err := bindingRepository.ListByEnvironment(ops.ConnectorEnvironmentProduction)
	if err != nil {
		t.Fatal(err)
	}
	if len(productionBindings) != 0 {
		t.Fatalf("production bindings = %#v, want none", productionBindings)
	}
}
