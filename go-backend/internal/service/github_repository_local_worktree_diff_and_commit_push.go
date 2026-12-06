package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"commerce-platform/internal/domain/ops"
)

const (
	githubLocalRepositoryPathEnvironmentVariable = "OPS_GITHUB_LOCAL_REPOSITORY_PATH"
	githubLocalRepositoryDiffPreviewLimit        = 128 * 1024
	githubLocalRepositoryUntrackedFileLimit      = 16 * 1024
	githubLocalRepositoryCommandOutputLimit      = 8 * 1024 * 1024
)

var (
	ErrInvalidGitHubLocalRepositoryCommitMessage = errors.New("invalid local GitHub commit message")
	ErrGitHubLocalRepositoryPushUnavailable      = errors.New("local GitHub repository cannot be pushed")
)

type GitHubLocalRepositoryChangedFile struct {
	Path   string `json:"path"`
	Status string `json:"status"`
}

type GitHubLocalRepositoryDiffStatus struct {
	Available          bool                               `json:"available"`
	RepositoryMatches  bool                               `json:"repository_matches"`
	CurrentBranch      string                             `json:"current_branch"`
	TargetBranch       string                             `json:"target_branch"`
	ChangedFiles       []GitHubLocalRepositoryChangedFile `json:"changed_files"`
	DiffPreview        string                             `json:"diff_preview"`
	AheadCommits       int                                `json:"ahead_commits"`
	BehindCommits      int                                `json:"behind_commits"`
	CanPush            bool                               `json:"can_push"`
	PushDisabledReason string                             `json:"push_disabled_reason,omitempty"`
}

func (service *GitHubRepositoryBindingStatusService) GetLocalGitHubRepositoryDiff(
	ctx context.Context,
	bindingID uint,
) (*GitHubLocalRepositoryDiffStatus, error) {
	serviceLocalGitHubRepositoryPushLock.Lock()
	defer serviceLocalGitHubRepositoryPushLock.Unlock()
	return service.readLocalGitHubRepositoryDiff(ctx, bindingID)
}

func (service *GitHubRepositoryBindingStatusService) readLocalGitHubRepositoryDiff(
	ctx context.Context,
	bindingID uint,
) (*GitHubLocalRepositoryDiffStatus, error) {
	binding, err := service.findGitHubRepositoryBindingByID(bindingID)
	if err != nil {
		return nil, err
	}
	_, accessToken, err := service.readGitHubConnectorAndAccessToken(ctx, binding.ConnectorID)
	if err != nil {
		return nil, err
	}
	status := &GitHubLocalRepositoryDiffStatus{
		TargetBranch: strings.TrimSpace(binding.Branch),
		ChangedFiles: []GitHubLocalRepositoryChangedFile{},
	}
	if !isLocalGitHubRepositoryRuntime() {
		status.PushDisabledReason = "本地代码差异和推送仅在本地调试时显示。"
		return status, nil
	}
	root, err := findLocalGitHubRepositoryRoot()
	if err != nil {
		return status, nil
	}
	status.Available = true
	currentBranch, err := runGitHubLocalRepositoryCommand(ctx, root, "", "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		status.PushDisabledReason = "无法读取本地 Git 分支。"
		return status, nil
	}
	status.CurrentBranch = strings.TrimSpace(currentBranch)
	remoteName, matchesRepository, err := findGitHubRemoteForBoundRepository(ctx, root, binding.RepositoryFullName)
	if err != nil {
		status.PushDisabledReason = "无法读取本地 Git 远程仓库。"
		return status, nil
	}
	status.RepositoryMatches = matchesRepository
	if !matchesRepository {
		status.PushDisabledReason = "本地 Git 远程仓库与绑定的 GitHub 仓库不一致。"
	}
	if err := validateGitHubBranchName(ctx, root, binding.Branch); err != nil {
		status.PushDisabledReason = "绑定的 GitHub 分支名称无效。"
		return status, nil
	}
	remoteBranchFetched := false
	if matchesRepository && accessToken != "" {
		if err := fetchGitHubRepositoryBranch(ctx, root, remoteName, binding.RepositoryFullName, binding.Branch, accessToken); err != nil {
			status.PushDisabledReason = "GitHub 分支读取失败，请检查连接权限。"
		} else {
			remoteBranchFetched = true
		}
	}
	workingTreeReadable := status.readWorkingTreeChanges(ctx, root, remoteName, binding.Branch)
	commitDifferenceReadable := status.readGitHubBranchCommitDifference(ctx, root, remoteName, binding.Branch)
	if remoteBranchFetched && !commitDifferenceReadable {
		status.PushDisabledReason = "无法比较本地与 GitHub 分支。"
	}
	if status.CurrentBranch != binding.Branch {
		status.PushDisabledReason = "本地分支与绑定的 GitHub 分支不一致。"
	}
	localRuntime := isLocalGitHubRepositoryRuntime()
	if !localRuntime {
		status.PushDisabledReason = "本地代码推送仅在本地调试时可用。"
	}
	if accessToken == "" {
		status.PushDisabledReason = "GitHub 连接缺少可用令牌。"
	}
	if status.BehindCommits > 0 {
		status.PushDisabledReason = "本地分支落后于 GitHub，请先同步远程提交。"
	}
	if status.RepositoryMatches && status.CurrentBranch == binding.Branch &&
		localRuntime && accessToken != "" && remoteBranchFetched && workingTreeReadable && commitDifferenceReadable &&
		status.BehindCommits == 0 && (status.AheadCommits > 0 || len(status.ChangedFiles) > 0) {
		status.CanPush = true
		status.PushDisabledReason = ""
	}
	return status, nil
}

