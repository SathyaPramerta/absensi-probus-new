package adminmaster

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
	return "adminmaster"
}

func (m *Module) Init(app *core.App) error {
	repo := NewRepository(app.DBManager.Default())
	svc := NewService(repo)
	m.handler = NewHandler(svc)
	return nil
}

func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	admin := router.Group("/admin", middleware.JWTAuth(m.app.TokenService), middleware.RequireRole("admin"))
	{
		// Departments
		admin.GET("/departments", m.handler.ListDepartments)
		admin.POST("/departments", m.handler.CreateDepartment)
		admin.PUT("/departments/:id", m.handler.UpdateDepartment)
		admin.DELETE("/departments/:id", m.handler.DeleteDepartment)

		// Positions
		admin.GET("/positions", m.handler.ListPositions)
		admin.POST("/positions", m.handler.CreatePosition)
		admin.PUT("/positions/:id", m.handler.UpdatePosition)
		admin.DELETE("/positions/:id", m.handler.DeletePosition)

		// Work Schedules
		admin.GET("/work-schedules", m.handler.ListWorkSchedules)
		admin.POST("/work-schedules", m.handler.CreateWorkSchedule)
		admin.PUT("/work-schedules/:id", m.handler.UpdateWorkSchedule)
		admin.DELETE("/work-schedules/:id", m.handler.DeleteWorkSchedule)

		// Users (Staff)
		admin.GET("/users", m.handler.ListUsers)
		admin.POST("/users", m.handler.CreateUser)
		admin.PUT("/users/:id", m.handler.UpdateUser)
		admin.POST("/users/:id/reset-pin", m.handler.ResetUserPIN)
		admin.DELETE("/users/:id", m.handler.DeleteUser)

		// Office Reminders
		admin.GET("/reminders", m.handler.ListReminders)
		admin.POST("/reminders", m.handler.CreateReminder)
		admin.PUT("/reminders/:id", m.handler.UpdateReminder)
		admin.DELETE("/reminders/:id", m.handler.DeleteReminder)

		// Office Locations & WFH/Local mode toggles
		admin.GET("/office-locations", m.handler.ListOfficeLocations)
		admin.POST("/office-locations", m.handler.CreateOfficeLocation)
		admin.PUT("/office-locations/:id", m.handler.UpdateOfficeLocation)
		admin.DELETE("/office-locations/:id", m.handler.DeleteOfficeLocation)
		admin.POST("/office-locations/toggle-wfh", m.handler.ToggleWFH)
		admin.POST("/office-locations/toggle-local", m.handler.ToggleLocal)

		// Public Holidays & Bulk/Excel
		admin.GET("/public-holidays", m.handler.ListPublicHolidays)
		admin.POST("/public-holidays", m.handler.CreatePublicHoliday)
		admin.PUT("/public-holidays/:id", m.handler.UpdatePublicHoliday)
		admin.DELETE("/public-holidays/:id", m.handler.DeletePublicHoliday)
		admin.GET("/public-holidays/bulk-template", m.handler.DownloadHolidayTemplate)
		admin.POST("/public-holidays/bulk", m.handler.BulkStoreHolidays)
		admin.POST("/public-holidays/bulk-import", m.handler.BulkImportHolidays)
	}
}
