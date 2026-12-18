package auth

import (
	"github.com/gin-gonic/gin"
	"github.com/probus/absensi-probus-v2/pkg/core"
	"github.com/probus/absensi-probus-v2/pkg/middleware"
)

type Module struct {
	app     *core.App
	repo    *Repository
	handler *Handler
}

func NewModule(app *core.App) *Module {
	return &Module{app: app}
}

func (m *Module) Name() string {
	return "auth"
}

func (m *Module) Init(app *core.App) error {
	m.repo = NewRepository(app.DBManager.Default())
	svc := NewService(m.repo, app.TokenService)
	m.handler = NewHandler(svc)
	return nil
}

func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	authGroup := router.Group("/auth")
	{
		authGroup.POST("/login", m.handler.LoginStaff)
		authGroup.POST("/admin/login", m.handler.LoginAdmin)
		authGroup.GET("/me", middleware.JWTAuth(m.app.TokenService), middleware.RequireActiveUser(m.repo.IsStaffActive), m.handler.Me)
	}

	staffGroup := router.Group(
		"/staff",
		middleware.JWTAuth(m.app.TokenService),
		middleware.RequireRole("staff"),
		middleware.RequireActiveUser(m.repo.IsStaffActive),
	)
	{
		staffGroup.PUT("/pin", m.handler.UpdateStaffPIN)
	}

	adminGroup := router.Group("/admin", middleware.JWTAuth(m.app.TokenService), middleware.RequireRole("admin"))
	{
		adminGroup.PUT("/password", m.handler.UpdateAdminPassword)
	}
}