func (service *GitHubRepositoryBindingStatusService) CommitAndPushLocalGitHubRepositoryChanges(
	ctx context.Context,
	bindingID uint,
	commitMessage string,
) (*GitHubLocalRepositoryDiffStatus, error) {
	commitMessage = strings.TrimSpace(commitMessage)
	if utf8.RuneCountInString(commitMessage) > 500 || strings.ContainsRune(commitMessage, '\x00') {
		return nil, fmt.Errorf("%w: 提交说明不能超过 500 个字符", ErrInvalidGitHubLocalRepositoryCommitMessage)
	}
	serviceLocalGitHubRepositoryPushLock.Lock()
	defer serviceLocalGitHubRepositoryPushLock.Unlock()

	status, err := service.readLocalGitHubRepositoryDiff(ctx, bindingID)
	if err != nil {
		return nil, err
	}
	if !status.CanPush {
		if status.PushDisabledReason != "" {
			return nil, fmt.Errorf("%w: %s", ErrGitHubLocalRepositoryPushUnavailable, status.PushDisabledReason)
		}
		return nil, fmt.Errorf("%w: 当前没有可以推送的本地代码", ErrGitHubLocalRepositoryPushUnavailable)
	}
	if len(status.ChangedFiles) > 0 && commitMessage == "" {
		return nil, fmt.Errorf("%w: 请填写提交说明", ErrInvalidGitHubLocalRepositoryCommitMessage)
	}
	root, err := findLocalGitHubRepositoryRoot()
	if err != nil {
		return nil, err
	}
	if _, err := runGitHubLocalRepositoryCommand(ctx, root, "", "add", "--all"); err != nil {
		return nil, fmt.Errorf("暂存本地代码失败: %w", err)
	}
	stagedChanges, err := hasStagedGitHubLocalRepositoryChanges(ctx, root)
	if err != nil {
		return nil, err
	}
	if stagedChanges {
		if _, err := runGitHubLocalRepositoryCommand(ctx, root, "", "commit", "-m", commitMessage); err != nil {
			return nil, fmt.Errorf("创建本地提交失败: %w", err)
		}
	}
	binding, err := service.findGitHubRepositoryBindingByID(bindingID)
	if err != nil {
		return nil, err
	}
	connector, accessToken, err := service.readGitHubConnectorAndAccessToken(ctx, binding.ConnectorID)
	if err != nil {
		return nil, err
	}
	if !isLocalGitHubRepositoryRuntime() || connector.Provider != ops.ConnectorProviderGitHub || !connector.Enabled || accessToken == "" {
		return nil, fmt.Errorf("%w: 本地 GitHub 推送连接不可用", ErrGitHubLocalRepositoryPushUnavailable)
	}
	remoteURL := canonicalGitHubRepositoryURL(binding.RepositoryFullName)
	pushContext, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if output, err := runGitHubLocalRepositoryCommand(
		pushContext,
		root,
		accessToken,
		"push",
		"--porcelain",
		"--",
		remoteURL,
		"HEAD:refs/heads/"+binding.Branch,
	); err != nil {
		return nil, fmt.Errorf("推送到 GitHub 失败: %s", sanitizeGitHubLocalRepositoryOutput(output, accessToken))
	}
	return service.readLocalGitHubRepositoryDiff(ctx, bindingID)
}

