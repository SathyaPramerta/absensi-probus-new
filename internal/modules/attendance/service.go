package attendance

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/probus/absensi-probus-v2/pkg/utils"
)

const (
	SettingWFHMode   = "wfh_mode_enabled"
	SettingLocalMode = "local_mode_enabled"

	CategoryCuti              = "Cuti"
	CategoryTukarPH           = "Tukar PH"
	CategoryIzinPulangCepat   = "Izin Pulang Cepat"
	CategoryIzinDatangTelat   = "Izin Datang Terlambat"
	CategoryIzinTinggalTugas  = "Izin Meninggalkan Tugas"
	CategorySakit             = "Sakit"
)

var (
	ErrBusinessValidation = errors.New("attendance validation failed")
)

type ValidationError struct {
	Message string
	Code    string
}

func (e *ValidationError) Error() string { return e.Message }
func (e *ValidationError) Unwrap() error { return ErrBusinessValidation }

type GPSMatchResult struct {
	HasLocations      bool            `json:"has_locations"`
	Matched           bool            `json:"matched"`
	InRadius          bool            `json:"in_radius"`
	AccuracyExceeded  bool            `json:"accuracy_exceeded"`
	MaxAccuracyMeters *int            `json:"max_accuracy_meters"`
	Location          *OfficeLocation `json:"location"`
	Distance          *float64        `json:"distance"`
	NearestLocation   *OfficeLocation `json:"nearest_location"`
	NearestDistance   *float64        `json:"nearest_distance"`
}

type AttendanceEntryDTO struct {
	ID           uint    `json:"id"`
	Time         string  `json:"time"`
	TimeFull     string  `json:"time_full"`
	Label        string  `json:"label"`
	Status       string  `json:"status"`
	LocationName *string `json:"location_name"`
	Note         *string `json:"note"`
}

type AbsenceRecordDTO struct {
	Type  string `json:"type"`
	Title string `json:"title"`
	Badge string `json:"badge"`
	Note  string `json:"note"`
}

type AbsentStaffTodayDTO struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	Department string `json:"department"`
	Position   string `json:"position"`
	Category   string `json:"category"`
	BadgeType  string `json:"badge_type"`
	Note       string `json:"note"`
	UntilDate  string `json:"until_date"`
	IsMe       bool   `json:"is_me"`
}

type ApprovedLeaveNoticeDTO struct {
	Category string `json:"category"`
	Reason   string `json:"reason"`
}

type ScheduleDTO struct {
	CheckInTime  string `json:"check_in_time"`
	CheckOutTime string `json:"check_out_time"`
	IsWorkday    bool   `json:"is_workday"`
}

type MedalDTO struct {
	Rank int    `json:"rank"`
	Time string `json:"time"`
}

type DashboardResponse struct {
	Today                   string                   `json:"today"`
	ServerTime              string                   `json:"server_time"`
	IsLocalMode             bool                     `json:"is_local_mode"`
	IsWFHMode               bool                     `json:"is_wfh_mode"`
	BypassGPS               bool                     `json:"bypass_gps"`
	TimeRestricted          bool                     `json:"time_restricted"`
	TimeRestrictionReason   *string                  `json:"time_restriction_reason"`
	WFHWindowStart          *string                  `json:"wfh_window_start"`
	WFHWindowEnd            *string                  `json:"wfh_window_end"`
	CooldownSeconds         int                      `json:"cooldown_seconds"`
	NextAction              string                   `json:"next_action"` // "checkin" or "checkout"
	NeedsEarlyCheckoutNote  bool                     `json:"needs_early_checkout_note"`
	Schedule                *ScheduleDTO             `json:"schedule"`
	Reminder                *OfficeReminder          `json:"reminder"`
	AbsenceRecord           *AbsenceRecordDTO        `json:"absence_record"`
	ApprovedEarlyLeaveToday *ApprovedLeaveNoticeDTO  `json:"approved_early_leave_today"`
	ApprovedLateArrivalToday *ApprovedLeaveNoticeDTO `json:"approved_late_arrival_today"`
	Attendances             []AttendanceEntryDTO     `json:"attendances"`
	OfficeLocations         []OfficeLocation         `json:"office_locations"`
	AbsentStaffToday        []AbsentStaffTodayDTO    `json:"absent_staff_today"`
}

