package core

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/probus/absensi-probus-v2/pkg/config"
	"github.com/probus/absensi-probus-v2/pkg/database"
	"github.com/probus/absensi-probus-v2/pkg/logger"
	"github.com/probus/absensi-probus-v2/pkg/middleware"
	"github.com/probus/absensi-probus-v2/pkg/response"
	"github.com/probus/absensi-probus-v2/pkg/utils"
)

type App struct {
	Config       *config.Config
	Router       *gin.Engine
	APIGroup     *gin.RouterGroup
	DBManager    *database.DBManager
	TokenService *utils.TokenService
	modules      []Module
	httpServer   *http.Server
}

func NewApp(cfg *config.Config) *App {
	utils.SetTimezone(cfg.AppTimezone)
	gin.SetMode(cfg.GinMode)
	router := gin.New()

	isDebug := cfg.GinMode == gin.DebugMode
	logger.SetConsoleEcho(isDebug)

	if isDebug {
		router.Use(gin.Logger())
	}
	router.Use(middleware.RequestID())
	router.Use(middleware.ErrorLogger())
	router.Use(middleware.Recovery(isDebug))
	router.Use(middleware.CORS(cfg.CORSAllowedOrigins, isDebug))
	if cfg.RateLimitRPS > 0 {
		router.Use(middleware.RateLimit(cfg.RateLimitRPS, cfg.RateLimitBurst))
	}

	router.GET("/health", func(c *gin.Context) {
		response.OK(c, "Service is healthy", gin.H{
			"app_name": cfg.AppName,
			"env":      cfg.AppEnv,
			"timezone": cfg.AppTimezone,
			"time":     utils.Now().Format(time.RFC3339),
		})
	})

	router.NoRoute(func(c *gin.Context) {
		response.NotFound(c, fmt.Sprintf("Resource [%s %s] not found", c.Request.Method, c.Request.URL.Path))
	})

	apiGroup := router.Group(cfg.APIPrefix)

	return &App{
		Config:       cfg,
		Router:       router,
		APIGroup:     apiGroup,
		DBManager:    database.NewDBManager(),
		TokenService: utils.NewTokenService(cfg.JWTSecret, cfg.JWTExpirationHours),
		modules:      make([]Module, 0),
	}
}

func (a *App) InitDatabases() error {
	isDebug := a.Config.GinMode == gin.DebugMode

	for name, dbCfg := range a.Config.Databases {
		_, err := a.DBManager.Connect(dbCfg, isDebug)
		if err != nil {
			if dbCfg.Optional {
				logger.Errorf("[DBManager] Warning: optional database [%s] failed: %v", name, err)
				continue
			}
			return fmt.Errorf("failed to connect to db [%s]: %w", name, err)
		}
	}
	return nil
}

func (a *App) RegisterModule(modules ...Module) error {
	for _, mod := range modules {
		if mod == nil {
			return fmt.Errorf("cannot register a nil module")
		}

		log.Printf("[Framework] Registering module: %s\n", mod.Name())

		if initMod, ok := mod.(Initializer); ok {
			if err := initMod.Init(a); err != nil {
				return fmt.Errorf("initialize module [%s]: %w", mod.Name(), err)
			}
		}

		mod.RegisterRoutes(a.APIGroup)
		a.modules = append(a.modules, mod)
	}
	return nil
}

func (a *App) MigrateModules() error {
	for _, mod := range a.modules {
		if migMod, ok := mod.(Migrator); ok {
			log.Printf("[Migration] Migrating module: %s\n", mod.Name())
			if err := migMod.AutoMigrate(a); err != nil {
				return fmt.Errorf("migrate module [%s]: %w", mod.Name(), err)
			}
		}
	}
	return nil
}

func (a *App) SeedModules() error {
	for _, mod := range a.modules {
		if seedMod, ok := mod.(Seeder); ok {
			log.Printf("[Seed] Seeding module: %s\n", mod.Name())
			if err := seedMod.Seed(a); err != nil {
				return fmt.Errorf("seed module [%s]: %w", mod.Name(), err)
			}
		}
	}
	return nil
}

// SetupSPAFS serves the embedded Vue SPA with HTML5 history fallback.
func (a *App) SetupSPAFS(dist fs.FS) error {
	indexHTML, err := fs.ReadFile(dist, "index.html")
	if err != nil {
		return fmt.Errorf("read SPA index.html: %w", err)
	}

	distHTTPFS := http.FS(dist)
	if assetsFS, err := fs.Sub(dist, "assets"); err == nil {
		a.Router.StaticFS("/assets", http.FS(assetsFS))
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("open embedded SPA assets: %w", err)
	}

	a.Router.NoRoute(func(c *gin.Context) {
		reqPath := c.Request.URL.Path
		if strings.HasPrefix(reqPath, a.Config.APIPrefix) || strings.HasPrefix(reqPath, a.Config.StorageURL) {
			response.NotFound(c, fmt.Sprintf("API endpoint [%s %s] not found", c.Request.Method, reqPath))
			return
		}

		filePath := strings.TrimPrefix(path.Clean("/"+reqPath), "/")
		if filePath != "." && fs.ValidPath(filePath) {
			if fileInfo, err := fs.Stat(dist, filePath); err == nil && !fileInfo.IsDir() {
				c.FileFromFS(filePath, distHTTPFS)
				return
			}
		}

		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	})

	log.Println("[SPA] Serving embedded Vue frontend")
	return nil
}

func (a *App) Run() error {
	return a.RunContext(context.Background())
}

func (a *App) RunContext(ctx context.Context) error {
	defer a.DBManager.CloseAll()

	addr := fmt.Sprintf(":%s", a.Config.AppPort)
	a.httpServer = &http.Server{
		Addr:         addr,
		Handler:      a.Router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("%s running on http://localhost:%s (%s mode, TZ=%s)", a.Config.AppName, a.Config.AppPort, a.Config.AppEnv, a.Config.AppTimezone)
		log.Printf("API Base URL: http://localhost:%s%s", a.Config.AppPort, a.Config.APIPrefix)
		serverErrors <- a.httpServer.ListenAndServe()
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(shutdown)

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("server error: %w", err)
		}
	case sig := <-shutdown:
		log.Printf("[Framework] Received shutdown signal: %v. Shutting down...", sig)
		return a.shutdownServer()
	case <-ctx.Done():
		log.Println("[Framework] Context canceled. Shutting down...")
		return a.shutdownServer()
	}

	return nil
}

func (a *App) shutdownServer() error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := a.httpServer.Shutdown(shutdownCtx); err != nil {
		_ = a.httpServer.Close()
		return fmt.Errorf("could not stop server gracefully: %w", err)
	}

	log.Println("[Framework] Graceful shutdown completed cleanly.")
	return nil
}
