package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"

	"project-board_zzl/infrastructure/config"
	"project-board_zzl/infrastructure/persistence"
	"project-board_zzl/interfaces/router"
)

func main() {
	cfgPath := "config.yaml"
	if len(os.Args) > 1 {
		cfgPath = os.Args[1]
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatalf("创建数据目录失败: %v", err)
	}

	db, err := persistence.InitDB(cfg)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	defer db.Close()

	if err := persistence.RunMigrations(db); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	gin.SetMode(cfg.Server.Mode)
	engine := gin.Default()

	router.SetupRoutes(engine, db, cfg)

	addr := ":" + itoa(cfg.Server.Port)
	log.Printf("项目看板服务启动于 http://localhost%s", addr)
	if err := engine.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
