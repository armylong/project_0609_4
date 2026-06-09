package persistence

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log"

	_ "modernc.org/sqlite"

	"project-board_zzl/infrastructure/config"
)

func InitDB(cfg *config.Config) (*sql.DB, error) {
	db, err := sql.Open(cfg.Database.Driver, cfg.Database.DSN)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	log.Println("数据库连接成功")
	return db, nil
}

func RunMigrations(db *sql.DB) error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username VARCHAR(64) NOT NULL UNIQUE,
			password VARCHAR(256) NOT NULL,
			nickname VARCHAR(64) NOT NULL DEFAULT '',
			avatar VARCHAR(512) NOT NULL DEFAULT '',
			email VARCHAR(128) NOT NULL DEFAULT '',
			role VARCHAR(32) NOT NULL DEFAULT 'user',
			status INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS boards (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			name VARCHAR(128) NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			cover VARCHAR(512) NOT NULL DEFAULT '',
			visibility VARCHAR(16) NOT NULL DEFAULT 'private',
			status INTEGER NOT NULL DEFAULT 1,
			position INTEGER NOT NULL DEFAULT 0,
			star_count INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS board_members (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			board_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			role VARCHAR(32) NOT NULL DEFAULT 'member',
			joined_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(board_id, user_id),
			FOREIGN KEY (board_id) REFERENCES boards(id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS board_labels (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			board_id INTEGER NOT NULL,
			name VARCHAR(64) NOT NULL,
			color VARCHAR(16) NOT NULL DEFAULT '#666666',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (board_id) REFERENCES boards(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS columns (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			board_id INTEGER NOT NULL,
			name VARCHAR(128) NOT NULL,
			position INTEGER NOT NULL DEFAULT 0,
			wip_limit INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (board_id) REFERENCES boards(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS cards (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			board_id INTEGER NOT NULL,
			column_id INTEGER NOT NULL,
			title VARCHAR(256) NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			assignee_id INTEGER NOT NULL DEFAULT 0,
			creator_id INTEGER NOT NULL,
			priority INTEGER NOT NULL DEFAULT 0,
			position INTEGER NOT NULL DEFAULT 0,
			due_date DATETIME,
			start_date DATETIME,
			estimated_hours REAL NOT NULL DEFAULT 0,
			spent_hours REAL NOT NULL DEFAULT 0,
			card_type VARCHAR(16) NOT NULL DEFAULT 'task',
			status VARCHAR(16) NOT NULL DEFAULT 'open',
			completed_at DATETIME,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (board_id) REFERENCES boards(id) ON DELETE CASCADE,
			FOREIGN KEY (column_id) REFERENCES columns(id) ON DELETE CASCADE,
			FOREIGN KEY (creator_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS card_labels (
			card_id INTEGER NOT NULL,
			label_id INTEGER NOT NULL,
			PRIMARY KEY(card_id, label_id),
			FOREIGN KEY (card_id) REFERENCES cards(id) ON DELETE CASCADE,
			FOREIGN KEY (label_id) REFERENCES board_labels(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS card_comments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			card_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (card_id) REFERENCES cards(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS card_attachments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			card_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			filename VARCHAR(256) NOT NULL,
			file_path VARCHAR(512) NOT NULL,
			file_size INTEGER NOT NULL DEFAULT 0,
			mime_type VARCHAR(64) NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (card_id) REFERENCES cards(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS card_checklists (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			card_id INTEGER NOT NULL,
			title VARCHAR(128) NOT NULL,
			position INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (card_id) REFERENCES cards(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS checklist_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			checklist_id INTEGER NOT NULL,
			content VARCHAR(256) NOT NULL,
			is_checked INTEGER NOT NULL DEFAULT 0,
			position INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (checklist_id) REFERENCES card_checklists(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS board_activities (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			board_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL DEFAULT 0,
			action VARCHAR(64) NOT NULL,
			target_type VARCHAR(32) NOT NULL DEFAULT '',
			target_id INTEGER NOT NULL DEFAULT 0,
			detail TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (board_id) REFERENCES boards(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS sprints (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			board_id INTEGER NOT NULL,
			name VARCHAR(128) NOT NULL,
			goal TEXT NOT NULL DEFAULT '',
			status VARCHAR(16) NOT NULL DEFAULT 'planning',
			start_date DATETIME,
			end_date DATETIME,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (board_id) REFERENCES boards(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS sprint_cards (
			sprint_id INTEGER NOT NULL,
			card_id INTEGER NOT NULL,
			PRIMARY KEY(sprint_id, card_id),
			FOREIGN KEY (sprint_id) REFERENCES sprints(id) ON DELETE CASCADE,
			FOREIGN KEY (card_id) REFERENCES cards(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS board_stars (
			user_id INTEGER NOT NULL,
			board_id INTEGER NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(user_id, board_id)
		)`,
		`CREATE TABLE IF NOT EXISTS card_assignees (
			card_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			PRIMARY KEY(card_id, user_id),
			FOREIGN KEY (card_id) REFERENCES cards(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_boards_user_id ON boards(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_columns_board_id ON columns(board_id)`,
		`CREATE INDEX IF NOT EXISTS idx_cards_board_id ON cards(board_id)`,
		`CREATE INDEX IF NOT EXISTS idx_cards_column_id ON cards(column_id)`,
		`CREATE INDEX IF NOT EXISTS idx_cards_assignee_id ON cards(assignee_id)`,
		`CREATE INDEX IF NOT EXISTS idx_activities_board_id ON board_activities(board_id)`,
		`CREATE INDEX IF NOT EXISTS idx_comments_card_id ON card_comments(card_id)`,
		`CREATE TABLE IF NOT EXISTS notifications (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			board_id INTEGER NOT NULL DEFAULT 0,
			type VARCHAR(32) NOT NULL,
			title VARCHAR(128) NOT NULL,
			content TEXT NOT NULL DEFAULT '',
			is_read INTEGER NOT NULL DEFAULT 0,
			source_id INTEGER NOT NULL DEFAULT 0,
			source_type VARCHAR(32) NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS notification_preferences (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL UNIQUE,
			card_assigned INTEGER NOT NULL DEFAULT 1,
			card_due_soon INTEGER NOT NULL DEFAULT 1,
			card_commented INTEGER NOT NULL DEFAULT 1,
			card_moved INTEGER NOT NULL DEFAULT 1,
			board_member_added INTEGER NOT NULL DEFAULT 1,
			board_member_removed INTEGER NOT NULL DEFAULT 1,
			sprint_started INTEGER NOT NULL DEFAULT 1,
			sprint_completed INTEGER NOT NULL DEFAULT 1,
			daily_digest INTEGER NOT NULL DEFAULT 0,
			weekly_digest INTEGER NOT NULL DEFAULT 0,
			email_notification INTEGER NOT NULL DEFAULT 0,
			in_app_notification INTEGER NOT NULL DEFAULT 1,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS search_index (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			board_id INTEGER NOT NULL,
			target_type VARCHAR(32) NOT NULL,
			target_id INTEGER NOT NULL,
			title VARCHAR(256) NOT NULL DEFAULT '',
			content TEXT NOT NULL DEFAULT '',
			tags VARCHAR(512) NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(target_type, target_id),
			FOREIGN KEY (board_id) REFERENCES boards(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS export_tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			board_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			format VARCHAR(16) NOT NULL DEFAULT 'json',
			status VARCHAR(16) NOT NULL DEFAULT 'pending',
			file_path VARCHAR(512) NOT NULL DEFAULT '',
			error TEXT NOT NULL DEFAULT '',
			started_at DATETIME,
			finished_at DATETIME,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (board_id) REFERENCES boards(id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_user_id ON notifications(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_user_unread ON notifications(user_id, is_read)`,
		`CREATE INDEX IF NOT EXISTS idx_search_index_board_id ON search_index(board_id)`,
		`CREATE INDEX IF NOT EXISTS idx_search_index_target ON search_index(target_type, target_id)`,
		`CREATE INDEX IF NOT EXISTS idx_export_tasks_user_id ON export_tasks(user_id)`,
	}

	for i, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			return fmt.Errorf("迁移 %d 失败: %w", i+1, err)
		}
	}
	log.Println("数据库迁移完成")

	salt := "project-board-salt-2024"
	h := sha256.New()
	h.Write([]byte("admin123"))
	h.Write([]byte(salt))
	hash := hex.EncodeToString(h.Sum(nil))
	db.Exec(`INSERT OR IGNORE INTO users (username, password, nickname, email, role, status) VALUES ('admin', ?, '系统管理员', 'admin@board.com', 'admin', 1)`, hash)

	log.Println("种子数据初始化完成")
	return nil
}
