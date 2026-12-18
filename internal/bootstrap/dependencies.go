package bootstrap

import (
	"github.com/probus/absensi-probus-v2/internal/modules/adminmaster"
	"github.com/probus/absensi-probus-v2/internal/modules/adminops"
	"github.com/probus/absensi-probus-v2/internal/modules/attendance"
	"github.com/probus/absensi-probus-v2/internal/modules/auth"
	"github.com/probus/absensi-probus-v2/internal/modules/leave"
	"github.com/probus/absensi-probus-v2/pkg/core"
)

func registerDependencies(app *core.App) error {
	return app.RegisterModule(
		auth.NewModule(app),
		attendance.NewModule(app),
		leave.NewModule(app),
		adminmaster.NewModule(app),
		adminops.NewModule(app),
	)
}
