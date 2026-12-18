package database

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/probus/absensi-probus-v2/pkg/utils"
)

func TestLocalTimestampCodecPreservesWallClockInAppTimezone(t *testing.T) {
	loc := utils.Location()
	codec := localTimestampCodec{loc: loc}
	m := pgtype.NewMap()

	var ts pgtype.Timestamp
	plan := codec.PlanScan(m, pgtype.TimestampOID, pgtype.TextFormatCode, &ts)
	if plan == nil {
		t.Fatal("expected non-nil scan plan")
	}

	if err := plan.Scan([]byte("2026-12-18 14:55:31.368817"), &ts); err != nil {
		t.Fatalf("unexpected scan error: %v", err)
	}
	if !ts.Valid {
		t.Fatal("expected valid scanned timestamp")
	}

	got := ts.Time.In(loc).Format("15:04:05")
	if got != "14:55:31" {
		t.Fatalf("expected wall clock 14:55:31 in %s, got %s (raw=%v)", loc, got, ts.Time)
	}
}
