package urlmanagement

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	seodomain "commerce-platform/internal/domain/seo"
	"commerce-platform/internal/pkg/locales"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	storefrontRouteCatalogMCPCheckToolName             = "check_storefront_route_catalog"
	storefrontRouteCatalogMCPCheckToolMaximumWait      = 45 * time.Second
	storefrontRouteCatalogMCPCheckToolDefaultWait      = 15 * time.Second
	storefrontRouteCatalogMCPCheckToolPollInterval     = time.Second
	storefrontRouteCatalogMCPCheckToolIssueResultLimit = 100
	storefrontRouteCatalogMCPCheckToolBatchSize        = 200
)

type storefrontRouteCatalogMCPCheckToolInput struct {
	Locale      string `json:"locale" jsonschema:"Storefront language code, such as en or zh_cn"`
	TaskID      string `json:"task_id,omitempty" jsonschema:"Existing task ID returned by this tool. Leave empty to synchronize routes and start a full check for the selected language"`
	WaitSeconds int    `json:"wait_seconds,omitempty" jsonschema:"Maximum seconds to wait for progress during this call, from 1 to 45. Use a short wait when starting a task and repeat with task_id until complete"`
}

type storefrontRouteCatalogMCPCheckToolRouteIssue struct {
	RouteID        uint       `json:"route_id"`
	RouteKey       string     `json:"route_key"`
	Path           string     `json:"path"`
	Locale         string     `json:"locale"`
	SourceType     string     `json:"source_type"`
	SourceKey      string     `json:"source_key,omitempty"`
	Title          string     `json:"title,omitempty"`
	EntryStatus    string     `json:"entry_status"`
	CheckStatus    string     `json:"check_status"`
	HTTPStatus     int        `json:"http_status"`
	FinalURL       string     `json:"final_url,omitempty"`
	CanonicalPath  string     `json:"canonical_path,omitempty"`
	CanonicalURL   string     `json:"canonical_url,omitempty"`
	ResponseMS     int        `json:"response_ms"`
	LastCheckedAt  *time.Time `json:"last_checked_at,omitempty"`
	LastCheckError string     `json:"last_check_error,omitempty"`
}

type storefrontRouteCatalogMCPCheckToolOutput struct {
	Status                  string                                         `json:"status"`
	TaskID                  string                                         `json:"task_id"`
	Locale                  string                                         `json:"locale"`
	StartedAt               time.Time                                      `json:"started_at"`
	UpdatedAt               time.Time                                      `json:"updated_at"`
	EndedAt                 *time.Time                                     `json:"ended_at,omitempty"`
	Checked                 int                                            `json:"checked"`
	Eligible                int                                            `json:"eligible"`
	Remaining               int                                            `json:"remaining"`
	BatchSize               int                                            `json:"batch_size"`
	Summary                 service.StorefrontRouteCatalogCheckSummary     `json:"summary"`
	TaskError               string                                         `json:"task_error,omitempty"`
	Complete                bool                                           `json:"complete"`
	ResultsVerified         bool                                           `json:"results_verified"`
	VerificationTime        *time.Time                                     `json:"verification_time,omitempty"`
	VerificationError       string                                         `json:"verification_error,omitempty"`
	SyncSummary             *service.StorefrontRouteCatalogSyncSummary     `json:"sync_summary,omitempty"`
	Stats                   *seodomain.StorefrontRouteCatalogStats         `json:"stats,omitempty"`
	AbnormalRouteCount      int                                            `json:"abnormal_route_count"`
	AbnormalRoutes          []storefrontRouteCatalogMCPCheckToolRouteIssue `json:"abnormal_routes"`
	AbnormalRoutesTruncated bool                                           `json:"abnormal_routes_truncated"`
	NextStep                string                                         `json:"next_step"`
}

func NewStorefrontRouteCatalogMCPHTTPHandler(
	catalog *service.StorefrontRouteCatalogService,
) http.Handler {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "storefront-route-catalog-tools",
		Version: "1.0.0",
	}, nil)

	toolHandler := &storefrontRouteCatalogMCPCheckToolHandler{catalog: catalog}
	mcp.AddTool[storefrontRouteCatalogMCPCheckToolInput, storefrontRouteCatalogMCPCheckToolOutput](
		server,
		&mcp.Tool{
			Name: storefrontRouteCatalogMCPCheckToolName,
			Description: "Synchronize the current storefront route manifest, check every checkable route in one language, " +
				"wait for or resume the task, then verify that saved results are readable from the route catalog. " +
				"Repeat this tool with task_id while status is queued or running.",
		},
		toolHandler.checkStorefrontRouteCatalog,
	)

	return mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
	)
}