var serviceLocalGitHubRepositoryPushLock sync.Mutex

func isLocalGitHubRepositoryRuntime() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SERVER_MODE"))) {
	case "debug", "dev", "development", "local":
		return true
	default:
		return false
	}
}

func findLocalGitHubRepositoryRoot() (string, error) {
	workingDirectory := strings.TrimSpace(os.Getenv(githubLocalRepositoryPathEnvironmentVariable))
	if workingDirectory == "" {
		currentDirectory, err := os.Getwd()
		if err != nil {
			return "", err
		}
		workingDirectory = currentDirectory
	}
	absoluteDirectory, err := filepath.Abs(workingDirectory)
	if err != nil {
		return "", err
	}
	output, err := runGitHubLocalRepositoryCommand(context.Background(), absoluteDirectory, "", "rev-parse", "--show-toplevel")
	if err != nil {
		return "", errors.New("当前运行目录没有可读取的本地 Git 仓库")
	}
	return filepath.Clean(strings.TrimSpace(output)), nil
}

func (service *GitHubRepositoryBindingStatusService) findGitHubRepositoryBindingByID(
	bindingID uint,
) (ops.GitHubRepositoryBinding, error) {
	if service == nil || service.bindingRepository == nil || service.connectorService == nil {
		return ops.GitHubRepositoryBinding{}, errors.New("GitHub 仓库绑定服务未配置")
	}
	if bindingID == 0 {
		return ops.GitHubRepositoryBinding{}, errors.New("GitHub 仓库绑定编号无效")
	}
	binding, err := service.bindingRepository.FindByID(bindingID)
	if err != nil {
		return ops.GitHubRepositoryBinding{}, err
	}
	return *binding, nil
}

func (service *GitHubRepositoryBindingStatusService) readGitHubConnectorAndAccessToken(
	ctx context.Context,
	connectorID uint,
) (ops.Connector, string, error) {
	if service == nil || service.connectorService == nil || service.connectorService.repo == nil {
		return ops.Connector{}, "", errors.New("GitHub 连接服务未配置")
	}
	connector, err := service.connectorService.repo.FindByID(connectorID)
	if err != nil {
		return ops.Connector{}, "", err
	}
	if connector.Provider != ops.ConnectorProviderGitHub || !connector.Enabled {
		return ops.Connector{}, "", errors.New("绑定的 GitHub 连接未启用")
	}
	credentials, err := service.connectorService.readCredentialsForRequest(ctx, *connector)
	if err != nil {
		return ops.Connector{}, "", err
	}
	accessToken := strings.TrimSpace(credentials["token"])
	if accessToken == "" {
		accessToken = strings.TrimSpace(credentials["access_token"])
	}
	return *connector, accessToken, nil
}

