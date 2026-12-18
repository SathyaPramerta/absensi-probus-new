package bootstrap

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/probus/absensi-probus-v2/pkg/core"
)

func setupStorage(app *core.App) error {
	if err := os.MkdirAll(app.Config.StoragePath, os.ModePerm); err != nil {
		return fmt.Errorf("create storage directory %q: %w", app.Config.StoragePath, err)
	}

	medCertDir := filepath.Join(app.Config.StoragePath, "medical_certificates")
	if err := os.MkdirAll(medCertDir, os.ModePerm); err != nil {
		return fmt.Errorf("create medical_certificates directory %q: %w", medCertDir, err)
	}

	app.Router.Static(app.Config.StorageURL, app.Config.StoragePath)
	log.Printf("[Storage] Serving files from %s at %s\n", app.Config.StoragePath, app.Config.StorageURL)
	return nil
}