type storefrontRouteCatalogMCPCheckToolHandler struct {
	catalog *service.StorefrontRouteCatalogService
}

func (h *storefrontRouteCatalogMCPCheckToolHandler) checkStorefrontRouteCatalog(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input storefrontRouteCatalogMCPCheckToolInput,
) (*mcp.CallToolResult, storefrontRouteCatalogMCPCheckToolOutput, error) {
	if h == nil || h.catalog == nil {
		return nil, storefrontRouteCatalogMCPCheckToolOutput{}, errors.New("URL 路由台账服务不可用")
	}

	locale := locales.ResolveSupported(input.Locale)
	if locale == "" {
		return nil, storefrontRouteCatalogMCPCheckToolOutput{}, fmt.Errorf("不支持语言 %q，请使用后台语言列表中的代码", input.Locale)
	}

	waitDuration := storefrontRouteCatalogMCPCheckToolWaitDuration(input.WaitSeconds)
	taskID := strings.TrimSpace(input.TaskID)
	if len(taskID) > 128 {
		return nil, storefrontRouteCatalogMCPCheckToolOutput{}, errors.New("任务 ID 长度无效")
	}
	var task service.StorefrontRouteCatalogCheckTask
	var syncSummary *service.StorefrontRouteCatalogSyncSummary
	var err error

	if taskID == "" {
		var existingTask bool
		task, existingTask = h.catalog.GetActiveFullLocaleStorefrontRouteCatalogCheckTask(locale)
		if !existingTask {
			summary, err := h.catalog.Sync(ctx)
			if err != nil {
				if !errors.Is(err, service.ErrStorefrontRouteCatalogOperationInProgress) {
					return nil, storefrontRouteCatalogMCPCheckToolOutput{}, fmt.Errorf("同步最新路由清单失败: %w", err)
				}
				task, existingTask = h.catalog.GetActiveFullLocaleStorefrontRouteCatalogCheckTask(locale)
				if !existingTask {
					return nil, storefrontRouteCatalogMCPCheckToolOutput{}, err
				}
			} else {
				syncSummary = &summary
			}
		}

		if !existingTask {
			task, err = h.catalog.StartCheck(repository.StorefrontRouteCatalogListFilter{
				Locale:       locale,
				ExcludeAlias: false,
			}, storefrontRouteCatalogMCPCheckToolBatchSize)
			if err != nil {
				if !errors.Is(err, service.ErrStorefrontRouteCatalogOperationInProgress) {
					return nil, storefrontRouteCatalogMCPCheckToolOutput{}, fmt.Errorf("启动路由检查失败: %w", err)
				}
				task, existingTask = h.catalog.GetActiveFullLocaleStorefrontRouteCatalogCheckTask(locale)
				if !existingTask {
					return nil, storefrontRouteCatalogMCPCheckToolOutput{}, err
				}
			}
		}
	} else {
		var err error
		task, err = h.catalog.GetCheckTask(taskID)
		if err != nil {
			return nil, storefrontRouteCatalogMCPCheckToolOutput{}, fmt.Errorf("无法续查任务 %q: %w", taskID, err)
		}
		if task.Locale != locale {
			return nil, storefrontRouteCatalogMCPCheckToolOutput{}, fmt.Errorf(
				"任务 %q 属于语言 %q，请使用该语言继续续查",
				taskID,
				task.Locale,
			)
		}
	}

	return nil, h.waitForStorefrontRouteCatalogMCPCheckTask(ctx, task, syncSummary, waitDuration), nil
}

func storefrontRouteCatalogMCPCheckToolWaitDuration(waitSeconds int) time.Duration {
	if waitSeconds < 1 {
		return storefrontRouteCatalogMCPCheckToolDefaultWait
	}
	if waitSeconds > int(storefrontRouteCatalogMCPCheckToolMaximumWait/time.Second) {
		return storefrontRouteCatalogMCPCheckToolMaximumWait
	}
	return time.Duration(waitSeconds) * time.Second
}

