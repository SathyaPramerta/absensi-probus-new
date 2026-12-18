package main

import (
	"flag"
	"log"
	"os"

	"github.com/probus/absensi-probus-v2/internal/bootstrap"
	"github.com/probus/absensi-probus-v2/pkg/logger"
)

func main() {
	seed := flag.Bool("seed", false, "run initial module seeders after schema migration")
	seedOnly := flag.Bool("seed-only", false, "run initial module seeders without running schema migration")
	flag.Parse()

	if err := logger.Init(os.Getenv("ERROR_LOG_PATH"), logger.DefaultErrorLogMaxSizeMB); err != nil {
		log.Printf("[Logger] Warning: failed to initialize error.log: %v\n", err)
	}
	defer logger.Close()

	opts := bootstrap.MigrateOptions{
		Seed:     *seed,
		SeedOnly: *seedOnly,
	}
	if err := bootstrap.MigrateWithOptions(opts); err != nil {
		logger.FatalErrorf("Migration failed: %v", err)
		os.Exit(1)
	}

	log.Println("Migration command completed successfully.")
}
