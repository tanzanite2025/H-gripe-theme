package localbackup

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"time"

	"commerce-platform/internal/pkg/maintenancegate"
)

// Persist the original task JSON and identities without changing field order or timestamps.
type Task struct {
	ConfigurationModuleSiteContentRestore        *BusinessModuleTransactionalRestoreProgress            `json:"configuration_site_content_restore,omitempty"`
	MediaModuleRestore                           *BusinessModuleTransactionalRestoreProgress            `json:"media_module_restore,omitempty"`
	CustomerProfileModuleRestore                 *BusinessModuleTransactionalRestoreProgress            `json:"customer_profile_module_restore,omitempty"`
	ID                                           string                                                 `json:"id"`
	Kind                                         string                                                 `json:"kind"`
	Actor                                        string                                                 `json:"actor"`
	State                                        string                                                 `json:"state"`
	Phase                                        string                                                 `json:"phase"`
	Error                                        string                                                 `json:"error,omitempty"`
	CreatedAt                                    time.Time                                              `json:"created_at"`
	UpdatedAt                                    time.Time                                              `json:"updated_at"`
	ExpiresAt                                    time.Time                                              `json:"expires_at"`
	Size                                         int64                                                  `json:"size"`
	UploadedBytes                                int64                                                  `json:"uploaded_bytes"`
	CiphertextSHA256                             string                                                 `json:"ciphertext_sha256,omitempty"`
	DownloadRequests                             int                                                    `json:"download_requests"`
	WorkCopyExpired                              bool                                                   `json:"work_copy_expired"`
	Manifest                                     *Manifest                                              `json:"manifest,omitempty"`
	SelectedBackupModules                        []string                                               `json:"selected_backup_modules,omitempty"`
	SelectedModuleRestorePreview                 *SelectedBusinessModuleIsolatedRestorePreview          `json:"selected_module_restore_preview,omitempty"`
	OrderModuleRestore                           *OrderModuleTransactionalHistoryRestoreProgress        `json:"order_module_restore,omitempty"`
	CustomerServiceModuleRestore                 *BusinessModuleTransactionalRestoreProgress            `json:"customer_service_module_restore,omitempty"`
	SelectedCustomerServiceRestoreChoice         *SelectedCustomerServiceModuleSavedRestoreChoice       `json:"selected_customer_service_restore_choice,omitempty"`
	SelectedCustomerServiceCandidateRehearsal    *SelectedBusinessModuleIsolatedRestorePreview          `json:"selected_customer_service_candidate_rehearsal,omitempty"`
	SelectedModuleDisposableStage                *SelectedBusinessModuleDisposableStageIdentity         `json:"selected_module_disposable_stage,omitempty"`
	PreviewTargetFingerprint                     string                                                 `json:"preview_target_fingerprint,omitempty"`
	PreviewTargetTables                          map[string]int64                                       `json:"preview_target_tables,omitempty"`
	StageDatabase                                string                                                 `json:"stage_database,omitempty"`
	StageFingerprint                             string                                                 `json:"stage_fingerprint,omitempty"`
	Journal                                      *RecoveryJournal                                       `json:"recovery_journal,omitempty"`
	Reconciliation                               *ReconciliationEvidence                                `json:"reconciliation,omitempty"`
	ExternalProjectionReconciliationContract     *ExternalProjectionReconciliationContract              `json:"external_projection_reconciliation_contract,omitempty"`
	ReconciliationConnectionsEnabled             bool                                                   `json:"reconciliation_connections_enabled"`
	ProductCatalogRecovery                       *ProductCatalogIsolatedRecoveryResult                  `json:"product_catalog_recovery,omitempty"`
	ProductCatalogPreviewBinding                 *productCatalogRecoveryPreviewBinding                  `json:"product_catalog_preview_binding,omitempty"`
	ProductViewStoppedDrain                      *ProductViewStoppedDrainAndCandidateRebuildProgress    `json:"product_view_stopped_drain,omitempty"`
	ProductCatalogStoppedHandoffPreparation      *ProductCatalogStoppedHandoffPreparationJournal        `json:"product_catalog_stopped_handoff_preparation,omitempty"`
	ProductCatalogStoppedDetailCacheInvalidation *ProductCatalogStoppedDetailCacheInvalidationProgress  `json:"product_catalog_stopped_detail_cache_invalidation,omitempty"`
	ProductCatalogStoppedProjectionEvidence      *ProductCatalogStoppedProjectionOperatorEvidenceRecord `json:"product_catalog_stopped_projection_evidence,omitempty"`
}

func (manager *Manager) taskDirectory(id string) (string, error) {
	if !safeTaskID.MatchString(id) {
		return "", errors.New("invalid task identity")
	}
	return filepath.Join(manager.Configuration.Workspace, id), nil
}

func (manager *Manager) taskPackagePath(id string) (string, error) {
	directory, err := manager.taskDirectory(id)
	return filepath.Join(directory, "application-backup.age"), err
}