func (h *storefrontRouteCatalogMCPCheckToolHandler) waitForStorefrontRouteCatalogMCPCheckTask(
	ctx context.Context,
	task service.StorefrontRouteCatalogCheckTask,
	syncSummary *service.StorefrontRouteCatalogSyncSummary,
	waitDuration time.Duration,
) storefrontRouteCatalogMCPCheckToolOutput {
	deadline := time.NewTimer(waitDuration)
	defer deadline.Stop()
	poll := time.NewTicker(storefrontRouteCatalogMCPCheckToolPollInterval)
	defer poll.Stop()

	for {
		currentTask, err := h.catalog.GetCheckTask(task.ID)
		if err != nil {
			return storefrontRouteCatalogMCPCheckToolOutput{
				Status:            "unavailable",
				TaskID:            task.ID,
				Locale:            task.Locale,
				VerificationError: err.Error(),
				NextStep:          "任务进度已不可读取。确认后台服务是否重启后，使用相同语言重新启动检查。",
			}
		}

		output := storefrontRouteCatalogMCPCheckToolOutputFromTask(currentTask)
		output.SyncSummary = syncSummary
		if currentTask.Status == service.StorefrontRouteCatalogCheckTaskCompleted {
			if currentTask.Checked == currentTask.Eligible && currentTask.Remaining == 0 {
				h.verifyStorefrontRouteCatalogMCPCheckResults(&output)
				return output
			}
			output.NextStep = "任务已结束，但检查数量未覆盖全部可检查路径。根据 checked、eligible 和 remaining 继续诊断，不能将本次任务报告为完整检查。"
			return output
		}
		if currentTask.Status == service.StorefrontRouteCatalogCheckTaskFailed {
			output.NextStep = "检查任务失败。修复 task_error 指出的阻塞后，再用同一 MCP 工具为该语言启动新的完整检查。已保存的逐条结果仍可在后台读取。"
			return output
		}

		select {
		case <-ctx.Done():
			output.NextStep = storefrontRouteCatalogMCPCheckToolContinueInstruction(currentTask)
			return output
		case <-deadline.C:
			output.NextStep = storefrontRouteCatalogMCPCheckToolContinueInstruction(currentTask)
			return output
		case <-poll.C:
		}
	}
}

func storefrontRouteCatalogMCPCheckToolOutputFromTask(
	task service.StorefrontRouteCatalogCheckTask,
) storefrontRouteCatalogMCPCheckToolOutput {
	return storefrontRouteCatalogMCPCheckToolOutput{
		Status:    task.Status,
		TaskID:    task.ID,
		Locale:    task.Locale,
		StartedAt: task.StartedAt,
		UpdatedAt: task.UpdatedAt,
		EndedAt:   task.EndedAt,
		Checked:   task.Checked,
		Eligible:  task.Eligible,
		Remaining: task.Remaining,
		BatchSize: task.BatchSize,
		Summary:   task.Summary,
		TaskError: task.Error,
	}
}

func storefrontRouteCatalogMCPCheckToolContinueInstruction(
	task service.StorefrontRouteCatalogCheckTask,
) string {
	return fmt.Sprintf(
		"任务仍在运行。继续调用 %s，传入 locale=%q、task_id=%q，并设置 wait_seconds=30。重复续查直到 status 为 completed 或 failed。",
		storefrontRouteCatalogMCPCheckToolName,
		task.Locale,
		task.ID,
	)
}

