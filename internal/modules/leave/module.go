package leave

import (
	"github.com/gin-gonic/gin"
	"github.com/probus/absensi-probus-v2/internal/modules/auth"
	"github.com/probus/absensi-probus-v2/pkg/core"
	"github.com/probus/absensi-probus-v2/pkg/middleware"
	"github.com/probus/absensi-probus-v2/pkg/utils"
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
	return "leave"
}

func (m *Module) Init(app *core.App) error {
	db := app.DBManager.Default()
	repo := NewRepository(db)
	m.authRepo = auth.NewRepository(db)
	svc := NewService(repo, app.Config.AttendanceSecretKey)
	uploader := utils.NewUploader(app.Config.StoragePath, app.Config.StorageURL).
		WithAllowedExts(".jpg", ".jpeg", ".png", ".pdf").
		WithMaxSize(5 * 1024 * 1024)
	m.handler = NewHandler(svc, uploader)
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
		staffGroup.GET("/leaves", m.handler.Index)
		staffGroup.POST("/leaves", m.handler.Store)
		staffGroup.POST("/leaves/sick", m.handler.StoreSick)
		staffGroup.POST("/leaves/:id/cancel", m.handler.Cancel)
	}

	supervisorGroup := router.Group(
		"/supervisor",
		middleware.JWTAuth(m.app.TokenService),
		middleware.RequireRole("staff"),
		middleware.RequireActiveUser(m.authRepo.IsStaffActive),
		middleware.RequireLeader(),
	)
	{
		supervisorGroup.GET("/leaves", m.handler.TeamRequests)
		supervisorGroup.GET("/leaves/verify-attendance", m.handler.VerifyStaffAttendance)
		supervisorGroup.POST("/leaves/:id/approve", m.handler.Approve)
		supervisorGroup.POST("/leaves/:id/reject", m.handler.Reject)
	}
}
