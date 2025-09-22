package app

import (
	"fmt"
	"quiz-app/api/controller"
	"quiz-app/initconfig/db"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

type Service struct {
	Engine *gin.Engine
}

var (
	engineLock sync.RWMutex
	engine     *gin.Engine
)

func NewService() (*Service, error) {
	dbClient, err := db.InitDBClient("mysqlclient")
	if err != nil {
		return &Service{}, fmt.Errorf("failed to initialize mysqlclient client: %w", err)
	}

	healthController := controller.NewHealthController()
	whiteboardController := controller.NewWhiteboardController(dbClient)
	notebookController := controller.NewNotebookController(dbClient)

	if engine == nil {
		initializeEngine()
	}

	registerPaths(healthController, whiteboardController, notebookController)

	return &Service{
		Engine: engine,
	}, nil
}

func initializeEngine() {
	engineLock.Lock()
	defer engineLock.Unlock()

	if engine == nil {
		engine = gin.New()
		engine.Use(gin.Recovery(), gin.Logger())
		gin.SetMode(gin.ReleaseMode)
		engine.HandleMethodNotAllowed = true
	}
}

func (s *Service) Run() error {
	return s.Engine.Run(":" + viper.GetString("service.port"))
}