func (h *storefrontRouteCatalogMCPCheckToolHandler) verifyStorefrontRouteCatalogMCPCheckResults(
	output *storefrontRouteCatalogMCPCheckToolOutput,
) {
	stats, err := h.catalog.StatsForLocale(output.Locale)
	if err != nil {
		output.VerificationError = fmt.Sprintf("读取路由台账统计失败: %v", err)
		output.NextStep = "任务检查已完成，台账统计读取失败。重试读取后台 URL 统计并确认已保存结果。"
		return
	}
	output.Stats = &stats

	verifiedRouteCount, err := h.countAndVerifyStorefrontRouteCatalogCheckRows(*output)
	if err != nil {
		output.VerificationError = fmt.Sprintf("核对逐条检查记录失败: %v", err)
		output.NextStep = "检查任务已完成，但逐条检查结果核对失败。不要报告结果已完整回写，先根据 verification_error 继续排查。"
		return
	}
	if verifiedRouteCount != output.Eligible {
		output.VerificationError = fmt.Sprintf(
			"完成任务的逐条检查记录数量为 %d，任务报告可检查数量为 %d",
			verifiedRouteCount,
			output.Eligible,
		)
		output.NextStep = "检查任务已完成，但可检查路由与最近检查记录数量不一致。不要报告结果已完整回写，先调查范围变化。"
		return
	}

	needsAttention := true
	issues, totalIssues, err := h.catalog.List(repository.StorefrontRouteCatalogListFilter{
		Locale:         output.Locale,
		NeedsAttention: &needsAttention,
		Page:           1,
		PageSize:       storefrontRouteCatalogMCPCheckToolIssueResultLimit,
	})
	if err != nil {
		output.VerificationError = fmt.Sprintf("读取异常路由明细失败: %v", err)
		output.NextStep = "任务检查已完成，异常路由明细读取失败。重试读取路由台账并核对统计。"
		return
	}

	output.AbnormalRouteCount = int(totalIssues)
	output.AbnormalRoutesTruncated = totalIssues > int64(len(issues))
	output.AbnormalRoutes = make([]storefrontRouteCatalogMCPCheckToolRouteIssue, 0, len(issues))
	for _, issue := range issues {
		output.AbnormalRoutes = append(output.AbnormalRoutes, storefrontRouteCatalogMCPCheckToolRouteIssue{
			RouteID:        issue.ID,
			RouteKey:       issue.RouteKey,
			Path:           issue.Path,
			Locale:         issue.Locale,
			SourceType:     issue.SourceType,
			SourceKey:      issue.SourceKey,
			Title:          issue.Title,
			EntryStatus:    issue.EntryStatus,
			CheckStatus:    issue.LastCheckStatus,
			HTTPStatus:     issue.LastHTTPStatus,
			FinalURL:       issue.LastFinalURL,
			CanonicalPath:  issue.CanonicalPath,
			CanonicalURL:   issue.LastCanonicalURL,
			ResponseMS:     issue.LastResponseMS,
			LastCheckedAt:  issue.LastCheckedAt,
			LastCheckError: truncateStorefrontRouteCatalogMCPCheckToolError(issue.LastCheckError),
		})
	}

	verifiedAt := time.Now().UTC()
	output.VerificationTime = &verifiedAt
	output.ResultsVerified = true
	output.Complete = output.Status == service.StorefrontRouteCatalogCheckTaskCompleted &&
		output.Checked == output.Eligible && output.Remaining == 0
	if output.Complete {
		output.NextStep = "检查任务已完整结束，逐条结果已保存，统计和异常路由明细已从台账读取。向用户报告 checked/eligible、分类汇总和 abnormal_routes。"
	}
}

func truncateStorefrontRouteCatalogMCPCheckToolError(value string) string {
	const maximumErrorLength = 400
	characters := []rune(value)
	if len(characters) <= maximumErrorLength {
		return value
	}
	return string(characters[:maximumErrorLength]) + "…"
}

func (h *storefrontRouteCatalogMCPCheckToolHandler) countAndVerifyStorefrontRouteCatalogCheckRows(
	output storefrontRouteCatalogMCPCheckToolOutput,
) (int, error) {
	const verificationPageSize = 200
	verifiedRouteCount := 0
	filter := repository.StorefrontRouteCatalogListFilter{
		Locale:        output.Locale,
		PageSize:      verificationPageSize,
		CheckableOnly: true,
	}

	for page := 1; ; page++ {
		filter.Page = page
		entries, total, err := h.catalog.List(filter)
		if err != nil {
			return verifiedRouteCount, err
		}
		if total != int64(output.Eligible) {
			return verifiedRouteCount, fmt.Errorf(
				"current checkable route count %d differs from task eligible count %d",
				total,
				output.Eligible,
			)
		}

		for _, entry := range entries {
			if entry.LastCheckedAt == nil || entry.LastCheckedAt.Before(output.StartedAt) {
				return verifiedRouteCount, fmt.Errorf("route %q has no saved check result from this task", entry.Path)
			}
			verifiedRouteCount++
		}

		if len(entries) == 0 || int64(page*verificationPageSize) >= total {
			return verifiedRouteCount, nil
		}
	}
}
