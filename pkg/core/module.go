package core

import "github.com/gin-gonic/gin"

type Module interface {
	Name() string
	RegisterRoutes(router *gin.RouterGroup)
}

type Initializer interface {
	Init(app *App) error
}

type Migrator interface {
	AutoMigrate(app *App) error
}

type Seeder interface {
	Seed(app *App) error
}