func (status *GitHubLocalRepositoryDiffStatus) readWorkingTreeChanges(
	ctx context.Context,
	root string,
	remoteName string,
	branch string,
) bool {
	output, err := runGitHubLocalRepositoryCommand(ctx, root, "", "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		status.PushDisabledReason = "无法读取本地代码差异。"
		return false
	}
	status.ChangedFiles = parseGitHubLocalRepositoryChangedFiles(output)
	baseline := "HEAD"
	if remoteName != "" {
		remoteBranch := "refs/remotes/" + remoteName + "/" + branch
		if _, err := runGitHubLocalRepositoryCommand(ctx, root, "", "rev-parse", "--verify", remoteBranch); err == nil {
			baseline = remoteBranch
		}
	}
	diff, err := runGitHubLocalRepositoryCommand(ctx, root, "", "diff", "--no-ext-diff", "--no-color", "--unified=3", baseline, "--")
	if err != nil {
		status.PushDisabledReason = "无法生成本地代码差异。"
		return false
	}
	status.DiffPreview = limitGitHubLocalRepositoryDiff(diff, githubLocalRepositoryDiffPreviewLimit)
	status.DiffPreview = appendUntrackedGitHubLocalRepositoryDiffs(root, status.ChangedFiles, status.DiffPreview)
	return true
}

func (status *GitHubLocalRepositoryDiffStatus) readGitHubBranchCommitDifference(
	ctx context.Context,
	root string,
	remoteName string,
	branch string,
) bool {
	if remoteName == "" {
		return false
	}
	remoteBranch := "refs/remotes/" + remoteName + "/" + branch
	output, err := runGitHubLocalRepositoryCommand(
		ctx,
		root,
		"",
		"rev-list",
		"--left-right",
		"--count",
		remoteBranch+"...HEAD",
	)
	if err != nil {
		return false
	}
	fields := strings.Fields(output)
	if len(fields) != 2 {
		return false
	}
	behindCommits, behindError := strconv.Atoi(fields[0])
	aheadCommits, aheadError := strconv.Atoi(fields[1])
	if behindError != nil || aheadError != nil {
		return false
	}
	status.BehindCommits = behindCommits
	status.AheadCommits = aheadCommits
	return true
}

func parseGitHubLocalRepositoryChangedFiles(output string) []GitHubLocalRepositoryChangedFile {
	entries := bytes.Split([]byte(output), []byte{0})
	files := make([]GitHubLocalRepositoryChangedFile, 0, len(entries))
	for index := 0; index < len(entries); index++ {
		entry := string(entries[index])
		if len(entry) < 3 {
			continue
		}
		status := entry[:2]
		path := entry[3:]
		if path != "" {
			files = append(files, GitHubLocalRepositoryChangedFile{Path: path, Status: status})
		}
		if strings.ContainsAny(status, "RC") && index+1 < len(entries) {
			index++
		}
	}
	return files
}

