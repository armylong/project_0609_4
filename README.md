# Project Board - 项目看板系统

基于 DDD（领域驱动设计）架构的项目看板管理系统，支持看板、列、卡片、标签、成员、Sprint等完整的项目管理功能。

## 架构设计

本项目采用 DDD（Domain-Driven Design）领域驱动架构，分为四层：

```
project-board/
├── domain/                    # 领域层
│   ├── board/                 # 看板聚合
│   │   ├── entity/            # 实体
│   │   ├── repository/        # 仓储接口
│   │   └── service/           # 领域服务
│   ├── card/                  # 卡片聚合
│   ├── column/                # 列聚合
│   ├── label/                 # 标签聚合
│   ├── member/                # 成员聚合
│   ├── comment/               # 评论聚合
│   ├── attachment/            # 附件聚合
│   ├── checklist/             # 清单聚合
│   ├── activity/              # 活动聚合
│   ├── sprint/                # Sprint聚合
│   ├── notification/          # 通知聚合
│   ├── search/                # 搜索聚合
│   └── export/                # 导出聚合
├── application/               # 应用层
│   ├── command/               # 命令（写操作）
│   ├── query/                 # 查询（读操作）
│   └── dto/                   # 数据传输对象
├── infrastructure/            # 基础设施层
│   ├── config/                # 配置管理
│   ├── auth/                  # 认证授权
│   └── persistence/           # 数据持久化
└── interfaces/                # 接口层
    ├── handler/               # HTTP处理器
    ├── middleware/             # 中间件
    └── router/                # 路由配置
```

## 功能特性

- **看板管理**：创建、编辑、删除看板，支持公开/私有可见性
- **列管理**：自定义看板列，支持WIP限制和排序
- **卡片管理**：创建、移动、完成卡片，支持优先级、截止日期、预估工时
- **标签系统**：为看板和卡片添加彩色标签
- **成员管理**：邀请成员加入看板，设置角色权限（owner/admin/member/viewer）
- **评论系统**：卡片评论和讨论
- **附件管理**：上传和管理卡片附件
- **清单系统**：卡片待办清单和检查项
- **Sprint管理**：创建Sprint，关联卡片，启动和完成Sprint
- **活动日志**：记录看板内所有操作
- **通知系统**：卡片分配、到期提醒、评论通知等
- **搜索功能**：全文搜索和高级过滤
- **数据导出**：支持JSON/CSV格式导出
- **收藏看板**：收藏/取消收藏看板
- **权限控制**：基于角色的访问控制

## 技术栈

- Go 1.21+
- Gin Web Framework
- SQLite (modernc.org/sqlite)
- JWT 认证
- YAML 配置

## 快速开始

```bash
# 启动服务
go run main.go

# 默认监听端口 8083
# 默认管理员账号: admin / admin123
```

## API 接口

### 认证
- POST `/api/v1/auth/register` - 注册
- POST `/api/v1/auth/login` - 登录

### 用户
- GET `/api/v1/users/profile` - 获取个人信息
- PUT `/api/v1/users/profile` - 更新个人信息
- PUT `/api/v1/users/password` - 修改密码

### 看板
- POST `/api/v1/boards` - 创建看板
- GET `/api/v1/boards` - 看板列表
- GET `/api/v1/boards/:id` - 看板详情
- PUT `/api/v1/boards/:id` - 更新看板
- DELETE `/api/v1/boards/:id` - 删除看板
- POST `/api/v1/boards/:id/star` - 收藏/取消收藏

### 卡片
- POST `/api/v1/cards` - 创建卡片
- GET `/api/v1/cards/:id` - 卡片详情
- PUT `/api/v1/cards/:id` - 更新卡片
- PUT `/api/v1/cards/:id/move` - 移动卡片
- PUT `/api/v1/cards/:id/complete` - 完成卡片

### 通知
- GET `/api/v1/notifications` - 通知列表
- GET `/api/v1/notifications/unread` - 未读通知
- PUT `/api/v1/notifications/:id/read` - 标记已读

### 搜索
- GET `/api/v1/search?keyword=xxx` - 全局搜索
- GET `/api/v1/search/cards?keyword=xxx` - 搜索卡片

### 导出
- POST `/api/v1/boards/:board_id/exports` - 创建导出任务
- GET `/api/v1/exports/:id/download` - 下载导出文件

## Docker 部署

```bash
docker build -t project-board .
docker run -p 8083:8083 project-board
```