type StoreInput struct {
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
	Accuracy  *float64 `json:"accuracy"`
	Note      string   `json:"note"`
	IPAddress string   `json:"-"`
	UserAgent string   `json:"-"`
}

type StoreResult struct {
	Message string    `json:"message"`
	Medal   *MedalDTO `json:"medal"`
}

type Service struct {
	repo                *Repository
	attendanceSecretKey string
}

func NewService(repo *Repository, attendanceSecretKey string) *Service {
	return &Service{
		repo:                repo,
		attendanceSecretKey: attendanceSecretKey,
	}
}

// CalculateDistanceMeters computes the Haversine distance in meters rounded to 2 decimal places.
func CalculateDistanceMeters(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadius = 6371000.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0

	lat1Rad := lat1 * math.Pi / 180.0
	lat2Rad := lat2 * math.Pi / 180.0

	a := math.Pow(math.Sin(dLat/2), 2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*math.Pow(math.Sin(dLng/2), 2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(math.Max(0, 1-a)))
	return math.Round(earthRadius*c*100) / 100
}

// MatchActiveLocation evaluates coordinates against active office locations.
func MatchActiveLocation(locations []OfficeLocation, lat, lng float64, accuracy *float64) GPSMatchResult {
	if len(locations) == 0 {
		return GPSMatchResult{HasLocations: false}
	}

	var nearestLoc *OfficeLocation
	var nearestDist *float64
	var matchedLoc *OfficeLocation
	var matchedDist *float64

	for i := range locations {
		loc := &locations[i]
		dist := CalculateDistanceMeters(loc.Latitude, loc.Longitude, lat, lng)

		if nearestDist == nil || dist < *nearestDist {
			d := dist
			nearestDist = &d
			nearestLoc = loc
		}

		if dist <= float64(loc.RadiusMeters) {
			if matchedDist == nil || dist < *matchedDist {
				d := dist
				matchedDist = &d
				matchedLoc = loc
			}
		}
	}

	target := matchedLoc
	if target == nil {
		target = nearestLoc
	}

	var maxAcc *int
	accuracyExceeded := false
	if target != nil {
		maxAcc = target.MaxAccuracyMeters
		if accuracy != nil && maxAcc != nil && *maxAcc > 0 && *accuracy > float64(*maxAcc) {
			accuracyExceeded = true
		}
	}

	return GPSMatchResult{
		HasLocations:      true,
		Matched:           matchedLoc != nil && !accuracyExceeded,
		InRadius:          matchedLoc != nil,
		AccuracyExceeded:  accuracyExceeded,
		MaxAccuracyMeters: maxAcc,
		Location:          matchedLoc,
		Distance:          matchedDist,
		NearestLocation:   nearestLoc,
		NearestDistance:   nearestDist,
	}
}

func BuildSignature(secret, payload string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *Service) GetStaffDashboard(ctx context.Context, userID uint) (*DashboardResponse, error) {
	now := utils.Now()
	today := now.Format("2006-01-02")
	dayOfWeek := int(now.Weekday())

	user, err := s.repo.FindStaffByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if err := s.repo.DeleteTemporaryAbsenceNotesToday(ctx, userID, today); err != nil {
		return nil, err
	}

	rawAttendances, err := s.repo.ListTodayAttendances(ctx, userID, today)
	if err != nil {
		return nil, err
	}

	var scheduleDay *WorkScheduleDay
	if user.WorkScheduleID != nil {
		scheduleDay, err = s.repo.FindWorkScheduleDay(ctx, *user.WorkScheduleID, dayOfWeek)
		if err != nil {
			return nil, err
		}
	}

	reminder, err := s.repo.FindLatestActiveReminder(ctx)
	if err != nil {
		return nil, err
	}

	locations, err := s.repo.ListActiveOfficeLocations(ctx)
	if err != nil {
		return nil, err
	}

	isLocalMode, err := s.repo.GetSettingBool(ctx, SettingLocalMode)
	if err != nil {
		return nil, err
	}
	wfhRaw, err := s.repo.GetSettingBool(ctx, SettingWFHMode)
	if err != nil {
		return nil, err
	}
	isWFHMode := !isLocalMode && wfhRaw

	// Separate absence record vs actual attendance entries
	var absenceRecord *AbsenceRecordDTO
	actualRows := make([]Attendance, 0, len(rawAttendances))
	for _, item := range rawAttendances {
		if item.AttendanceTime == nil {
			note := ""
			if item.Note != nil {
				note = *item.Note
			}
			lowerNote := strings.ToLower(note)
			if !strings.Contains(lowerNote, "pulang cepat") && !strings.Contains(lowerNote, "datang terlambat") {
				if absenceRecord == nil {
					absenceRecord = parseAbsenceRecord(note)
				}
			}
		} else {
			actualRows = append(actualRows, item)
		}
	}

	entries := formatAttendanceEntries(actualRows, scheduleDay, today, now.Location())

	cooldownSeconds := 0
	nextAction := "checkin"
	needsEarlyCheckoutNote := false

	if len(actualRows) > 0 {
		nextAction = "checkout"
		latest := actualRows[len(actualRows)-1]
		if latest.AttendanceTime != nil {
			latestLocal := latest.AttendanceTime.In(now.Location())
			diff := int(now.Sub(latestLocal).Seconds())
			if diff >= 0 && diff < 300 {
				cooldownSeconds = 300 - diff
			}
		}
		if scheduleDay != nil && scheduleDay.IsWorkday && scheduleDay.CheckOutTime != "" {
			if schedOut, parseErr := parseDateTimeOnDay(today, scheduleDay.CheckOutTime, now.Location()); parseErr == nil {
				if now.Before(schedOut) {
					needsEarlyCheckoutNote = true
				}
			}
		}
	}

	// WFH window check
	timeRestricted := false
	var timeRestrictionReason *string
	var wfhWindowStart, wfhWindowEnd *string
	if isWFHMode {
		if dayOfWeek == 0 {
			timeRestricted = true
			r := "Hari Minggu Libur"
			timeRestrictionReason = &r
		} else if user.WorkScheduleID != nil && scheduleDay != nil {
			if !scheduleDay.IsWorkday {
				timeRestricted = true
				r := "Bukan Hari Kerja"
				timeRestrictionReason = &r
			} else if scheduleDay.CheckInTime != "" && scheduleDay.CheckOutTime != "" {
				inTime, errIn := parseDateTimeOnDay(today, scheduleDay.CheckInTime, now.Location())
				outTime, errOut := parseDateTimeOnDay(today, scheduleDay.CheckOutTime, now.Location())
				if errIn == nil && errOut == nil {
					ws := inTime.Add(-15 * time.Minute)
					we := outTime.Add(15 * time.Minute)
					wsStr := ws.Format("15:04")
					weStr := we.Format("15:04")
					wfhWindowStart = &wsStr
					wfhWindowEnd = &weStr

					if now.Before(ws) {
						timeRestricted = true
						r := "Dibuka Pukul " + wsStr
						timeRestrictionReason = &r
					} else if now.After(we) {
						timeRestricted = true
						r := "Presensi Ditutup"
						timeRestrictionReason = &r
					}
				}
			}
		}
	}

	// Approved early leave & late arrival today for current user
	var approvedEarly *ApprovedLeaveNoticeDTO
	if item, findErr := s.repo.FindApprovedLeaveItemForUserToday(ctx, userID, CategoryIzinPulangCepat, today); findErr == nil && item != nil {
		reason := "Izin Pulang Lebih Awal"
		if item.LeaveRequest != nil && strings.TrimSpace(item.LeaveRequest.Reason) != "" {
			reason = item.LeaveRequest.Reason
		}
		approvedEarly = &ApprovedLeaveNoticeDTO{Category: item.Category, Reason: reason}
		if needsEarlyCheckoutNote {
			needsEarlyCheckoutNote = false // auto-filled by approved early leave
		}
	}

	var approvedLate *ApprovedLeaveNoticeDTO
	if item, findErr := s.repo.FindApprovedLeaveItemForUserToday(ctx, userID, CategoryIzinDatangTelat, today); findErr == nil && item != nil {
		reason := "Izin Datang Terlambat"
		if item.LeaveRequest != nil && strings.TrimSpace(item.LeaveRequest.Reason) != "" {
			reason = item.LeaveRequest.Reason
		}
		approvedLate = &ApprovedLeaveNoticeDTO{Category: item.Category, Reason: reason}
	}

	absentStaff, err := s.buildAbsentStaffToday(ctx, userID, today)
	if err != nil {
		return nil, err
	}

	var schedDTO *ScheduleDTO
	if scheduleDay != nil {
		schedDTO = &ScheduleDTO{
			CheckInTime:  scheduleDay.CheckInTime,
			CheckOutTime: scheduleDay.CheckOutTime,
			IsWorkday:    scheduleDay.IsWorkday.Bool(),
		}
	}

	return &DashboardResponse{
		Today:                    today,
		ServerTime:               now.Format(time.RFC3339),
		IsLocalMode:              isLocalMode,
		IsWFHMode:                isWFHMode,
		BypassGPS:                isLocalMode || isWFHMode,
		TimeRestricted:           timeRestricted,
		TimeRestrictionReason:    timeRestrictionReason,
		WFHWindowStart:           wfhWindowStart,
		WFHWindowEnd:             wfhWindowEnd,
		CooldownSeconds:          cooldownSeconds,
		NextAction:               nextAction,
		NeedsEarlyCheckoutNote:   needsEarlyCheckoutNote,
		Schedule:                 schedDTO,
		Reminder:                 reminder,
		AbsenceRecord:            absenceRecord,
		ApprovedEarlyLeaveToday:  approvedEarly,
		ApprovedLateArrivalToday: approvedLate,
		Attendances:              entries,
		OfficeLocations:          locations,
		AbsentStaffToday:         absentStaff,
	}, nil
}

func (s *Service) StorePresensi(ctx context.Context, userID uint, input StoreInput) (*StoreResult, error) {
	now := utils.Now()
	today := now.Format("2006-01-02")
	dayOfWeek := int(now.Weekday())

	user, err := s.repo.FindStaffByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	latest, err := s.repo.FindLatestActualToday(ctx, userID, today)
	if err != nil {
		return nil, err
	}

	if err := s.repo.DeleteTemporaryAbsenceNotesToday(ctx, userID, today); err != nil {
		return nil, err
	}

	blocked, err := s.repo.HasBlockingAbsenceToday(ctx, userID, today)
	if err != nil {
		return nil, err
	}
	if blocked {
		return nil, &ValidationError{Message: "Anda telah dicatat tidak masuk atau On Duty (Sakit/Izin/On Duty) hari ini oleh HRD."}
	}

	if latest != nil && latest.AttendanceTime != nil {
		latestLocal := latest.AttendanceTime.In(now.Location())
		if int(now.Sub(latestLocal).Minutes()) < 5 {
			return nil, &ValidationError{Message: "Anda baru saja melakukan presensi. Silakan tunggu 5 menit sebelum melakukan presensi kembali."}
		}
	}

	var scheduleDay *WorkScheduleDay
	if user.WorkScheduleID != nil {
		scheduleDay, err = s.repo.FindWorkScheduleDay(ctx, *user.WorkScheduleID, dayOfWeek)
		if err != nil {
			return nil, err
		}
	}

	isLocalMode, err := s.repo.GetSettingBool(ctx, SettingLocalMode)
	if err != nil {
		return nil, err
	}
	wfhRaw, err := s.repo.GetSettingBool(ctx, SettingWFHMode)
	if err != nil {
		return nil, err
	}
	isWFHMode := !isLocalMode && wfhRaw

	var latPtr, lngPtr, accPtr, distPtr *float64
	var locationName string

	if isLocalMode {
		locationName = "Mode Local"
	} else if isWFHMode {
		if dayOfWeek == 0 {
			return nil, &ValidationError{Message: "Hari Minggu adalah hari libur. Presensi tidak tersedia."}
		}
		if user.WorkScheduleID != nil && scheduleDay != nil {
			if !scheduleDay.IsWorkday {
				return nil, &ValidationError{Message: "Hari ini bukan jadwal kerja Anda. Presensi tidak tersedia."}
			}
			if scheduleDay.CheckInTime != "" && scheduleDay.CheckOutTime != "" {
				inTime, errIn := parseDateTimeOnDay(today, scheduleDay.CheckInTime, now.Location())
				outTime, errOut := parseDateTimeOnDay(today, scheduleDay.CheckOutTime, now.Location())
				if errIn == nil && errOut == nil {
					ws := inTime.Add(-15 * time.Minute)
					we := outTime.Add(15 * time.Minute)
					if now.Before(ws) {
						return nil, &ValidationError{
							Message: fmt.Sprintf("Presensi belum dibuka. Presensi hari ini dibuka mulai pukul %s WITA (15 menit sebelum jadwal masuk).", ws.Format("15:04")),
						}
					}
					if now.After(we) {
						return nil, &ValidationError{
							Message: fmt.Sprintf("Presensi hari ini telah ditutup pada pukul %s WITA (15 menit setelah jadwal pulang).", we.Format("15:04")),
						}
					}
				}
			}
		}
		locationName = "Mode WFH"
	} else {
		if input.Latitude == nil || input.Longitude == nil {
			return nil, &ValidationError{Message: "Lokasi GPS tidak terdeteksi. Pastikan izin lokasi browser aktif lalu coba lagi."}
		}
		lat := *input.Latitude
		lng := *input.Longitude
		if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
			return nil, &ValidationError{Message: "Koordinat GPS tidak valid."}
		}
		if input.Accuracy != nil && *input.Accuracy < 0 {
			return nil, &ValidationError{Message: "Nilai akurasi GPS tidak valid."}
		}

		locations, err := s.repo.ListActiveOfficeLocations(ctx)
		if err != nil {
			return nil, err
		}

		gpsCheck := MatchActiveLocation(locations, lat, lng, input.Accuracy)
		if !gpsCheck.HasLocations {
			return nil, &ValidationError{Message: "Titik lokasi GPS kantor belum dikonfigurasi oleh Administrator."}
		}
		if gpsCheck.AccuracyExceeded && input.Accuracy != nil && gpsCheck.MaxAccuracyMeters != nil {
			return nil, &ValidationError{
				Message: fmt.Sprintf("Akurasi sinyal GPS terlalu rendah (±%d m, maksimal ±%d m). Silakan perbarui lokasi GPS dengan akurasi tinggi.", int(math.Round(*input.Accuracy)), *gpsCheck.MaxAccuracyMeters),
			}
		}
		if !gpsCheck.Matched || gpsCheck.Location == nil {
			locName := "kantor"
			maxRadius := 0
			nearestDist := 0
			if gpsCheck.NearestLocation != nil {
				locName = gpsCheck.NearestLocation.Name
				maxRadius = gpsCheck.NearestLocation.RadiusMeters
			}
			if gpsCheck.NearestDistance != nil {
				nearestDist = int(math.Round(*gpsCheck.NearestDistance))
			}
			return nil, &ValidationError{
				Message: fmt.Sprintf("Anda berada di luar radius lokasi %s (±%d m dari batas maksimal %d m).", locName, nearestDist, maxRadius),
			}
		}

		locationName = gpsCheck.Location.Name
		latPtr = &lat
		lngPtr = &lng
		accPtr = input.Accuracy
		distPtr = gpsCheck.Distance
	}

	note := strings.TrimSpace(input.Note)
	isEarlyCheckout := false
	if latest != nil && scheduleDay != nil && scheduleDay.IsWorkday && scheduleDay.CheckOutTime != "" {
		if schedOut, parseErr := parseDateTimeOnDay(today, scheduleDay.CheckOutTime, now.Location()); parseErr == nil {
			if now.Before(schedOut) {
				isEarlyCheckout = true
			}
		}
	}

	if isEarlyCheckout {
		if note == "" {
			if approvedEarly, findErr := s.repo.FindApprovedLeaveItemForUserToday(ctx, userID, CategoryIzinPulangCepat, today); findErr == nil && approvedEarly != nil {
				earlyReason := "Disetujui Leader"
				if approvedEarly.LeaveRequest != nil && strings.TrimSpace(approvedEarly.LeaveRequest.Reason) != "" {
					earlyReason = approvedEarly.LeaveRequest.Reason
				}
				note = "Izin Pulang Cepat: " + earlyReason
			}
		}

		if note == "" {
			return nil, &ValidationError{Message: "Anda melakukan presensi pulang sebelum jam kerja berakhir. Silakan tuliskan alasan Anda.", Code: "EARLY_CHECKOUT_NOTE_REQUIRED"}
		}
		if len([]rune(note)) < 5 {
			return nil, &ValidationError{Message: "Alasan pulang cepat minimal 5 karakter.", Code: "EARLY_CHECKOUT_NOTE_REQUIRED"}
		}
		if len([]rune(note)) > 1000 {
			return nil, &ValidationError{Message: "Alasan pulang cepat maksimal 1000 karakter.", Code: "EARLY_CHECKOUT_NOTE_REQUIRED"}
		}
	}

	dateTimeStr := now.Format("2006-01-02 15:04:05")
	var payload string
	if isLocalMode {
		payload = fmt.Sprintf("user_id:%d|attendance_date:%s|attendance_time:%s|mode:local|signed_at:%s", userID, today, dateTimeStr, dateTimeStr)
	} else if isWFHMode {
		payload = fmt.Sprintf("user_id:%d|attendance_date:%s|attendance_time:%s|mode:wfh|signed_at:%s", userID, today, dateTimeStr, dateTimeStr)
	} else {
		latStr := strconv.FormatFloat(*latPtr, 'f', -1, 64)
		lngStr := strconv.FormatFloat(*lngPtr, 'f', -1, 64)
		payload = fmt.Sprintf("user_id:%d|attendance_date:%s|attendance_time:%s|lat:%s|lng:%s|signed_at:%s", userID, today, dateTimeStr, latStr, lngStr, dateTimeStr)
	}

	signature := BuildSignature(s.attendanceSecretKey, payload)

	alreadyCheckedInToday, err := s.repo.HasCheckedInToday(ctx, userID, today)
	if err != nil {
		return nil, err
	}

	attendanceDateOnly := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var notePtr *string
	if note != "" {
		notePtr = &note
	}
	var ipPtr, devPtr *string
	if input.IPAddress != "" {
		ipPtr = &input.IPAddress
	}
	if input.UserAgent != "" {
		devPtr = &input.UserAgent
	}

	record := &Attendance{
		UserID:           userID,
		AttendanceDate:   attendanceDateOnly,
		AttendanceTime:   &now,
		IPAddress:        ipPtr,
		LocationName:     &locationName,
		Latitude:         latPtr,
		Longitude:        lngPtr,
		LocationAccuracy: accPtr,
		DistanceMeters:   distPtr,
		Device:           devPtr,
		Note:             notePtr,
		Signature:        &signature,
		SignedAt:         &now,
	}

	if err := s.repo.CreateAttendance(ctx, record); err != nil {
		return nil, err
	}

	var medal *MedalDTO
	if !alreadyCheckedInToday {
		top3, err := s.repo.FindTop3CheckInsToday(ctx, today)
		if err == nil {
			for idx, entry := range top3 {
				if entry.UserID == userID && entry.FirstID == record.ID {
					medal = &MedalDTO{
						Rank: idx + 1,
						Time: now.Format("15:04:05") + " WITA",
					}
					break
				}
			}
		}
	}

	return &StoreResult{
		Message: "Presensi berhasil dicatat!",
		Medal:   medal,
	}, nil
}

