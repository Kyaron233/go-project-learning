package main

import (
	"context"
	"log"

	"tiktuk/internal/api"
	"tiktuk/internal/config"
	"tiktuk/internal/infra/db"
	userDB "tiktuk/internal/infra/user"
	userUC "tiktuk/internal/usecase/user"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load("")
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

	userRepo := userDB.NewUserRepo(gormDB)
	userUC := userUC.NewUserUsecase(userRepo)
	userHandler := api.NewUserHandler(userUC)

	r := gin.Default()
	v1 := r.Group("v1")

	userHandler.NewUserAPIRouter(v1)
}
