package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"project-board_zzl/domain/export/entity"
	"project-board_zzl/domain/export/repository"
)

type ExportDomainService struct {
	exportRepo *repository.ExportRepository
}

func NewExportDomainService(exportRepo *repository.ExportRepository) *ExportDomainService {
	return &ExportDomainService{exportRepo: exportRepo}
}

func (s *ExportDomainService) CreateExportTask(boardID, userID int64, config *entity.ExportConfig) (*entity.ExportTask, error) {
	if config == nil {
		config = entity.DefaultExportConfig()
	}

	task := &entity.ExportTask{
		BoardID: boardID,
		UserID:  userID,
		Format:  config.Format,
		Status:  "pending",
	}

	id, err := s.exportRepo.Save(task)
	if err != nil {
		return nil, err
	}
	task.ID = id
	return task, nil
}

func (s *ExportDomainService) ExecuteExport(task *entity.ExportTask, boardData map[string]interface{}) error {
	task.MarkRunning()
	s.exportRepo.Update(task)

	switch task.Format {
	case "json":
		filePath, err := s.exportAsJSON(task, boardData)
		if err != nil {
			task.MarkFailed(err.Error())
			s.exportRepo.Update(task)
			return err
		}
		task.MarkCompleted(filePath)
	case "csv":
		filePath, err := s.exportAsCSV(task, boardData)
		if err != nil {
			task.MarkFailed(err.Error())
			s.exportRepo.Update(task)
			return err
		}
		task.MarkCompleted(filePath)
	default:
		err := fmt.Errorf("不支持的导出格式: %s", task.Format)
		task.MarkFailed(err.Error())
		s.exportRepo.Update(task)
		return err
	}

	return s.exportRepo.Update(task)
}

func (s *ExportDomainService) exportAsJSON(task *entity.ExportTask, data map[string]interface{}) (string, error) {
	if err := os.MkdirAll("data/exports", 0755); err != nil {
		return "", err
	}

	filename := fmt.Sprintf("board_%d_%d.json", task.BoardID, time.Now().Unix())
	filePath := filepath.Join("data", "exports", filename)

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(filePath, jsonData, 0644); err != nil {
		return "", err
	}

	return filePath, nil
}

func (s *ExportDomainService) exportAsCSV(task *entity.ExportTask, data map[string]interface{}) (string, error) {
	if err := os.MkdirAll("data/exports", 0755); err != nil {
		return "", err
	}

	filename := fmt.Sprintf("board_%d_%d.csv", task.BoardID, time.Now().Unix())
	filePath := filepath.Join("data", "exports", filename)

	cards, ok := data["cards"].([]map[string]interface{})
	if !ok {
		return "", fmt.Errorf("无效的卡片数据")
	}

	csvContent := "ID,标题,描述,状态,优先级,负责人ID,创建时间\n"
	for _, card := range cards {
		csvContent += fmt.Sprintf("%v,%v,%v,%v,%v,%v,%v\n",
			card["id"], card["title"], card["description"],
			card["status"], card["priority"], card["assignee_id"], card["created_at"])
	}

	if err := os.WriteFile(filePath, []byte(csvContent), 0644); err != nil {
		return "", err
	}

	return filePath, nil
}

func (s *ExportDomainService) GetExportTask(id int64) (*entity.ExportTask, error) {
	return s.exportRepo.FindByID(id)
}

func (s *ExportDomainService) ListUserExports(userID int64, page, pageSize int) ([]*entity.ExportTask, int64, error) {
	return s.exportRepo.FindByUserID(userID, page, pageSize)
}

func (s *ExportDomainService) DeleteExport(id int64) error {
	task, err := s.exportRepo.FindByID(id)
	if err != nil {
		return err
	}
	if task == nil {
		return fmt.Errorf("导出任务不存在")
	}
	if task.FilePath != "" {
		os.Remove(task.FilePath)
	}
	return s.exportRepo.Delete(id)
}
