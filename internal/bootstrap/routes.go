package bootstrap

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/probus/absensi-probus-v2/frontend"
	"github.com/probus/absensi-probus-v2/internal/buildinfo"
	"github.com/probus/absensi-probus-v2/pkg/core"
	"github.com/probus/absensi-probus-v2/pkg/response"
)

func registerRoutes(app *core.App) error {
	app.Router.GET("/version", func(c *gin.Context) {
		response.OK(c, "Application version info", gin.H{
			"app_name":   app.Config.AppName,
			"version":    buildinfo.Version,
			"build_time": buildinfo.BuildTime,
			"git_commit": buildinfo.GitCommit,
		})
	})

	if app.Config.SPAEnabled {
		dist, err := frontend.Dist()
		if err != nil {
			return fmt.Errorf("open embedded frontend: %w", err)
		}
		if err := app.SetupSPAFS(dist); err != nil {
			return fmt.Errorf("setup embedded frontend: %w", err)
		}
	}

	return nil
}
