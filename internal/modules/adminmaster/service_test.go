package adminmaster

import "testing"

func TestParseHolidayDate(t *testing.T) {
	if _, s, ok := ParseHolidayDate("2026-08-17"); !ok || s != "2026-08-17" {
		t.Fatalf("expected 2026-08-17, got ok=%v s=%q", ok, s)
	}
	if _, s, ok := ParseHolidayDate("17/08/2026"); !ok || s != "2026-08-17" {
		t.Fatalf("expected 2026-08-17 from DD/MM/YYYY, got ok=%v s=%q", ok, s)
	}
	// Invalid date Feb 30
	if _, _, ok := ParseHolidayDate("2026-02-30"); ok {
		t.Fatal("expected invalid date 2026-02-30 to fail")
	}
}

func TestBuildAndParseHolidayTemplateExcel(t *testing.T) {
	xlsxBytes, err := BuildPublicHolidayTemplateExcel()
	if err != nil {
		t.Fatalf("BuildPublicHolidayTemplateExcel failed: %v", err)
	}
	rawRows, err := readExcelRows(xlsxBytes)
	if err != nil {
		t.Fatalf("readExcelRows failed: %v", err)
	}
	parsed, err := ParseSpreadsheetRows(rawRows)
	if err != nil {
		t.Fatalf("ParseSpreadsheetRows failed: %v", err)
	}
	if len(parsed) != 3 {
		t.Fatalf("expected 3 template rows, got %d", len(parsed))
	}
	if parsed[1].Religion == nil || *parsed[1].Religion != "Hindu" {
		t.Fatalf("expected second row religion Hindu, got %+v", parsed[1].Religion)
	}
}
