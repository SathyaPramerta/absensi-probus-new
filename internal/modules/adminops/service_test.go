package adminops

import "testing"

func TestFormatHHMMSSAndSigned(t *testing.T) {
	if got := formatHHMMSS(0); got != "00:00:00" {
		t.Fatalf("expected 00:00:00, got %s", got)
	}
	if got := formatHHMMSS(3661); got != "01:01:01" {
		t.Fatalf("expected 01:01:01, got %s", got)
	}
	if got := formatSignedHHMMSS(-125); got != "-00:02:05" {
		t.Fatalf("expected -00:02:05, got %s", got)
	}
}

func TestTimeStringSeconds(t *testing.T) {
	if got := timeStringSeconds("09:15:30"); got != 9*3600+15*60+30 {
		t.Fatalf("unexpected seconds: %d", got)
	}
}