func (manager *Manager) GetTask(id string) (*Task, error) {
	manager.stateMutex.Lock()
	defer manager.stateMutex.Unlock()
	directory, err := manager.taskDirectory(id)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(directory, "task.json")) // #nosec G304 -- The path is a fixed record under the configured private maintenance root or validated task directory.
	if err != nil {
		return nil, err
	}
	var task Task
	if err := decodeStrictJSON(data, &task); err != nil {
		return nil, err
	}
	if task.ID != id {
		return nil, errors.New("task identity mismatch")
	}
	return &task, nil
}

func (manager *Manager) ListTasks() ([]*Task, error) {
	entries, err := os.ReadDir(manager.Configuration.Workspace)
	if err != nil {
		return nil, err
	}
	tasks := make([]*Task, 0)
	for _, entry := range entries {
		if !entry.IsDir() || !safeTaskID.MatchString(entry.Name()) {
			continue
		}
		taskDirectoryPath := filepath.Join(manager.Configuration.Workspace, entry.Name())
		task, err := manager.GetTask(entry.Name())
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				if _, statErr := os.Stat(taskDirectoryPath); errors.Is(statErr, os.ErrNotExist) {
					continue
				}
			}
			return nil, err
		}
		tasks = append(tasks, task)
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].CreatedAt.After(tasks[j].CreatedAt) })
	return tasks, nil
}

// DeleteBackupTaskRecord removes a completed or otherwise disposable task record and its private package files.
// Recovery journals, staged databases, and active work copies are intentionally retained for recovery safety.
func (manager *Manager) DeleteBackupTaskRecord(id string) error {
	if !manager.operationMutex.TryLock() {
		return errors.New("another backup or restore operation is running")
	}
	defer manager.operationMutex.Unlock()

	task, err := manager.GetTask(id)
	if err != nil {
		return err
	}
	if err := manager.validateBackupTaskRecordDeletion(task); err != nil {
		return err
	}
	directory, err := manager.taskDirectory(id)
	if err != nil {
		return err
	}
	manager.stateMutex.Lock()
	defer manager.stateMutex.Unlock()
	info, err := os.Lstat(directory)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("task record directory is invalid")
	}
	if err := os.RemoveAll(directory); err != nil {
		return err
	}
	return syncDirectory(manager.Configuration.Workspace)
}

func (manager *Manager) validateBackupTaskRecordDeletion(task *Task) error {
	if task == nil {
		return errors.New("备份记录不存在")
	}
	fenced, err := maintenancegate.IsApplicationFenced(manager.Configuration.MaintenanceDirectory)
	if err != nil {
		return errors.New("无法确认商城维护隔离状态，暂不能删除记录")
	}
	if fenced {
		return errors.New("商城仍处于维护隔离，完成或解除当前恢复任务后再删除记录")
	}
	if task.Journal != nil || task.Reconciliation != nil || task.StageDatabase != "" || task.SelectedModuleDisposableStage != nil || task.ProductCatalogPreviewBinding != nil {
		return errors.New("该记录仍包含恢复工作副本或回退材料，暂不能删除")
	}
	if taskHasUnresolvedProductCatalogStoppedHandoffPreparation(task) || task.ProductViewStoppedDrain != nil && task.ProductViewStoppedDrain.Phase != "candidate_rebuilt" || taskHasUnresolvedTransactionalBusinessModuleRestore(task) {
		return errors.New("该记录仍包含恢复工作副本或回退材料，暂不能删除")
	}
	if err := manager.requireCustomerServicePersistentCandidateDiscarded(task.ID); err != nil {
		return errors.New("客服恢复候选仍需先完成安全清理，暂不能删除记录")
	}
	switch task.State {
	case "ready_to_download", "generated_with_gaps", "uploaded", "failed", "interrupted", "expired", "module_package_integrity_verified", "module_isolated_restore_verified", "module_restore_conflicts_found", "module_chat_candidate_rehearsal_verified", "completed":
		return nil
	default:
		return errors.New("该记录仍在执行或等待恢复处理，暂不能删除")
	}
}

func (manager *Manager) saveTask(task *Task) error {
	manager.stateMutex.Lock()
	defer manager.stateMutex.Unlock()
	directory, err := manager.taskDirectory(task.ID)
	if err != nil {
		return err
	}
	task.UpdatedAt = time.Now().UTC()
	return writeDurableJSON(filepath.Join(directory, "task.json"), task)
}

func (manager *Manager) createTask(kind, actor string) (*Task, error) {
	task := &Task{ID: newTaskID(), Kind: kind, Actor: actor, State: "queued", Phase: "created", CreatedAt: time.Now().UTC()}
	task.ExpiresAt = task.CreatedAt.Add(time.Duration(manager.Configuration.WorkCopyLifetimeHours) * time.Hour)
	directory, _ := manager.taskDirectory(task.ID)
	if err := os.Mkdir(directory, 0700); err != nil {
		return nil, err
	}
	return task, manager.saveTask(task)
}
