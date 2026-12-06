package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"commerce-platform/internal/domain/ops"
	"commerce-platform/internal/repository"
)

var ErrInvalidGitHubRepositoryBinding = errors.New("invalid GitHub repository binding")

type GitHubRepositoryBindingInput struct {
	ConnectorID        uint   `json:"connector_id"`
	RepositoryFullName string `json:"repository_full_name"`
	Branch             string `json:"branch"`
}

type GitHubRepositoryBindingStatus struct {
	ID                    uint                         `json:"id"`
	ConnectorID           uint                         `json:"connector_id"`
	ConnectorName         string                       `json:"connector_name"`
	Environment           string                       `json:"environment"`
	RepositoryFullName    string                       `json:"repository_full_name"`
	Branch                string                       `json:"branch"`
	RepositoryURL         string                       `json:"repository_url,omitempty"`
	RepositoryPrivate     bool                         `json:"repository_private"`
	RepositoryArchived    bool                         `json:"repository_archived"`
	RepositoryDescription string                       `json:"repository_description,omitempty"`
	LatestCommit          *GitHubRepositoryCommit      `json:"latest_commit,omitempty"`
	WorkflowRun           *GitHubRepositoryWorkflowRun `json:"workflow_run,omitempty"`
	FailedJobs            []GitHubRepositoryFailedJob  `json:"failed_jobs"`
	ReadErrors            []string                     `json:"read_errors"`
	ReadAt                time.Time                    `json:"read_at"`
}

type GitHubRepositoryCommit struct {
	SHA       string    `json:"sha"`
	Message   string    `json:"message"`
	Author    string    `json:"author"`
	Committed time.Time `json:"committed_at"`
	URL       string    `json:"url"`
}

type GitHubRepositoryWorkflowRun struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	DisplayTitle string    `json:"display_title"`
	Event        string    `json:"event"`
	Status       string    `json:"status"`
	Conclusion   string    `json:"conclusion"`
	Branch       string    `json:"branch"`
	HeadSHA      string    `json:"head_sha"`
	URL          string    `json:"url"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type GitHubRepositoryFailedJob struct {
	Name        string   `json:"name"`
	Conclusion  string   `json:"conclusion"`
	FailedSteps []string `json:"failed_steps"`
}

type GitHubRepositoryBindingStatusService struct {
	bindingRepository *repository.OpsGitHubRepositoryBindingRepository
	connectorService  *OpsConnectorService
}

type githubRepositoryMetadata struct {
	FullName      string    `json:"full_name"`
	HTMLURL       string    `json:"html_url"`
	Private       bool      `json:"private"`
	Archived      bool      `json:"archived"`
	Description   string    `json:"description"`
	DefaultBranch string    `json:"default_branch"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type githubRepositoryCommitResponse struct {
	SHA     string `json:"sha"`
	HTMLURL string `json:"html_url"`
	Commit  struct {
		Message string `json:"message"`
		Author  struct {
			Name string    `json:"name"`
			Date time.Time `json:"date"`
		} `json:"author"`
	} `json:"commit"`
	Author *struct {
		Login string `json:"login"`
	} `json:"author"`
}

type githubRepositoryWorkflowRunsResponse struct {
	WorkflowRuns []githubRepositoryWorkflowRunResponse `json:"workflow_runs"`
}

