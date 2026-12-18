package attendance

import (
	"github.com/gin-gonic/gin"
	"github.com/probus/absensi-probus-v2/internal/modules/auth"
	"github.com/probus/absensi-probus-v2/pkg/core"
	"github.com/probus/absensi-probus-v2/pkg/middleware"
)

type Module struct {
	app      *core.App
	authRepo *auth.Repository
	handler  *Handler
}

func NewModule(app *core.App) *Module {
	return &Module{app: app}
}

func (m *Module) Name() string {
	return "attendance"
}

func (m *Module) Init(app *core.App) error {
	db := app.DBManager.Default()
	repo := NewRepository(db)
	m.authRepo = auth.NewRepository(db)
	svc := NewService(repo, app.Config.AttendanceSecretKey)
	m.handler = NewHandler(svc)
	return nil
}

func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	staffGroup := router.Group(
		"/staff",
		middleware.JWTAuth(m.app.TokenService),
		middleware.RequireRole("staff"),
		middleware.RequireActiveUser(m.authRepo.IsStaffActive),
	)
	{
		staffGroup.GET("/dashboard", m.handler.Dashboard)
		staffGroup.POST(
			"/presensi",
			middleware.IPFilter(m.app.Config.IPFilterEnabled, m.app.Config.AllowedIPs),
			m.handler.Store,
		)
	}
}