func (s *Service) buildAbsentStaffToday(ctx context.Context, currentUserID uint, today string) ([]AbsentStaffTodayDTO, error) {
	users, err := s.repo.ListActiveUsers(ctx)
	if err != nil {
		return nil, err
	}
	leaveItems, err := s.repo.ListApprovedLeaveItemsToday(ctx, today)
	if err != nil {
		return nil, err
	}

	itemsByUser := make(map[uint]LeaveRequestItem)
	for _, item := range leaveItems {
		if item.LeaveRequest == nil {
			continue
		}
		if _, exists := itemsByUser[item.LeaveRequest.UserID]; !exists {
			itemsByUser[item.LeaveRequest.UserID] = item
		}
	}

	result := make([]AbsentStaffTodayDTO, 0)
	for _, u := range users {
		item, ok := itemsByUser[u.ID]
		if !ok || item.LeaveRequest == nil {
			continue
		}

		reason := item.LeaveRequest.Reason
		var category, badgeType, note string
		switch item.Category {
		case CategorySakit:
			category = "Sakit"
			badgeType = "sakit"
			note = fallbackText(reason, "Izin Sakit")
		case CategoryTukarPH:
			category = "Tukar PH"
			badgeType = "tukar_ph"
			itemNote := ""
			if item.Note != nil {
				itemNote = *item.Note
			}
			note = fallbackText(itemNote, fallbackText(reason, "Tukar Libur PH"))
		case CategoryIzinPulangCepat:
			category = "Izin Pulang Cepat"
			badgeType = "izin"
			note = fallbackText(reason, "Izin Pulang Cepat") + " (Izin Pulang Lebih Awal)"
		case CategoryIzinDatangTelat:
			category = "Izin Datang Terlambat"
			badgeType = "izin"
			note = fallbackText(reason, "Izin Datang Terlambat") + " (Izin Datang Terlambat)"
		case CategoryIzinTinggalTugas:
			category = "Izin"
			badgeType = "izin"
			note = fallbackText(reason, "Izin Pribadi")
		default:
			category = "Cuti"
			badgeType = "cuti"
			note = fallbackText(reason, "Cuti")
		}

		deptName := "Tanpa Departemen"
		if u.Department != nil {
			deptName = u.Department.Name
		}
		posName := "Staff"
		if u.Position != nil {
			posName = u.Position.Name
		}

		result = append(result, AbsentStaffTodayDTO{
			ID:         u.ID,
			Name:       u.Name,
			Department: deptName,
			Position:   posName,
			Category:   category,
			BadgeType:  badgeType,
			Note:       note,
			UntilDate:  item.EndDate.Format("02 Jan 2006"),
			IsMe:       u.ID == currentUserID,
		})
	}
	return result, nil
}

