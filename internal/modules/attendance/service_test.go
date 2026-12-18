package attendance

import (
	"math"
	"testing"
)

func TestCalculateDistanceMeters(t *testing.T) {
	// Same point -> 0m
	if d := CalculateDistanceMeters(-8.6705, 115.2126, -8.6705, 115.2126); d != 0 {
		t.Fatalf("expected 0m, got %v", d)
	}

	// ~111m per 0.001 deg latitude
	d := CalculateDistanceMeters(-8.6700, 115.2126, -8.6710, 115.2126)
	if math.Abs(d-111.19) > 1.0 {
		t.Fatalf("expected ~111.19m, got %v", d)
	}
}

func TestMatchActiveLocation(t *testing.T) {
	maxAcc := 150
	locations := []OfficeLocation{
		{ID: 1, Name: "Kantor Pusat", Latitude: -8.6705, Longitude: 115.2126, RadiusMeters: 100, MaxAccuracyMeters: &maxAcc, IsActive: true},
	}

	// Inside radius & acceptable accuracy
	accOK := 20.0
	res := MatchActiveLocation(locations, -8.6706, 115.2126, &accOK)
	if !res.Matched || res.Location == nil || res.Location.Name != "Kantor Pusat" {
		t.Fatalf("expected match at Kantor Pusat, got %+v", res)
	}

	// Inside radius but accuracy exceeded
	accBad := 250.0
	resBadAcc := MatchActiveLocation(locations, -8.6706, 115.2126, &accBad)
	if resBadAcc.Matched || !resBadAcc.AccuracyExceeded {
		t.Fatalf("expected accuracy exceeded failure, got %+v", resBadAcc)
	}

	// Outside radius
	resFar := MatchActiveLocation(locations, -8.6800, 115.2126, &accOK)
	if resFar.Matched || resFar.InRadius {
		t.Fatalf("expected outside radius, got %+v", resFar)
	}
}

func TestBuildSignatureMatchesLaravelFormat(t *testing.T) {
	payload := "user_id:1|attendance_date:2026-12-18|attendance_time:2026-12-18 08:30:00|mode:local|signed_at:2026-12-18 08:30:00"
	sig1 := BuildSignature("secret-key", payload)
	sig2 := BuildSignature("secret-key", payload)
	if len(sig1) != 64 || sig1 != sig2 {
		t.Fatalf("expected deterministic 64-char sha256 hex signature, got %q", sig1)
	}
}