func appendUntrackedGitHubLocalRepositoryDiffs(
	root string,
	files []GitHubLocalRepositoryChangedFile,
	currentDiff string,
) string {
	var preview strings.Builder
	preview.WriteString(currentDiff)
	for _, file := range files {
		if file.Status != "??" || preview.Len() >= githubLocalRepositoryDiffPreviewLimit {
			continue
		}
		relativePath := filepath.FromSlash(file.Path)
		if filepath.IsAbs(relativePath) {
			continue
		}
		absolutePath := filepath.Clean(filepath.Join(root, relativePath))
		if !isGitHubLocalRepositoryPathInsideRoot(root, absolutePath) {
			continue
		}
		resolvedPath, err := filepath.EvalSymlinks(absolutePath)
		if err != nil || !isGitHubLocalRepositoryPathInsideRoot(root, resolvedPath) {
			continue
		}
		fileInformation, err := os.Stat(resolvedPath)
		if err != nil || !fileInformation.Mode().IsRegular() || fileInformation.Size() > githubLocalRepositoryUntrackedFileLimit {
			continue
		}
		content, err := os.ReadFile(resolvedPath)
		if err != nil || bytes.ContainsRune(content, '\x00') {
			continue
		}
		if preview.Len() > 0 {
			preview.WriteByte('\n')
		}
		lines := strings.Split(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n")
		if len(lines) > 0 && lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
		fmt.Fprintf(&preview, "--- /dev/null\n+++ b/%s\n@@ -0,0 +1,%d @@\n", file.Path, len(lines))
		for _, line := range lines {
			preview.WriteByte('+')
			preview.WriteString(line)
			preview.WriteByte('\n')
			if preview.Len() >= githubLocalRepositoryDiffPreviewLimit {
				break
			}
		}
	}
	return limitGitHubLocalRepositoryDiff(preview.String(), githubLocalRepositoryDiffPreviewLimit)
}

func findGitHubRemoteForBoundRepository(
	ctx context.Context,
	root string,
	repositoryFullName string,
) (string, bool, error) {
	output, err := runGitHubLocalRepositoryCommand(ctx, root, "", "remote")
	if err != nil {
		return "", false, err
	}
	for _, remoteName := range strings.Fields(output) {
		remoteURL, err := runGitHubLocalRepositoryCommand(ctx, root, "", "remote", "get-url", remoteName)
		if err != nil {
			continue
		}
		if strings.EqualFold(normalizeGitHubRepositoryNameFromRemoteURL(remoteURL), repositoryFullName) {
			return remoteName, true, nil
		}
	}
	return "", false, nil
}

func normalizeGitHubRepositoryNameFromRemoteURL(remoteURL string) string {
	remoteURL = strings.TrimSpace(remoteURL)
	var repositoryPath string
	if strings.HasPrefix(remoteURL, "git@github.com:") {
		repositoryPath = strings.TrimPrefix(remoteURL, "git@github.com:")
	} else if strings.HasPrefix(remoteURL, "ssh://git@github.com/") {
		repositoryPath = strings.TrimPrefix(remoteURL, "ssh://git@github.com/")
	} else {
		parsedURL, err := url.Parse(remoteURL)
		if err != nil || !strings.EqualFold(parsedURL.Hostname(), "github.com") {
			return ""
		}
		repositoryPath = strings.TrimPrefix(parsedURL.Path, "/")
	}
	repositoryPath = strings.TrimSuffix(repositoryPath, ".git")
	if _, _, valid := splitGitHubRepositoryFullName(repositoryPath); !valid {
		return ""
	}
	return repositoryPath
}

func canonicalGitHubRepositoryURL(repositoryFullName string) string {
	return "https://github.com/" + strings.TrimSpace(repositoryFullName) + ".git"
}

func validateGitHubBranchName(ctx context.Context, root string, branch string) error {
	_, err := runGitHubLocalRepositoryCommand(ctx, root, "", "check-ref-format", "--branch", branch)
	return err
}

func fetchGitHubRepositoryBranch(
	ctx context.Context,
	root string,
	remoteName string,
	repositoryFullName string,
	branch string,
	accessToken string,
) error {
	fetchContext, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	refspec := "+refs/heads/" + branch + ":refs/remotes/" + remoteName + "/" + branch
	_, err := runGitHubLocalRepositoryCommand(
		fetchContext,
		root,
		accessToken,
		"fetch",
		"--quiet",
		"--no-tags",
		canonicalGitHubRepositoryURL(repositoryFullName),
		refspec,
	)
	return err
}

func hasStagedGitHubLocalRepositoryChanges(ctx context.Context, root string) (bool, error) {
	command := exec.CommandContext(ctx, "git", "diff", "--cached", "--quiet")
	command.Dir = root
	command.Env = gitHubLocalRepositoryCommandEnvironment("")
	err := command.Run()
	if err == nil {
		return false, nil
	}
	var exitError *exec.ExitError
	if errors.As(err, &exitError) && exitError.ExitCode() == 1 {
		return true, nil
	}
	return false, fmt.Errorf("检查本地暂存区失败: %w", err)
}

func runGitHubLocalRepositoryCommand(
	ctx context.Context,
	root string,
	accessToken string,
	arguments ...string,
) (string, error) {
	// #nosec G204 -- Internal callers select the Git subcommand; validated refs and commit messages are passed as separate arguments without a shell.
	command := exec.CommandContext(ctx, "git", arguments...)
	command.Dir = root
	command.Env = gitHubLocalRepositoryCommandEnvironment(accessToken)
	output := &boundedGitHubLocalRepositoryCommandOutput{maximumBytes: githubLocalRepositoryCommandOutputLimit}
	command.Stdout = output
	command.Stderr = output
	err := command.Run()
	return output.String(), err
}

type boundedGitHubLocalRepositoryCommandOutput struct {
	mutex        sync.Mutex
	buffer       bytes.Buffer
	maximumBytes int
}

func (output *boundedGitHubLocalRepositoryCommandOutput) Write(value []byte) (int, error) {
	output.mutex.Lock()
	defer output.mutex.Unlock()
	inputLength := len(value)
	remainingBytes := output.maximumBytes - output.buffer.Len()
	if remainingBytes > 0 {
		if len(value) > remainingBytes {
			value = value[:remainingBytes]
		}
		_, _ = output.buffer.Write(value)
	}
	return inputLength, nil
}

func (output *boundedGitHubLocalRepositoryCommandOutput) String() string {
	output.mutex.Lock()
	defer output.mutex.Unlock()
	return output.buffer.String()
}

func gitHubLocalRepositoryCommandEnvironment(accessToken string) []string {
	environment := os.Environ()
	setEnvironmentValue := func(key string, value string) {
		prefix := strings.ToLower(key) + "="
		for index, existing := range environment {
			if strings.HasPrefix(strings.ToLower(existing), prefix) {
				environment[index] = key + "=" + value
				return
			}
		}
		environment = append(environment, key+"="+value)
	}
	setEnvironmentValue("GIT_TERMINAL_PROMPT", "0")
	setEnvironmentValue("GCM_INTERACTIVE", "never")
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return environment
	}
	configurationCount := 0
	for _, value := range environment {
		if strings.HasPrefix(strings.ToLower(value), "git_config_count=") {
			configurationCount, _ = strconv.Atoi(strings.TrimSpace(strings.SplitN(value, "=", 2)[1]))
			break
		}
	}
	encodedAuthorization := base64.StdEncoding.EncodeToString([]byte("x-access-token:" + accessToken))
	setEnvironmentValue("GIT_CONFIG_KEY_"+strconv.Itoa(configurationCount), "http.https://github.com/.extraheader")
	setEnvironmentValue("GIT_CONFIG_VALUE_"+strconv.Itoa(configurationCount), "AUTHORIZATION: basic "+encodedAuthorization)
	setEnvironmentValue("GIT_CONFIG_COUNT", strconv.Itoa(configurationCount+1))
	return environment
}

func sanitizeGitHubLocalRepositoryOutput(output string, accessToken string) string {
	output = strings.TrimSpace(output)
	if output == "" {
		return "Git 命令执行失败。"
	}
	if accessToken != "" {
		output = strings.ReplaceAll(output, accessToken, "[已隐藏令牌]")
		encodedAuthorization := base64.StdEncoding.EncodeToString([]byte("x-access-token:" + accessToken))
		output = strings.ReplaceAll(output, encodedAuthorization, "[已隐藏令牌]")
	}
	return output
}

func isGitHubLocalRepositoryPathInsideRoot(root string, path string) bool {
	relativePath, err := filepath.Rel(root, path)
	return err == nil && relativePath != ".." && !strings.HasPrefix(relativePath, ".."+string(filepath.Separator))
}

func limitGitHubLocalRepositoryDiff(diff string, maximumBytes int) string {
	if len(diff) <= maximumBytes {
		return diff
	}
	return diff[:maximumBytes] + "\n\n差异预览已截断。"
}
