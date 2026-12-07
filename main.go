package main

import (
	"context"
	"fmt"
	"log"

	"tiktuk/internal/api"
	"tiktuk/internal/config"
	"tiktuk/internal/infra"
	"tiktuk/internal/infra/db"
	userDB "tiktuk/internal/infra/user"
	userUC "tiktuk/internal/usecase/user"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load("./config.yaml")
	if err != nil {
		log.Fatalf("启动失败!:%v", err)
	}

	ctx := context.Background()
	gormDB, cleanup, err := db.NewGormDB(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("数据库启动失败!%v", err)
	}

	defer func() {
		if err := cleanup(); err != nil {
			log.Printf("close db error: %v", err)
		}
	}()

	if err := infra.Migrate(gormDB); err != nil {
		log.Fatalf("数据库迁移失败!%v", err)
	}

	userRepo := userDB.NewUserRepo(gormDB)
	userUC := userUC.NewUserUsecase(userRepo)
	userHandler := api.NewUserHandler(userUC)

	r := gin.Default()
	v1 := r.Group("v1")

	userHandler.NewUserAPIRouter(v1)

	port := fmt.Sprintf(":%d", cfg.App.Port)
	r.Run(port)
}
