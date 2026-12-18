package leave

import (
	"testing"
	"time"
)

func TestCalculateEligibleLeaveQuota(t *testing.T) {
	loc := time.FixedZone("WITA", 8*3600)

	// Not yet 1 year
	off2026 := time.Date(2026, 3, 1, 0, 0, 0, 0, loc)
	u1 := &StaffUser{OfficialDate: &off2026}
	if q := CalculateEligibleLeaveQuota(u1, 2026); q != 0 {
		t.Fatalf("expected 0 quota in year 2026, got %d", q)
	}

	// First year eligible in April 2026 -> prorated 12 - 4 + 1 = 9 days
	off2025Apr := time.Date(2025, 4, 15, 0, 0, 0, 0, loc)
	u2 := &StaffUser{OfficialDate: &off2025Apr}
	if q := CalculateEligibleLeaveQuota(u2, 2026); q != 9 {
		t.Fatalf("expected prorated 9 days, got %d", q)
	}

	// Second year+ -> full 12 days
	if q := CalculateEligibleLeaveQuota(u2, 2027); q != 12 {
		t.Fatalf("expected 12 days in 2027, got %d", q)
	}

	// Admin override for specific year
	overrideVal := int16(15)
	overrideYear := int16(2026)
	u3 := &StaffUser{
		OfficialDate:           &off2025Apr,
		LeaveQuotaOverride:     &overrideVal,
		LeaveQuotaOverrideYear: &overrideYear,
	}
	if q := CalculateEligibleLeaveQuota(u3, 2026); q != 15 {
		t.Fatalf("expected override 15 days, got %d", q)
	}
}

func TestValidateAndNormalizeItems(t *testing.T) {
	// 2026-12-18 (Fri) to 2026-12-21 (Mon) -> Fri, Sat, Mon = 3 working days (Sunday 2026-12-20 skipped)
	mainStart, _ := parseDateOnly("2026-12-18")
	mainEnd, _ := parseDateOnly("2026-12-21")

	// Valid split across Sunday gap
	items, total, err := ValidateAndNormalizeItems(mainStart, mainEnd, []LeaveItemInput{
		{StartDate: "2026-12-18", EndDate: "2026-12-19", Category: CategoryCuti},
		{StartDate: "2026-12-21", EndDate: "2026-12-21", Category: CategoryTukarPH},
	})
	if err != nil {
		t.Fatalf("expected valid split across Sunday gap, got %v", err)
	}
	if total != 3 || len(items) != 2 || items[0].DaysCount != 2 || items[1].DaysCount != 1 {
		t.Fatalf("unexpected total/items: total=%d items=%+v", total, items)
	}

	// Missing Saturday 2026-12-19 (non-Sunday gap) -> error
	_, _, errGap := ValidateAndNormalizeItems(mainStart, mainEnd, []LeaveItemInput{
		{StartDate: "2026-12-18", EndDate: "2026-12-18", Category: CategoryCuti},
		{StartDate: "2026-12-21", EndDate: "2026-12-21", Category: CategoryTukarPH},
	})
	if errGap == nil {
		t.Fatal("expected gap error when Saturday is skipped")
	}

	// Sunday-only item -> error
	sun, _ := parseDateOnly("2026-12-20")
	_, _, errSun := ValidateAndNormalizeItems(sun, sun, []LeaveItemInput{
		{StartDate: "2026-12-20", EndDate: "2026-12-20", Category: CategoryCuti},
	})
	if errSun == nil {
		t.Fatal("expected error for Sunday-only leave range")
	}
}
