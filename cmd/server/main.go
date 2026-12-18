package main

import (
	"log"
	"os"

	"github.com/probus/absensi-probus-v2/internal/bootstrap"
	"github.com/probus/absensi-probus-v2/pkg/logger"
)

func main() {
	if err := logger.Init(os.Getenv("ERROR_LOG_PATH"), logger.DefaultErrorLogMaxSizeMB); err != nil {
		log.Printf("[Logger] Warning: failed to initialize error.log: %v\n", err)
	}
	defer logger.Close()

	if err := bootstrap.Run(); err != nil {
		logger.FatalErrorf("Application terminated with error: %v", err)
		os.Exit(1)
	}
}