type githubRepositoryWorkflowRunResponse struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	DisplayTitle string    `json:"display_title"`
	Event        string    `json:"event"`
	Status       string    `json:"status"`
	Conclusion   string    `json:"conclusion"`
	Branch       string    `json:"head_branch"`
	HeadSHA      string    `json:"head_sha"`
	HTMLURL      string    `json:"html_url"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type githubRepositoryWorkflowJobsResponse struct {
	Jobs []githubRepositoryWorkflowJobResponse `json:"jobs"`
}

type githubRepositoryWorkflowJobResponse struct {
	Name       string `json:"name"`
	Conclusion string `json:"conclusion"`
	Steps      []struct {
		Name       string `json:"name"`
		Conclusion string `json:"conclusion"`
	} `json:"steps"`
}

func NewGitHubRepositoryBindingStatusService(
	bindingRepository *repository.OpsGitHubRepositoryBindingRepository,
	connectorService *OpsConnectorService,
) *GitHubRepositoryBindingStatusService {
	return &GitHubRepositoryBindingStatusService{
		bindingRepository: bindingRepository,
		connectorService:  connectorService,
	}
}

func (service *GitHubRepositoryBindingStatusService) ListStatuses(
	ctx context.Context,
	environment string,
) ([]GitHubRepositoryBindingStatus, error) {
	if service == nil || service.bindingRepository == nil || service.connectorService == nil {
		return nil, errors.New("GitHub repository status service is not configured")
	}
	bindings, err := service.bindingRepository.ListByEnvironment(strings.TrimSpace(environment))
	if err != nil {
		return nil, err
	}
	statuses := make([]GitHubRepositoryBindingStatus, 0, len(bindings))
	for _, binding := range bindings {
		status, statusErr := service.readBindingStatus(ctx, binding)
		if statusErr != nil {
			return nil, statusErr
		}
		statuses = append(statuses, status)
	}
	sort.Slice(statuses, func(i, j int) bool {
		if statuses[i].Environment == statuses[j].Environment {
			return statuses[i].RepositoryFullName < statuses[j].RepositoryFullName
		}
		return statuses[i].Environment < statuses[j].Environment
	})
	return statuses, nil
}

func (service *GitHubRepositoryBindingStatusService) BindRepository(
	ctx context.Context,
	input GitHubRepositoryBindingInput,
) (*ops.GitHubRepositoryBinding, error) {
	if service == nil || service.bindingRepository == nil || service.connectorService == nil {
		return nil, errors.New("GitHub repository binding service is not configured")
	}
	if input.ConnectorID == 0 {
		return nil, fmt.Errorf("%w: GitHub connection is required", ErrInvalidGitHubRepositoryBinding)
	}
	repositoryFullName := strings.Trim(strings.TrimSpace(input.RepositoryFullName), "/")
	if _, _, valid := splitGitHubRepositoryFullName(repositoryFullName); !valid {
		return nil, fmt.Errorf("%w: repository must use owner/repository format", ErrInvalidGitHubRepositoryBinding)
	}
	connector, err := service.connectorService.Get(input.ConnectorID)
	if err != nil {
		return nil, err
	}
	if connector.Provider != ops.ConnectorProviderGitHub || !connector.Enabled || !connector.CredentialConfigured {
		return nil, fmt.Errorf("%w: select an enabled GitHub connection with credentials", ErrInvalidGitHubRepositoryBinding)
	}
	var metadata githubRepositoryMetadata
	if _, err := service.connectorService.GitHubReadRepositoryResource(
		ctx,
		connector.ID,
		repositoryFullName,
		"repository",
		0,
		nil,
		&metadata,
	); err != nil {
		return nil, fmt.Errorf("read repository from GitHub before binding: %w", err)
	}
	branch := strings.TrimSpace(input.Branch)
	if branch == "" {
		branch = strings.TrimSpace(metadata.DefaultBranch)
	}
	if branch == "" || len(branch) > 255 || strings.ContainsAny(branch, "\r\n") {
		return nil, fmt.Errorf("%w: repository branch is invalid", ErrInvalidGitHubRepositoryBinding)
	}
	if strings.TrimSpace(metadata.FullName) == "" {
		metadata.FullName = repositoryFullName
	}
	if !strings.EqualFold(metadata.FullName, repositoryFullName) {
		return nil, fmt.Errorf("%w: GitHub returned a different repository name", ErrInvalidGitHubRepositoryBinding)
	}
	var branchCommits []githubRepositoryCommitResponse
	if _, err := service.connectorService.GitHubReadRepositoryResource(
		ctx,
		connector.ID,
		metadata.FullName,
		"latest_commit",
		0,
		url.Values{"sha": []string{branch}, "per_page": []string{"1"}},
		&branchCommits,
	); err != nil {
		return nil, fmt.Errorf("read GitHub repository branch before binding: %w", err)
	}
	if len(branchCommits) == 0 {
		return nil, fmt.Errorf("%w: repository branch was not found", ErrInvalidGitHubRepositoryBinding)
	}
	binding := &ops.GitHubRepositoryBinding{
		ConnectorID:        connector.ID,
		RepositoryFullName: metadata.FullName,
		Branch:             branch,
	}
	serviceLocalGitHubRepositoryPushLock.Lock()
	defer serviceLocalGitHubRepositoryPushLock.Unlock()
	if err := service.bindingRepository.Upsert(binding); err != nil {
		return nil, err
	}
	return service.bindingRepository.FindByConnectorAndRepository(connector.ID, metadata.FullName)
}

func (service *GitHubRepositoryBindingStatusService) UnbindRepository(bindingID uint) error {
	if service == nil || service.bindingRepository == nil {
		return errors.New("GitHub repository binding service is not configured")
	}
	if bindingID == 0 {
		return fmt.Errorf("%w: repository binding is required", ErrInvalidGitHubRepositoryBinding)
	}
	serviceLocalGitHubRepositoryPushLock.Lock()
	defer serviceLocalGitHubRepositoryPushLock.Unlock()
	return service.bindingRepository.DeleteByID(bindingID)
}

func (service *GitHubRepositoryBindingStatusService) readBindingStatus(
	ctx context.Context,
	binding ops.GitHubRepositoryBinding,
) (GitHubRepositoryBindingStatus, error) {
	connector, err := service.connectorService.Get(binding.ConnectorID)
	if err != nil {
		return GitHubRepositoryBindingStatus{}, fmt.Errorf("read GitHub connection for repository %s: %w", binding.RepositoryFullName, err)
	}
	status := GitHubRepositoryBindingStatus{
		ID:                 binding.ID,
		ConnectorID:        connector.ID,
		ConnectorName:      connector.Name,
		Environment:        connector.Environment,
		RepositoryFullName: binding.RepositoryFullName,
		Branch:             binding.Branch,
		FailedJobs:         []GitHubRepositoryFailedJob{},
		ReadErrors:         []string{},
		ReadAt:             time.Now().UTC(),
	}

	var metadata githubRepositoryMetadata
	if _, err := service.connectorService.GitHubReadRepositoryResource(
		ctx, connector.ID, binding.RepositoryFullName, "repository", 0, nil, &metadata,
	); err != nil {
		status.ReadErrors = append(status.ReadErrors, "读取仓库信息失败："+err.Error())
	} else {
		status.RepositoryURL = metadata.HTMLURL
		status.RepositoryPrivate = metadata.Private
		status.RepositoryArchived = metadata.Archived
		status.RepositoryDescription = strings.TrimSpace(metadata.Description)
	}

	branch := strings.TrimSpace(binding.Branch)
	if branch == "" {
		branch = strings.TrimSpace(metadata.DefaultBranch)
	}
	if branch != "" {
		var commits []githubRepositoryCommitResponse
		if _, err := service.connectorService.GitHubReadRepositoryResource(
			ctx,
			connector.ID,
			binding.RepositoryFullName,
			"latest_commit",
			0,
			url.Values{"sha": []string{branch}, "per_page": []string{"1"}},
			&commits,
		); err != nil {
			status.ReadErrors = append(status.ReadErrors, "读取分支最新提交失败："+err.Error())
		} else if len(commits) > 0 {
			commit := commits[0]
			author := commit.Commit.Author.Name
			if commit.Author != nil && strings.TrimSpace(commit.Author.Login) != "" {
				author = commit.Author.Login
			}
			status.LatestCommit = &GitHubRepositoryCommit{
				SHA:       strings.TrimSpace(commit.SHA),
				Message:   firstGitHubRepositoryMessageLine(commit.Commit.Message),
				Author:    strings.TrimSpace(author),
				Committed: commit.Commit.Author.Date,
				URL:       commit.HTMLURL,
			}
		}

		var workflowRuns githubRepositoryWorkflowRunsResponse
		if _, err := service.connectorService.GitHubReadRepositoryResource(
			ctx,
			connector.ID,
			binding.RepositoryFullName,
			"workflow_runs",
			0,
			url.Values{"branch": []string{branch}, "per_page": []string{"1"}},
			&workflowRuns,
		); err != nil {
			status.ReadErrors = append(status.ReadErrors, "读取 GitHub Actions 状态失败："+err.Error())
		} else if len(workflowRuns.WorkflowRuns) > 0 {
			latest := workflowRuns.WorkflowRuns[0]
			status.WorkflowRun = &GitHubRepositoryWorkflowRun{
				ID:           latest.ID,
				Name:         strings.TrimSpace(latest.Name),
				DisplayTitle: strings.TrimSpace(latest.DisplayTitle),
				Event:        strings.TrimSpace(latest.Event),
				Status:       strings.TrimSpace(latest.Status),
				Conclusion:   strings.TrimSpace(latest.Conclusion),
				Branch:       strings.TrimSpace(latest.Branch),
				HeadSHA:      strings.TrimSpace(latest.HeadSHA),
				URL:          latest.HTMLURL,
				CreatedAt:    latest.CreatedAt,
				UpdatedAt:    latest.UpdatedAt,
			}
			if latest.ID > 0 && latest.Status == "completed" && latest.Conclusion != "success" {
				status.FailedJobs = service.readFailedGitHubWorkflowJobs(
					ctx,
					connector.ID,
					binding.RepositoryFullName,
					latest.ID,
					&status.ReadErrors,
				)
			}
		}
	}
	return status, nil
}

func (service *GitHubRepositoryBindingStatusService) readFailedGitHubWorkflowJobs(
	ctx context.Context,
	connectorID uint,
	repositoryFullName string,
	runID int64,
	readErrors *[]string,
) []GitHubRepositoryFailedJob {
	var jobsResponse githubRepositoryWorkflowJobsResponse
	if _, err := service.connectorService.GitHubReadRepositoryResource(
		ctx,
		connectorID,
		repositoryFullName,
		"workflow_jobs",
		runID,
		url.Values{"per_page": []string{"100"}},
		&jobsResponse,
	); err != nil {
		*readErrors = append(*readErrors, "读取失败工作项失败："+err.Error())
		return []GitHubRepositoryFailedJob{}
	}
	failedJobs := make([]GitHubRepositoryFailedJob, 0)
	for _, job := range jobsResponse.Jobs {
		if job.Conclusion == "success" || job.Conclusion == "skipped" {
			continue
		}
		failedJob := GitHubRepositoryFailedJob{
			Name:        strings.TrimSpace(job.Name),
			Conclusion:  strings.TrimSpace(job.Conclusion),
			FailedSteps: []string{},
		}
		for _, step := range job.Steps {
			if step.Conclusion == "failure" || step.Conclusion == "cancelled" || step.Conclusion == "timed_out" {
				failedJob.FailedSteps = append(failedJob.FailedSteps, strings.TrimSpace(step.Name))
			}
		}
		failedJobs = append(failedJobs, failedJob)
	}
	return failedJobs
}

func firstGitHubRepositoryMessageLine(value string) string {
	value = strings.TrimSpace(value)
	if newline := strings.IndexAny(value, "\r\n"); newline >= 0 {
		return strings.TrimSpace(value[:newline])
	}
	return value
}
