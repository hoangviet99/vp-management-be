package contexts

import (
	"context"
	"fmt"

	"github.com/hoangviet99/vp-management-be/config"
	"github.com/hoangviet99/vp-management-be/models"
	"github.com/hoangviet99/vp-management-be/services/databaseService"
	log "github.com/hoangviet99/vp-management-be/services/logService"
	"github.com/sirupsen/logrus"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ServiceContext struct {
	//Logger                          logService.ILogger
	Logger         *zap.Logger
	Config         *config.Config
	DB             *gorm.DB
	DepartmentRepo databaseService.Repository[models.Department]
}

func NewServiceContext(ctx context.Context) *ServiceContext {
	cfg, err := config.LoadConfig()
	if err != nil {
		logrus.WithContext(ctx).Panic(err)
	}

	fmt.Println("Config loaded successfully")
	db, err := databaseService.NewPostgresConnection(cfg.Database.Host, cfg.Database.Port, cfg.Database.Username, cfg.Database.Password, cfg.Database.Name)
	if err == nil {
		fmt.Println("\n Database connected!")
	} else {
		fmt.Println("Fatal error database connection", err)
		logrus.WithContext(ctx).Panic(err)
	}

	// logger with zap
	logger := log.NewZapLogger(cfg)

	// REPO
	departmentRepo := models.NewDepartment(db)

	return &ServiceContext{
		Logger:         logger,
		Config:         cfg,
		DB:             db,
		DepartmentRepo: departmentRepo,
	}
}