func formatAttendanceEntries(rows []Attendance, sched *WorkScheduleDay, today string, loc *time.Location) []AttendanceEntryDTO {
	out := make([]AttendanceEntryDTO, 0, len(rows))
	total := len(rows)

	for i, att := range rows {
		if att.AttendanceTime == nil {
			continue
		}
		attLocal := att.AttendanceTime.In(loc)

		label := "Presensi (Riwayat)"
		if i == 0 {
			label = "Presensi Masuk"
		} else if i == total-1 {
			label = "Presensi Pulang"
		}

		status := "Tepat Waktu"
		if i == 0 {
			if sched != nil && sched.CheckInTime != "" {
				if schedIn, err := parseDateTimeOnDay(today, sched.CheckInTime, loc); err == nil {
					if attLocal.After(schedIn) {
						status = "Terlambat"
					}
				}
			}
		} else {
			targetOut := "17:00:00"
			if sched != nil && sched.IsWorkday && sched.CheckOutTime != "" {
				targetOut = sched.CheckOutTime
			}
			if schedOut, err := parseDateTimeOnDay(today, targetOut, loc); err == nil {
				attHHMM := attLocal.Format("15:04")
				outHHMM := schedOut.Format("15:04")
				schedMinuteStart := time.Date(schedOut.Year(), schedOut.Month(), schedOut.Day(), schedOut.Hour(), schedOut.Minute(), 0, 0, loc)
				if attHHMM == outHHMM {
					status = "Tepat Waktu"
				} else if attLocal.Before(schedMinuteStart) {
					status = "Lebih Awal"
				} else {
					status = "Lembur"
				}
			}
		}

		out = append(out, AttendanceEntryDTO{
			ID:           att.ID,
			Time:         attLocal.Format("15:04") + " WITA",
			TimeFull:     attLocal.Format("15:04:05"),
			Label:        label,
			Status:       status,
			LocationName: att.LocationName,
			Note:         att.Note,
		})
	}
	return out
}

