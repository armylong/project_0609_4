package command

import (
	"database/sql"
	"errors"
	"time"

	"project-board_zzl/application/dto"
	activityEntity "project-board_zzl/domain/activity/entity"
	activityRepo "project-board_zzl/domain/activity/repository"
	boardRepo "project-board_zzl/domain/board/repository"
	"project-board_zzl/domain/board/service"
	memberRepo "project-board_zzl/domain/member/repository"
	"project-board_zzl/infrastructure/auth"
	"project-board_zzl/infrastructure/config"
)

type UserCommand struct {
	db           *sql.DB
	boardRepo    *boardRepo.BoardRepository
	memberRepo   *memberRepo.MemberRepository
	activityRepo *activityRepo.ActivityRepository
	boardSvc     *service.BoardDomainService
	cfg          *config.Config
}

func NewUserCommand(db *sql.DB, cfg *config.Config, boardRepo *boardRepo.BoardRepository, memberRepo *memberRepo.MemberRepository, activityRepo *activityRepo.ActivityRepository, boardSvc *service.BoardDomainService) *UserCommand {
	return &UserCommand{db: db, cfg: cfg, boardRepo: boardRepo, memberRepo: memberRepo, activityRepo: activityRepo, boardSvc: boardSvc}
}

func (c *UserCommand) Register(req *dto.RegisterRequest) (*dto.UserDTO, error) {
	if req.Nickname == "" {
		req.Nickname = req.Username
	}
	var count int
	c.db.QueryRow(`SELECT COUNT(*) FROM users WHERE username=?`, req.Username).Scan(&count)
	if count > 0 {
		return nil, errors.New("用户名已存在")
	}

	hashed := auth.HashPassword(req.Password)
	result, err := c.db.Exec(`INSERT INTO users (username, password, nickname, email, role, status) VALUES (?, ?, ?, ?, 'user', 1)`,
		req.Username, hashed, req.Nickname, req.Email)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()

	return &dto.UserDTO{
		ID:       id,
		Username: req.Username,
		Nickname: req.Nickname,
		Email:    req.Email,
		Role:     "user",
		Status:   1,
	}, nil
}

func (c *UserCommand) Login(req *dto.LoginRequest) (*dto.LoginResponse, error) {
	var id int64
	var username, password, nickname, avatar, email, role string
	var status int
	var createdAt time.Time

	err := c.db.QueryRow(`SELECT id, username, password, nickname, avatar, email, role, status, created_at FROM users WHERE username=?`, req.Username).
		Scan(&id, &username, &password, &nickname, &avatar, &email, &role, &status, &createdAt)
	if err == sql.ErrNoRows {
		return nil, errors.New("用户名或密码错误")
	}
	if err != nil {
		return nil, err
	}
	if status != 1 {
		return nil, errors.New("账号已被禁用")
	}
	if !auth.CheckPassword(req.Password, password) {
		return nil, errors.New("用户名或密码错误")
	}

	token, expiresAt, err := auth.GenerateToken(c.cfg, id, username, role)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User: dto.UserDTO{
			ID:        id,
			Username:  username,
			Nickname:  nickname,
			Avatar:    avatar,
			Email:     email,
			Role:      role,
			Status:    status,
			CreatedAt: createdAt,
		},
	}, nil
}

func (c *UserCommand) UpdateProfile(userID int64, req *dto.UpdateProfileRequest) error {
	_, err := c.db.Exec(`UPDATE users SET nickname=?, avatar=?, email=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		req.Nickname, req.Avatar, req.Email, userID)
	return err
}

func (c *UserCommand) ChangePassword(userID int64, req *dto.ChangePasswordRequest) error {
	var currentPassword string
	c.db.QueryRow(`SELECT password FROM users WHERE id=?`, userID).Scan(&currentPassword)
	if !auth.CheckPassword(req.OldPassword, currentPassword) {
		return errors.New("原密码错误")
	}
	newHash := auth.HashPassword(req.NewPassword)
	_, err := c.db.Exec(`UPDATE users SET password=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`, newHash, userID)
	return err
}

func (c *UserCommand) LogActivity(boardID, userID int64, action, targetType string, targetID int64, detail string) {
	c.activityRepo.Save(&activityEntity.Activity{
		BoardID:    boardID,
		UserID:     userID,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Detail:     detail,
	})
}

func (c *UserCommand) GetUserByID(id int64) (*dto.UserDTO, error) {
	var u dto.UserDTO
	err := c.db.QueryRow(`SELECT id, username, nickname, avatar, email, role, status, created_at FROM users WHERE id=?`, id).
		Scan(&u.ID, &u.Username, &u.Nickname, &u.Avatar, &u.Email, &u.Role, &u.Status, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, errors.New("用户不存在")
	}
	return &u, err
}

func (c *UserCommand) ListUsers(page, pageSize int) ([]*dto.UserDTO, int64, error) {
	var total int64
	c.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&total)

	rows, err := c.db.Query(`SELECT id, username, nickname, avatar, email, role, status, created_at FROM users ORDER BY id ASC LIMIT ? OFFSET ?`, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := []*dto.UserDTO{}
	for rows.Next() {
		u := &dto.UserDTO{}
		rows.Scan(&u.ID, &u.Username, &u.Nickname, &u.Avatar, &u.Email, &u.Role, &u.Status, &u.CreatedAt)
		users = append(users, u)
	}
	return users, total, nil
}

func (c *UserCommand) ToggleUserStatus(id int64) error {
	var status int
	c.db.QueryRow(`SELECT status FROM users WHERE id=?`, id).Scan(&status)
	newStatus := 1
	if status == 1 {
		newStatus = 0
	}
	_, err := c.db.Exec(`UPDATE users SET status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`, newStatus, id)
	return err
}

func (c *UserCommand) FindUserByUsername(username string) (*dto.UserDTO, error) {
	var u dto.UserDTO
	err := c.db.QueryRow(`SELECT id, username, nickname, avatar, email, role, status, created_at FROM users WHERE username=?`, username).
		Scan(&u.ID, &u.Username, &u.Nickname, &u.Avatar, &u.Email, &u.Role, &u.Status, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &u, err
}
