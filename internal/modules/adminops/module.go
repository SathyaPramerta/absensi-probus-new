package adminops

import (
	"github.com/gin-gonic/gin"
	"github.com/probus/absensi-probus-v2/pkg/core"
	"github.com/probus/absensi-probus-v2/pkg/middleware"
)

type Module struct {
	app     *core.App
	handler *Handler
}

func NewModule(app *core.App) *Module {
	return &Module{app: app}
}

func (m *Module) Name() string {
	return "adminops"
}

func (m *Module) Init(app *core.App) error {
	repo := NewRepository(app.DBManager.Default())
	svc := NewService(repo, app.Config.AttendanceSecretKey)
	m.handler = NewHandler(svc)
	return nil
}

func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	admin := router.Group("/admin", middleware.JWTAuth(m.app.TokenService), middleware.RequireRole("admin"))
	{
		admin.GET("/dashboard", m.handler.Dashboard)

		admin.GET("/attendances", m.handler.Attendances)
		admin.GET("/attendances/export", m.handler.ExportAttendancesExcel)
		admin.POST("/attendances/absence", m.handler.StoreAbsenceNote)
		admin.POST("/attendances/adjust-checkin", m.handler.AdjustCheckin)
		admin.POST("/attendances/adjust-checkout", m.handler.AdjustCheckout)
		admin.POST("/attendances/:id/note", m.handler.UpdateNote)
		admin.DELETE("/attendances/:id/note", m.handler.DestroyNote)

		admin.GET("/leaves", m.handler.ListLeaves)
		admin.GET("/leaves/verify-attendance", m.handler.VerifyStaffAttendance)
	}
}