func parseAbsenceRecord(note string) *AbsenceRecordDTO {
	allowedTypes := []string{"Sakit", "Izin", "On Duty", "Cuti", "Public Holiday", "Tukar PH"}
	noteType := "Alpa"
	firstPart := strings.TrimSpace(strings.Split(note, ":")[0])
	matched := false
	for _, t := range allowedTypes {
		if firstPart == t {
			noteType = t
			matched = true
			break
		}
	}
	if !matched {
		lowerNote := strings.ToLower(note)
		for _, t := range allowedTypes {
			if strings.HasPrefix(lowerNote, strings.ToLower(t)) {
				noteType = t
				break
			}
		}
	}

	titles := map[string][2]string{
		"On Duty":        {"Dinas Luar (On Duty)", "Tugas Kerja"},
		"Cuti":           {"Cuti Kerja", "Izin Resmi"},
		"Public Holiday": {"Hari Libur Nasional", "Libur Resmi"},
		"Tukar PH":       {"Tukar Public Holiday", "Tukar Libur"},
		"Sakit":          {"Izin Sakit", "Keterangan Sakit"},
		"Izin":           {"Izin Tidak Masuk", "Izin Resmi"},
	}

	info, ok := titles[noteType]
	if !ok {
		info = [2]string{"Tercatat Tidak Masuk", "Status Hari Ini"}
	}

	return &AbsenceRecordDTO{
		Type:  noteType,
		Title: info[0],
		Badge: info[1],
		Note:  note,
	}
}

func parseDateTimeOnDay(day, timeStr string, loc *time.Location) (time.Time, error) {
	layout := "2006-01-02 15:04:05"
	if len(strings.TrimSpace(timeStr)) == 5 {
		layout = "2006-01-02 15:04"
	}
	return time.ParseInLocation(layout, day+" "+strings.TrimSpace(timeStr), loc)
}

func fallbackText(primary, fallback string) string {
	if strings.TrimSpace(primary) != "" {
		return primary
	}
	return fallback
}
