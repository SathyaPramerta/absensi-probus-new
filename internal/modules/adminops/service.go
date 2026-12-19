package adminops

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/probus/absensi-probus-v2/pkg/utils"
	"github.com/xuri/excelize/v2"
)

var allowedAbsenceTypes = map[string]bool{
	"Sakit":          true,
	"Izin":           true,
	"On Duty":        true,
	"Cuti":           true,
	"Public Holiday": true,
	"Tukar PH":       true,
}

type ValidationError struct {
	Status  int
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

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

// --- Dashboard ---

type TodayAttendanceDTO struct {
	Name       string `json:"name"`
	Department string `json:"department"`
	CheckIn    string `json:"check_in"`
	CheckOut   string `json:"check_out"`
	Status     string `json:"status"`
}

type TopStaffDTO struct {
	UserID                 uint    `json:"user_id"`
	Name                   string  `json:"name"`
	Department             string  `json:"department"`
	TotalScheduledWorkdays int     `json:"total_scheduled_workdays"`
	ApprovedLeaveCount     int     `json:"approved_leave_count"`
	TotalPresent           int     `json:"total_present"`
	LateCount              int     `json:"late_count"`
	OnTimeCount            int     `json:"on_time_count"`
	OnTimeRate             float64 `json:"on_time_rate"`
	TotalLateSeconds       int     `json:"total_late_seconds"`
	TotalLateText          string  `json:"total_late_text"`
	TotalEarlySeconds      int     `json:"total_early_seconds"`
	TotalEarlyText         string  `json:"total_early_text"`
}

type DashboardResponse struct {
	StartDate       string               `json:"start_date"`
	EndDate         string               `json:"end_date"`
	TopStartDate    string               `json:"top_start_date"`
	TopEndDate      string               `json:"top_end_date"`
	ChartLabels     []string             `json:"chart_labels"`
	OnTimeData      []float64            `json:"on_time_data"`
	LateData        []float64            `json:"late_data"`
	AbsentData      []float64            `json:"absent_data"`
	CurrentMonthKPI float64              `json:"current_month_kpi"`
	LastMonthKPI    float64              `json:"last_month_kpi"`
	KPIChange       float64              `json:"kpi_change"`
	MonthlyKPIs     []*float64           `json:"monthly_kpis"`
	MonthLabels     []string             `json:"month_labels"`
	AttendanceToday []TodayAttendanceDTO `json:"attendance_today"`
	TopStaff        []TopStaffDTO        `json:"top_staff"`
}

type schedSlot struct {
	IsWorkday    bool
	CheckInTime  string
	CheckOutTime string
}

type attMem struct {
	ID      uint
	TimeStr string
	HasTime bool
	Note    string
}

func (s *Service) GetDashboard(ctx context.Context, startDateStr, endDateStr, topStartStr, topEndStr string) (*DashboardResponse, error) {
	now := utils.Now()
	loc := utils.Location()
	today := dateOnly(now)
	todayStr := today.Format("2006-01-02")

	start, errS := parseDateOrDefault(startDateStr, today.AddDate(0, 0, -6), loc)
	if errS != nil {
		start = today.AddDate(0, 0, -6)
	}
	end, errE := parseDateOrDefault(endDateStr, today, loc)
	if errE != nil {
		end = today
	}
	if int(end.Sub(start).Hours()/24) > 31 {
		start = end.AddDate(0, 0, -30)
	}

	firstOfMonth := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, loc)
	topStart, errTS := parseDateOrDefault(topStartStr, firstOfMonth, loc)
	if errTS != nil {
		topStart = firstOfMonth
	}
	topEnd, errTE := parseDateOrDefault(topEndStr, today, loc)
	if errTE != nil {
		topEnd = today
	}
	if int(topEnd.Sub(topStart).Hours()/24) > 180 {
		topStart = topEnd.AddDate(0, 0, -180)
	}

	currentYear := today.Year()
	currentMonth := int(today.Month())
	startOfYear := time.Date(currentYear, 1, 1, 0, 0, 0, 0, loc)

	users, err := s.repo.ListActiveUsersForDashboard(ctx)
	if err != nil {
		return nil, err
	}

	userSchedules := make(map[uint]map[int]schedSlot, len(users))
	for _, u := range users {
		m := make(map[int]schedSlot)
		if u.WorkSchedule != nil {
			for _, d := range u.WorkSchedule.Days {
				m[int(d.DayOfWeek)] = schedSlot{
					IsWorkday:    d.IsWorkday.Bool(),
					CheckInTime:  d.CheckInTime,
					CheckOutTime: d.CheckOutTime,
				}
			}
		}
		userSchedules[u.ID] = m
	}

	globalMin := minDateStr(start.Format("2006-01-02"), topStart.Format("2006-01-02"), startOfYear.Format("2006-01-02"))
	globalMax := maxDateStr(end.Format("2006-01-02"), topEnd.Format("2006-01-02"), todayStr)

	allAtts, err := s.repo.ListAttendancesBetween(ctx, globalMin, globalMax)
	if err != nil {
		return nil, err
	}

	attsByDateUser := make(map[string]map[uint][]attMem)
	for _, att := range allAtts {
		dStr := att.AttendanceDate.Format("2006-01-02")
		if attsByDateUser[dStr] == nil {
			attsByDateUser[dStr] = make(map[uint][]attMem)
		}
		item := attMem{ID: att.ID}
		if att.AttendanceTime != nil {
			item.HasTime = true
			item.TimeStr = att.AttendanceTime.In(loc).Format("15:04:05")
		}
		if att.Note != nil {
			item.Note = *att.Note
		}
		attsByDateUser[dStr][att.UserID] = append(attsByDateUser[dStr][att.UserID], item)
	}

	// Chart data
	chartLabels := make([]string, 0)
	onTimeData := make([]float64, 0)
	lateData := make([]float64, 0)
	absentData := make([]float64, 0)

	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dStr := d.Format("2006-01-02")
		dow := int(d.Weekday())
		chartLabels = append(chartLabels, d.Format("Mon, 02 Jan"))

		expectedCount, onTimeCount, lateCount := 0, 0, 0
		for _, u := range users {
			slot, ok := userSchedules[u.ID][dow]
			if !ok || !slot.IsWorkday {
				continue
			}
			expectedCount++
			for _, item := range attsByDateUser[dStr][u.ID] {
				if item.HasTime {
					if slot.CheckInTime != "" && item.TimeStr > slot.CheckInTime {
						lateCount++
					} else {
						onTimeCount++
					}
					break
				}
			}
		}

		if expectedCount == 0 {
			onTimeData = append(onTimeData, 0)
			lateData = append(lateData, 0)
			absentData = append(absentData, 0)
			continue
		}
		absentCount := expectedCount - onTimeCount - lateCount
		if absentCount < 0 {
			absentCount = 0
		}
		onTimeData = append(onTimeData, round1(float64(onTimeCount)/float64(expectedCount)*100))
		lateData = append(lateData, round1(float64(lateCount)/float64(expectedCount)*100))
		absentData = append(absentData, round1(float64(absentCount)/float64(expectedCount)*100))
	}

	// Monthly KPIs
	monthLabels := []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Ags", "Sep", "Okt", "Nov", "Des"}
	monthlyKPIs := make([]*float64, 12)
	for m := 1; m <= 12; m++ {
		if m > currentMonth {
			monthlyKPIs[m-1] = nil
			continue
		}
		mStart := time.Date(currentYear, time.Month(m), 1, 0, 0, 0, 0, loc)
		mEnd := mStart.AddDate(0, 1, -1)
		if m == currentMonth {
			mEnd = today
		}
		totalExpected, totalOnTime := 0, 0
		for d := mStart; !d.After(mEnd); d = d.AddDate(0, 0, 1) {
			dStr := d.Format("2006-01-02")
			dow := int(d.Weekday())
			for _, u := range users {
				slot, ok := userSchedules[u.ID][dow]
				if !ok || !slot.IsWorkday {
					continue
				}
				totalExpected++
				for _, item := range attsByDateUser[dStr][u.ID] {
					if item.HasTime {
						if slot.CheckInTime != "" && item.TimeStr <= slot.CheckInTime {
							totalOnTime++
						}
						break
					}
				}
			}
		}
		val := 0.0
		if totalExpected > 0 {
			val = round2(float64(totalOnTime) / float64(totalExpected) * 100)
		}
		monthlyKPIs[m-1] = &val
	}

	currentKPI := 0.0
	if monthlyKPIs[currentMonth-1] != nil {
		currentKPI = *monthlyKPIs[currentMonth-1]
	}
	lastKPI := 0.0
	if currentMonth > 1 && monthlyKPIs[currentMonth-2] != nil {
		lastKPI = *monthlyKPIs[currentMonth-2]
	}
	kpiChange := round2(currentKPI - lastKPI)

	// Attendance Today
	allowedLeaveTypes := []string{"Sakit", "Izin", "On Duty", "Cuti", "Public Holiday", "Tukar PH"}
	attToday := make([]TodayAttendanceDTO, 0, len(users))
	for _, u := range users {
		deptName := "-"
		if u.Department != nil {
			deptName = u.Department.Name
		}
		uAtts := attsByDateUser[todayStr][u.ID]
		actualTimes := make([]string, 0)
		var absNote string
		for _, item := range uAtts {
			if item.HasTime {
				actualTimes = append(actualTimes, item.TimeStr[:5])
			} else if absNote == "" && item.Note != "" {
				absNote = item.Note
			}
		}

		checkIn, checkOut, status := "-", "-", "Absent"
		if len(actualTimes) > 0 {
			status = "Present"
			checkIn = actualTimes[0]
			if len(actualTimes) > 1 {
				checkOut = actualTimes[len(actualTimes)-1]
			}
		} else if absNote != "" {
			status = matchAbsenceType(absNote, allowedLeaveTypes, "Absent")
		}

		attToday = append(attToday, TodayAttendanceDTO{
			Name:       u.Name,
			Department: deptName,
			CheckIn:    checkIn,
			CheckOut:   checkOut,
			Status:     status,
		})
	}

	// Top Staff
	type topDate struct {
		dateStr string
		dow     int
	}
	topDates := make([]topDate, 0)
	for d := topStart; !d.After(topEnd); d = d.AddDate(0, 0, 1) {
		if d.After(today) {
			continue
		}
		topDates = append(topDates, topDate{dateStr: d.Format("2006-01-02"), dow: int(d.Weekday())})
	}

	topStaff := make([]TopStaffDTO, 0, len(users))
	for _, u := range users {
		deptName := "-"
		if u.Department != nil {
			deptName = u.Department.Name
		}
		sched := userSchedules[u.ID]
		totalScheduled := 0
		for _, td := range topDates {
			if sDay, ok := sched[td.dow]; ok && sDay.IsWorkday {
				totalScheduled++
			}
		}

		totalPresent, approvedLeave, lateCount, totalLateSec, totalEarlySec := 0, 0, 0, 0, 0
		for _, td := range topDates {
			sDay, hasSched := sched[td.dow]
			dayAtts := attsByDateUser[td.dateStr][u.ID]
			if len(dayAtts) == 0 {
				continue
			}

			var firstActual *attMem
			var absNote string
			for i := range dayAtts {
				if dayAtts[i].HasTime {
					if firstActual == nil {
						firstActual = &dayAtts[i]
					}
				} else if absNote == "" && dayAtts[i].Note != "" {
					absNote = dayAtts[i].Note
				}
			}

			if firstActual != nil {
				totalPresent++
				if hasSched && sDay.IsWorkday && sDay.CheckInTime != "" {
					diff := timeStringSeconds(firstActual.TimeStr) - timeStringSeconds(sDay.CheckInTime)
					if diff > 0 {
						lateCount++
						totalLateSec += diff
					} else {
						totalEarlySec += -diff
					}
				}
			} else if absNote != "" {
				if matchAbsenceType(absNote, allowedLeaveTypes, "") != "" {
					approvedLeave++
				}
			}
		}

		onTimeCount := totalPresent - lateCount
		if onTimeCount < 0 {
			onTimeCount = 0
		}
		effectiveSched := totalScheduled - approvedLeave
		if effectiveSched < 0 {
			effectiveSched = 0
		}
		denom := totalScheduled
		if totalPresent > 0 && totalPresent > effectiveSched {
			denom = totalPresent
		} else if totalPresent > 0 {
			denom = effectiveSched
		}
		onTimeRate := 0.0
		if denom > 0 {
			onTimeRate = math.Min(100.0, round1(float64(onTimeCount)/float64(denom)*100))
		}

		topStaff = append(topStaff, TopStaffDTO{
			UserID:                 u.ID,
			Name:                   u.Name,
			Department:             deptName,
			TotalScheduledWorkdays: totalScheduled,
			ApprovedLeaveCount:     approvedLeave,
			TotalPresent:           totalPresent,
			LateCount:              lateCount,
			OnTimeCount:            onTimeCount,
			OnTimeRate:             onTimeRate,
			TotalLateSeconds:       totalLateSec,
			TotalLateText:          formatDurationShort(totalLateSec),
			TotalEarlySeconds:      totalEarlySec,
			TotalEarlyText:         formatDurationShort(totalEarlySec),
		})
	}

	sort.SliceStable(topStaff, func(i, j int) bool {
		a, b := topStaff[i], topStaff[j]
		if a.OnTimeRate != b.OnTimeRate {
			return a.OnTimeRate > b.OnTimeRate
		}
		if a.TotalLateSeconds != b.TotalLateSeconds {
			return a.TotalLateSeconds < b.TotalLateSeconds
		}
		if a.TotalEarlySeconds != b.TotalEarlySeconds {
			return a.TotalEarlySeconds > b.TotalEarlySeconds
		}
		return a.TotalPresent > b.TotalPresent
	})

	return &DashboardResponse{
		StartDate:       start.Format("2006-01-02"),
		EndDate:         end.Format("2006-01-02"),
		TopStartDate:    topStart.Format("2006-01-02"),
		TopEndDate:      topEnd.Format("2006-01-02"),
		ChartLabels:     chartLabels,
		OnTimeData:      onTimeData,
		LateData:        lateData,
		AbsentData:      absentData,
		CurrentMonthKPI: currentKPI,
		LastMonthKPI:    lastKPI,
		KPIChange:       kpiChange,
		MonthlyKPIs:     monthlyKPIs,
		MonthLabels:     monthLabels,
		AttendanceToday: attToday,
		TopStaff:        topStaff,
	}, nil
}

// --- Admin Attendances Recap & Adjustments ---

type AttendanceRowDTO struct {
	ID                *uint    `json:"id"`
	CheckoutID        *uint    `json:"checkout_id"`
	UserID            uint     `json:"user_id"`
	Date              string   `json:"date"`
	DateFormatted     string   `json:"date_formatted"`
	IsSunday          bool     `json:"is_sunday"`
	IsAbsence         bool     `json:"is_absence"`
	HasRecord         bool     `json:"has_record"`
	InTime            string   `json:"in_time"`
	OutTime           string   `json:"out_time"`
	Tardiness         string   `json:"tardiness"`
	TardinessSeconds  int      `json:"tardiness_seconds"`
	Overtime          string   `json:"overtime"`
	OvertimeSeconds   int      `json:"overtime_seconds"`
	Note              string   `json:"note"`
	CheckoutNote      *string  `json:"checkout_note"`
	DisplayNote       string   `json:"display_note"`
	LocationSummary   string   `json:"location_summary"`
	InLocation        string   `json:"in_location"`
	InLocationLat     *float64 `json:"in_location_lat"`
	InLocationLng     *float64 `json:"in_location_lng"`
	OutLocation       string   `json:"out_location"`
	OutLocationLat    *float64 `json:"out_location_lat"`
	OutLocationLng    *float64 `json:"out_location_lng"`
	CanAdjustCheckin  bool     `json:"can_adjust_checkin"`
	CanAdjustCheckout bool     `json:"can_adjust_checkout"`
}

type AttendanceUserGroupDTO struct {
	UserID               uint               `json:"user_id"`
	UserName             string             `json:"user_name"`
	PositionName         string             `json:"position_name"`
	DepartmentName       string             `json:"department_name"`
	Rows                 []AttendanceRowDTO `json:"rows"`
	SumTardiness         string             `json:"sum_tardiness"`
	SumOvertime          string             `json:"sum_overtime"`
	FinalOvertime        string             `json:"final_overtime"`
	FinalOvertimeSeconds int                `json:"final_overtime_seconds"`
}

type SimpleOptionDTO struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type AdminAttendancesResponse struct {
	StartDate   string                   `json:"start_date"`
	EndDate     string                   `json:"end_date"`
	Groups      []AttendanceUserGroupDTO `json:"groups"`
	Users       []SimpleOptionDTO        `json:"users"`
	Departments []SimpleOptionDTO        `json:"departments"`
	Positions   []SimpleOptionDTO        `json:"positions"`
}

func (s *Service) GetAdminAttendances(ctx context.Context, startDateStr, endDateStr string, userID, deptID, posID uint) (*AdminAttendancesResponse, error) {
	now := utils.Now()
	loc := utils.Location()
	today := dateOnly(now)

	start, errS := parseDateOrDefault(startDateStr, today.AddDate(0, 0, -6), loc)
	if errS != nil {
		start = today.AddDate(0, 0, -6)
	}
	end, errE := parseDateOrDefault(endDateStr, today, loc)
	if errE != nil {
		end = today
	}
	if end.Before(start) {
		end = start
	}

	sStr := start.Format("2006-01-02")
	eStr := end.Format("2006-01-02")

	users, err := s.repo.ListActiveUsersFiltered(ctx, userID, deptID, posID)
	if err != nil {
		return nil, err
	}
	rawAtts, err := s.repo.ListAttendancesFiltered(ctx, sStr, eStr, userID, deptID, posID)
	if err != nil {
		return nil, err
	}

	groupedRaw := make(map[string][]Attendance)
	for _, att := range rawAtts {
		k := fmt.Sprintf("%d_%s", att.UserID, att.AttendanceDate.Format("2006-01-02"))
		groupedRaw[k] = append(groupedRaw[k], att)
	}

	groups := make([]AttendanceUserGroupDTO, 0, len(users))
	for _, u := range users {
		posName := "-"
		if u.Position != nil {
			posName = u.Position.Name
		}
		deptName := "-"
		if u.Department != nil {
			deptName = u.Department.Name
		}
		schedMap := make(map[int]WorkScheduleDay)
		if u.WorkSchedule != nil {
			for _, d := range u.WorkSchedule.Days {
				schedMap[int(d.DayOfWeek)] = d
			}
		}

		rows := make([]AttendanceRowDTO, 0)
		totalTardinessSec := 0
		totalOvertimeSec := 0

		for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
			dStr := d.Format("2006-01-02")
			dow := int(d.Weekday())
			isSunday := d.Weekday() == time.Sunday
			schedDay, hasSched := schedMap[dow]

			k := fmt.Sprintf("%d_%s", u.ID, dStr)
			dayAtts := groupedRaw[k]

			if len(dayAtts) > 0 {
				firstRec := dayAtts[0]
				lastRec := dayAtts[len(dayAtts)-1]
				hasOut := len(dayAtts) > 1
				isAbsence := firstRec.AttendanceTime == nil

				tardinessStr, overtimeStr := "00:00:00", "00:00:00"
				tardinessSec, overtimeSec := 0, 0

				var schedOutPtr *time.Time
				if hasSched && schedDay.IsWorkday.Bool() && schedDay.CheckOutTime != "" {
					if so, err := parseDateTime(dStr, schedDay.CheckOutTime, loc); err == nil {
						schedOutPtr = &so
					}
				}

				if hasSched && schedDay.IsWorkday.Bool() {
					if firstRec.AttendanceTime != nil && schedDay.CheckInTime != "" {
						if si, err := parseDateTime(dStr, schedDay.CheckInTime, loc); err == nil {
							inLocal := firstRec.AttendanceTime.In(loc)
							if inLocal.After(si) {
								tardinessSec = int(inLocal.Sub(si).Seconds())
								tardinessStr = formatHHMMSS(tardinessSec)
							}
						}
					}
					if hasOut && lastRec.AttendanceTime != nil && schedOutPtr != nil {
						outLocal := lastRec.AttendanceTime.In(loc)
						ovStart := schedOutPtr.Add(15 * time.Minute)
						if outLocal.After(ovStart) {
							overtimeSec = int(outLocal.Sub(ovStart).Seconds())
							overtimeStr = formatHHMMSS(overtimeSec)
						}
					}
				}

				totalTardinessSec += tardinessSec
				totalOvertimeSec += overtimeSec

				inFmt, outFmt := "--", "--"
				if !isAbsence {
					inFmt = firstRec.AttendanceTime.In(loc).Format("15:04:05")
					if hasOut && lastRec.AttendanceTime != nil {
						outFmt = lastRec.AttendanceTime.In(loc).Format("15:04:05")
					} else {
						outFmt = "-"
					}
				}

				inLoc := locationInfo{Label: "-"}
				outLoc := locationInfo{Label: "-"}
				if !isAbsence {
					inLoc = extractLocationInfo(firstRec)
					if hasOut {
						outLoc = extractLocationInfo(lastRec)
					}
				}
				inSum := inLoc.Label
				if inLoc.Coords != "" {
					inSum += " (" + inLoc.Coords + ")"
				}
				outSum := outLoc.Label
				if outLoc.Coords != "" {
					outSum += " (" + outLoc.Coords + ")"
				}
				locSummary := inSum
				if !isAbsence && hasOut && outLoc.Label != "-" {
					locSummary = "Masuk: " + inSum + " | Pulang: " + outSum
				}

				inNote := ""
				if firstRec.Note != nil {
					inNote = *firstRec.Note
				}
				var outNotePtr *string
				if hasOut {
					outNotePtr = lastRec.Note
				}
				displayNote := buildDisplayNote(inNote, outNotePtr)

				var checkoutID *uint
				if hasOut {
					idCopy := lastRec.ID
					checkoutID = &idCopy
				}
				recID := firstRec.ID

				canAdjustCheckin := !d.After(today) && !isAbsence
				canAdjustCheckout := !d.After(today) && !isAbsence && (!d.Equal(today) || (schedOutPtr != nil && !now.Before(*schedOutPtr)))

				rows = append(rows, AttendanceRowDTO{
					ID:                &recID,
					CheckoutID:        checkoutID,
					UserID:            u.ID,
					Date:              dStr,
					DateFormatted:     d.Format("02 Jan 2006"),
					IsSunday:          isSunday,
					IsAbsence:         isAbsence,
					HasRecord:         true,
					InTime:            inFmt,
					OutTime:           outFmt,
					Tardiness:         tardinessStr,
					TardinessSeconds:  tardinessSec,
					Overtime:          overtimeStr,
					OvertimeSeconds:   overtimeSec,
					Note:              inNote,
					CheckoutNote:      outNotePtr,
					DisplayNote:       displayNote,
					LocationSummary:   locSummary,
					InLocation:        inLoc.Label,
					InLocationLat:     inLoc.Lat,
					InLocationLng:     inLoc.Lng,
					OutLocation:       outLoc.Label,
					OutLocationLat:    outLoc.Lat,
					OutLocationLng:    outLoc.Lng,
					CanAdjustCheckin:  canAdjustCheckin,
					CanAdjustCheckout: canAdjustCheckout,
				})
			} else {
				isWorkday := !isSunday
				if hasSched {
					isWorkday = schedDay.IsWorkday.Bool()
				}
				note := "-"
				if !isSunday && !isWorkday {
					note = "Hari Libur"
				}
				rows = append(rows, AttendanceRowDTO{
					UserID:           u.ID,
					Date:             dStr,
					DateFormatted:    d.Format("02 Jan 2006"),
					IsSunday:         isSunday,
					IsAbsence:        true,
					HasRecord:        false,
					InTime:           "--",
					OutTime:          "--",
					Tardiness:        "00:00:00",
					Overtime:         "00:00:00",
					Note:             note,
					DisplayNote:      note,
					LocationSummary:  "-",
					InLocation:       "-",
					OutLocation:      "-",
					CanAdjustCheckin: !d.After(today),
				})
			}
		}

		finalSec := totalOvertimeSec - totalTardinessSec
		groups = append(groups, AttendanceUserGroupDTO{
			UserID:               u.ID,
			UserName:             u.Name,
			PositionName:         posName,
			DepartmentName:       deptName,
			Rows:                 rows,
			SumTardiness:         formatHHMMSS(totalTardinessSec),
			SumOvertime:          formatHHMMSS(totalOvertimeSec),
			FinalOvertime:        formatSignedHHMMSS(finalSec),
			FinalOvertimeSeconds: finalSec,
		})
	}

	allUsers, err := s.repo.ListActiveUsersFiltered(ctx, 0, 0, 0)
	if err != nil {
		return nil, err
	}
	depts, err := s.repo.ListDepartments(ctx)
	if err != nil {
		return nil, err
	}
	positions, err := s.repo.ListPositions(ctx)
	if err != nil {
		return nil, err
	}

	uOpts := make([]SimpleOptionDTO, 0, len(allUsers))
	for _, u := range allUsers {
		uOpts = append(uOpts, SimpleOptionDTO{ID: u.ID, Name: u.Name})
	}
	dOpts := make([]SimpleOptionDTO, 0, len(depts))
	for _, d := range depts {
		dOpts = append(dOpts, SimpleOptionDTO{ID: d.ID, Name: d.Name})
	}
	pOpts := make([]SimpleOptionDTO, 0, len(positions))
	for _, p := range positions {
		pOpts = append(pOpts, SimpleOptionDTO{ID: p.ID, Name: p.Name})
	}

	return &AdminAttendancesResponse{
		StartDate:   sStr,
		EndDate:     eStr,
		Groups:      groups,
		Users:       uOpts,
		Departments: dOpts,
		Positions:   pOpts,
	}, nil
}

func (s *Service) ExportAttendancesExcel(ctx context.Context, startDateStr, endDateStr string, userID, deptID, posID uint) ([]byte, string, error) {
	data, err := s.GetAdminAttendances(ctx, startDateStr, endDateStr, userID, deptID, posID)
	if err != nil {
		return nil, "", err
	}

	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	sheet := f.GetSheetName(0)

	headers := []string{"Nama", "Jabatan", "Departemen", "Tanggal", "Masuk", "Keterlambatan", "Pulang", "Lemburan", "Catatan", "Lokasi"}
	for idx, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(idx+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#92D050"}, Pattern: 1},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
	})
	_ = f.SetCellStyle(sheet, "A1", "J1", headerStyle)

	rowIdx := 2
	for _, grp := range data.Groups {
		startRow := rowIdx
		for _, r := range grp.Rows {
			_ = f.SetCellValue(sheet, fmt.Sprintf("D%d", rowIdx), r.DateFormatted)
			if r.IsSunday && !r.HasRecord {
				_ = f.SetCellValue(sheet, fmt.Sprintf("E%d", rowIdx), "HARI MINGGU")
				_ = f.MergeCell(sheet, fmt.Sprintf("E%d", rowIdx), fmt.Sprintf("H%d", rowIdx))
			} else {
				_ = f.SetCellValue(sheet, fmt.Sprintf("E%d", rowIdx), r.InTime)
				tard := r.Tardiness
				if r.InTime == "--" {
					tard = "--"
				}
				_ = f.SetCellValue(sheet, fmt.Sprintf("F%d", rowIdx), tard)
				_ = f.SetCellValue(sheet, fmt.Sprintf("G%d", rowIdx), r.OutTime)
				ov := r.Overtime
				if r.OutTime == "--" {
					ov = "--"
				}
				_ = f.SetCellValue(sheet, fmt.Sprintf("H%d", rowIdx), ov)
			}
			_ = f.SetCellValue(sheet, fmt.Sprintf("I%d", rowIdx), r.DisplayNote)
			_ = f.SetCellValue(sheet, fmt.Sprintf("J%d", rowIdx), r.LocationSummary)
			rowIdx++
		}

		// Summary row for this staff
		_ = f.SetCellValue(sheet, fmt.Sprintf("D%d", rowIdx), "Total")
		_ = f.SetCellValue(sheet, fmt.Sprintf("F%d", rowIdx), grp.SumTardiness)
		_ = f.SetCellValue(sheet, fmt.Sprintf("G%d", rowIdx), "-")
		_ = f.SetCellValue(sheet, fmt.Sprintf("H%d", rowIdx), grp.SumOvertime)
		_ = f.SetCellValue(sheet, fmt.Sprintf("I%d", rowIdx), "Final Lembur: "+grp.FinalOvertime)
		_ = f.SetCellValue(sheet, fmt.Sprintf("J%d", rowIdx), "-")

		// Fill & merge A, B, C across all rows including summary
		_ = f.SetCellValue(sheet, fmt.Sprintf("A%d", startRow), grp.UserName)
		_ = f.SetCellValue(sheet, fmt.Sprintf("B%d", startRow), grp.PositionName)
		_ = f.SetCellValue(sheet, fmt.Sprintf("C%d", startRow), grp.DepartmentName)
		if rowIdx > startRow {
			_ = f.MergeCell(sheet, fmt.Sprintf("A%d", startRow), fmt.Sprintf("A%d", rowIdx))
			_ = f.MergeCell(sheet, fmt.Sprintf("B%d", startRow), fmt.Sprintf("B%d", rowIdx))
			_ = f.MergeCell(sheet, fmt.Sprintf("C%d", startRow), fmt.Sprintf("C%d", rowIdx))
		}
		rowIdx++
	}

	widths := map[string]float64{"A": 24, "B": 20, "C": 18, "D": 14, "E": 12, "F": 14, "G": 12, "H": 14, "I": 30, "J": 35}
	for col, w := range widths {
		_ = f.SetColWidth(sheet, col, col, w)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, "", err
	}

	filename := "laporan-presensi.xlsx"
	if data.StartDate == data.EndDate {
		filename = fmt.Sprintf("laporan-presensi-%s.xlsx", data.StartDate)
	} else {
		filename = fmt.Sprintf("laporan-presensi-%s-sd-%s.xlsx", data.StartDate, data.EndDate)
	}

	return buf.Bytes(), filename, nil
}

func (s *Service) generateAdminSignature(ctx context.Context, adminID, userID uint, dateStr, action string, attTime *time.Time, note *string) (string, time.Time, string) {
	now := utils.Now()
	adminName := "System"
	if adminID > 0 {
		if admin, err := s.repo.FindAdminByID(ctx, adminID); err == nil && admin != nil {
			adminName = admin.Name
		}
	}
	timeStr := ""
	if attTime != nil {
		timeStr = attTime.In(utils.Location()).Format("2006-01-02 15:04:05")
	}
	noteStr := ""
	if note != nil {
		noteStr = *note
	}
	payload := fmt.Sprintf("admin_id:%d|user_id:%d|attendance_date:%s|attendance_time:%s|action:%s|note:%s|signed_at:%s",
		adminID, userID, dateStr, timeStr, action, noteStr, now.Format("2006-01-02 15:04:05"))
	mac := hmac.New(sha256.New, []byte(s.attendanceSecretKey))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil)), now, fmt.Sprintf("Admin #%d (%s)", adminID, adminName)
}

func (s *Service) StoreAbsenceNote(ctx context.Context, adminID, userID uint, dateStr, absenceType, detailNote, clientIP string) error {
	if !allowedAbsenceTypes[absenceType] {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Jenis ketidakhadiran tidak valid."}
	}
	d, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(dateStr), utils.Location())
	if err != nil {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Format tanggal tidak valid."}
	}
	okUser, err := s.repo.StaffExists(ctx, userID)
	if err != nil {
		return err
	}
	if !okUser {
		return &ValidationError{Status: http.StatusNotFound, Message: "Staff tidak ditemukan."}
	}
	dISO := d.Format("2006-01-02")
	exists, err := s.repo.AttendanceExistsOnDate(ctx, userID, dISO)
	if err != nil {
		return err
	}
	if exists {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Staff sudah memiliki catatan presensi atau ketidakhadiran pada tanggal tersebut."}
	}

	note := absenceType
	if trimmed := strings.TrimSpace(detailNote); trimmed != "" {
		note += ": " + trimmed
	}
	sig, signedAt, device := s.generateAdminSignature(ctx, adminID, userID, dISO, "store_absence_note", nil, &note)
	att := Attendance{
		UserID:         userID,
		AttendanceDate: d,
		AttendanceTime: nil,
		IPAddress:      &clientIP,
		Device:         &device,
		Signature:      &sig,
		SignedAt:       &signedAt,
		Note:           &note,
	}
	return s.repo.DB().WithContext(ctx).Create(&att).Error
}

func (s *Service) UpdateNote(ctx context.Context, adminID, attendanceID uint, absenceType, detailNote string) error {
	if !allowedAbsenceTypes[absenceType] {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Jenis ketidakhadiran tidak valid."}
	}
	att, err := s.repo.FindAttendanceByID(ctx, attendanceID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return &ValidationError{Status: http.StatusNotFound, Message: "Data presensi tidak ditemukan."}
		}
		return err
	}
	note := absenceType
	if trimmed := strings.TrimSpace(detailNote); trimmed != "" {
		note += ": " + trimmed
	}
	sig, signedAt, device := s.generateAdminSignature(ctx, adminID, att.UserID, att.AttendanceDate.Format("2006-01-02"), "update_note", att.AttendanceTime, &note)
	return s.repo.DB().WithContext(ctx).Model(&Attendance{}).Where("id = ?", att.ID).Updates(map[string]any{
		"note":      note,
		"device":    device,
		"signature": sig,
		"signed_at": signedAt,
	}).Error
}

func (s *Service) DestroyNote(ctx context.Context, adminID, attendanceID uint) (string, error) {
	att, err := s.repo.FindAttendanceByID(ctx, attendanceID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return "", &ValidationError{Status: http.StatusNotFound, Message: "Data presensi tidak ditemukan."}
		}
		return "", err
	}
	userName := "Staff"
	if att.User != nil {
		userName = att.User.Name
	}
	dateFmt := att.AttendanceDate.Format("02 Jan 2006")
	if att.AttendanceTime == nil {
		if err := s.repo.DB().WithContext(ctx).Delete(&Attendance{}, att.ID).Error; err != nil {
			return "", err
		}
		return fmt.Sprintf("Catatan ketidakhadiran untuk %s pada tanggal %s berhasil dihapus. Staff sekarang dapat melakukan presensi mandiri.", userName, dateFmt), nil
	}

	sig, signedAt, device := s.generateAdminSignature(ctx, adminID, att.UserID, att.AttendanceDate.Format("2006-01-02"), "delete_note", att.AttendanceTime, nil)
	if err := s.repo.DB().WithContext(ctx).Model(&Attendance{}).Where("id = ?", att.ID).Updates(map[string]any{
		"note":      nil,
		"device":    device,
		"signature": sig,
		"signed_at": signedAt,
	}).Error; err != nil {
		return "", err
	}
	return fmt.Sprintf("Keterangan catatan untuk %s pada tanggal %s berhasil dihapus.", userName, dateFmt), nil
}

func (s *Service) AdjustCheckin(ctx context.Context, adminID, userID uint, dateStr, timeHHMM, note, clientIP string) error {
	loc := utils.Location()
	today := dateOnly(utils.Now())
	d, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(dateStr), loc)
	if err != nil {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Format tanggal tidak valid."}
	}
	if d.After(today) {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Tidak dapat menyesuaikan jam masuk untuk tanggal di masa depan."}
	}
	checkInTime, errT := parseDateTime(d.Format("2006-01-02"), strings.TrimSpace(timeHHMM), loc)
	if errT != nil {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Format jam masuk harus HH:MM."}
	}
	finalNote := strings.TrimSpace(note)
	if finalNote == "" {
		finalNote = "Disesuaikan oleh Admin"
	}

	dISO := d.Format("2006-01-02")
	records, err := s.repo.ListUserAttendanceOnDate(ctx, userID, dISO)
	if err != nil {
		return err
	}

	if len(records) > 0 {
		first := records[0]
		if first.AttendanceTime == nil {
			return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Tanggal tersebut sudah dicatat sebagai ketidakhadiran."}
		}
		if len(records) >= 2 && records[len(records)-1].AttendanceTime != nil {
			outTime := records[len(records)-1].AttendanceTime.In(loc)
			if !checkInTime.Before(outTime) {
				return &ValidationError{Status: http.StatusUnprocessableEntity, Message: fmt.Sprintf("Jam masuk harus lebih awal daripada jam pulang (%s).", outTime.Format("15:04:05"))}
			}
		}
		sig, signedAt, device := s.generateAdminSignature(ctx, adminID, userID, dISO, "adjust_checkin_update", &checkInTime, &finalNote)
		return s.repo.DB().WithContext(ctx).Model(&Attendance{}).Where("id = ?", first.ID).Updates(map[string]any{
			"attendance_time": checkInTime,
			"signature":       sig,
			"signed_at":       signedAt,
			"device":          device,
			"note":            finalNote,
		}).Error
	}

	sig, signedAt, device := s.generateAdminSignature(ctx, adminID, userID, dISO, "adjust_checkin_create", &checkInTime, &finalNote)
	att := Attendance{
		UserID:         userID,
		AttendanceDate: d,
		AttendanceTime: &checkInTime,
		IPAddress:      &clientIP,
		Device:         &device,
		Signature:      &sig,
		SignedAt:       &signedAt,
		Note:           &finalNote,
	}
	return s.repo.DB().WithContext(ctx).Create(&att).Error
}

func (s *Service) AdjustCheckout(ctx context.Context, adminID, userID uint, dateStr, timeHHMM, note, clientIP string) error {
	loc := utils.Location()
	today := dateOnly(utils.Now())
	d, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(dateStr), loc)
	if err != nil {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Format tanggal tidak valid."}
	}
	if d.After(today) {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Tidak dapat menyesuaikan jam pulang untuk tanggal di masa depan."}
	}
	checkOutTime, errT := parseDateTime(d.Format("2006-01-02"), strings.TrimSpace(timeHHMM), loc)
	if errT != nil {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Format jam pulang harus HH:MM."}
	}
	dISO := d.Format("2006-01-02")
	records, err := s.repo.ListUserAttendanceOnDate(ctx, userID, dISO)
	if err != nil {
		return err
	}
	if len(records) == 0 {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Staff belum melakukan check-in pada tanggal tersebut."}
	}
	first := records[0]
	if first.AttendanceTime == nil {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Tanggal tersebut sudah dicatat sebagai ketidakhadiran."}
	}
	inTime := first.AttendanceTime.In(loc)
	if !checkOutTime.After(inTime) {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: fmt.Sprintf("Jam pulang harus lebih lambat daripada jam masuk (%s).", inTime.Format("15:04:05"))}
	}

	finalNote := strings.TrimSpace(note)
	if finalNote == "" {
		finalNote = "Disesuaikan oleh Admin"
	}

	isUpdate := len(records) >= 2
	action := "adjust_checkout_create"
	if isUpdate {
		action = "adjust_checkout_update"
	}
	sig, signedAt, device := s.generateAdminSignature(ctx, adminID, userID, dISO, action, &checkOutTime, &finalNote)

	if isUpdate {
		lastID := records[len(records)-1].ID
		return s.repo.DB().WithContext(ctx).Model(&Attendance{}).Where("id = ?", lastID).Updates(map[string]any{
			"attendance_time": checkOutTime,
			"device":          device,
			"signature":       sig,
			"signed_at":       signedAt,
			"note":            finalNote,
		}).Error
	}

	att := Attendance{
		UserID:         userID,
		AttendanceDate: d,
		AttendanceTime: &checkOutTime,
		IPAddress:      &clientIP,
		Device:         &device,
		Signature:      &sig,
		SignedAt:       &signedAt,
		Note:           &finalNote,
	}
	return s.repo.DB().WithContext(ctx).Create(&att).Error
}

// --- Admin Leave Monitoring ---

type AdminLeaveItemDTO struct {
	ID        uint    `json:"id"`
	StartDate string  `json:"start_date"`
	EndDate   string  `json:"end_date"`
	Category  string  `json:"category"`
	DaysCount int     `json:"days_count"`
	Note      *string `json:"note"`
}

type PdfPayloadItemDTO struct {
	Category string `json:"category"`
	Period   string `json:"period"`
	Days     int    `json:"days"`
	Note     string `json:"note"`
}

type PdfPayloadDTO struct {
	ID                    uint                `json:"id"`
	DocNumber             string              `json:"doc_number"`
	StaffName             string              `json:"staff_name"`
	StaffEmail            string              `json:"staff_email"`
	Department            string              `json:"department"`
	Position              string              `json:"position"`
	DateRange             string              `json:"date_range"`
	StartDateISO          string              `json:"start_date_iso"`
	TotalDays             int                 `json:"total_days"`
	Reason                string              `json:"reason"`
	StatusLabel           string              `json:"status_label"`
	ApproverName          string              `json:"approver_name"`
	ActionAt              string              `json:"action_at"`
	ActionNote            string              `json:"action_note"`
	CreatedAt             string              `json:"created_at"`
	HasMedicalCertificate bool                `json:"has_medical_certificate"`
	Items                 []PdfPayloadItemDTO `json:"items"`
}

type VerifyAttendanceResponse struct {
	Staff struct {
		ID         uint   `json:"id"`
		Name       string `json:"name"`
		Position   string `json:"position"`
		Department string `json:"department"`
	} `json:"staff"`
	Date              string   `json:"date"`
	DayName           string   `json:"day_name"`
	FormattedDate     string   `json:"formatted_date"`
	IsPhysicalPresent bool     `json:"is_physical_present"`
	IsHoliday         bool     `json:"is_holiday"`
	HolidayName       *string  `json:"holiday_name"`
	IsWeekend         bool     `json:"is_weekend"`
	FirstIn           *string  `json:"first_in"`
	LastOut           *string  `json:"last_out"`
	TotalTaps         int      `json:"total_taps"`
	Device            *string  `json:"device"`
	IPAddress         *string  `json:"ip_address"`
	Location          *string  `json:"location"`
	LocationCoords    *string  `json:"location_coords"`
	Notes             []string `json:"notes"`
	RawRecordsCount   int      `json:"raw_records_count"`
}

type AdminLeaveDTO struct {
	ID                    uint                `json:"id"`
	UserID                uint                `json:"user_id"`
	UserName              string              `json:"user_name"`
	UserEmail             string              `json:"user_email"`
	IsLeader              bool                `json:"is_leader"`
	DepartmentName        string              `json:"department_name"`
	PositionName          string              `json:"position_name"`
	StartDate             string              `json:"start_date"`
	EndDate               string              `json:"end_date"`
	TotalDays             int                 `json:"total_days"`
	LeaveDays             int                 `json:"leave_days"`
	LeaveDutyDays         int                 `json:"leave_duty_days"`
	SickDays              int                 `json:"sick_days"`
	Reason                string              `json:"reason"`
	MedicalCertificateURL *string             `json:"medical_certificate_url"`
	Status                string              `json:"status"`
	ApproverName          *string             `json:"approver_name"`
	ActionNote            *string             `json:"action_note"`
	CreatedAtLabel        string              `json:"created_at_label"`
	PdfPayload            *PdfPayloadDTO      `json:"pdf_payload,omitempty"`
	Items                 []AdminLeaveItemDTO `json:"items"`
}

type AdminLeavesResponse struct {
	LeaveRequests []AdminLeaveDTO   `json:"leave_requests"`
	Departments   []SimpleOptionDTO `json:"departments"`
	Year          int               `json:"year"`
	Month         int               `json:"month"`
	Stats         map[string]int64  `json:"stats"`
	Page          int               `json:"page"`
	Limit         int               `json:"limit"`
	TotalRows     int64             `json:"total_rows"`
	TotalPages    int               `json:"total_pages"`
}

func (s *Service) ListAdminLeaves(ctx context.Context, deptID uint, status string, year, month int, search string, filterProrata bool, page int) (*AdminLeavesResponse, error) {
	if page < 1 {
		page = 1
	}
	if year == 0 {
		year = utils.Now().Year()
	}
	const limit = 15

	rows, total, stats, err := s.repo.ListAdminLeaves(ctx, deptID, status, year, month, search, filterProrata, page, limit)
	if err != nil {
		return nil, err
	}
	depts, err := s.repo.ListDepartments(ctx)
	if err != nil {
		return nil, err
	}

	dtos := make([]AdminLeaveDTO, 0, len(rows))
	for _, lr := range rows {
		dto := AdminLeaveDTO{
			ID:             lr.ID,
			UserID:         lr.UserID,
			StartDate:      lr.StartDate.Format("2006-01-02"),
			EndDate:        lr.EndDate.Format("2006-01-02"),
			TotalDays:      int(lr.TotalDays),
			LeaveDays:      int(lr.LeaveDays),
			LeaveDutyDays:  int(lr.LeaveDutyDays),
			SickDays:       int(lr.SickDays),
			Reason:         lr.Reason,
			Status:         lr.Status,
			ActionNote:     lr.ActionNote,
			CreatedAtLabel: lr.CreatedAt.In(utils.Location()).Format("02 Jan 2006 15:04"),
		}
		if lr.User != nil {
			dto.UserName = lr.User.Name
			dto.UserEmail = lr.User.Email
			if lr.User.Position != nil {
				dto.PositionName = lr.User.Position.Name
				dto.IsLeader = lr.User.Position.IsLeader.Bool()
			}
		}
		if lr.Department != nil {
			dto.DepartmentName = lr.Department.Name
		}
		if lr.Approver != nil {
			dto.ApproverName = &lr.Approver.Name
		}
		if lr.MedicalCertificatePath != nil && strings.TrimSpace(*lr.MedicalCertificatePath) != "" {
			u := "/storage/" + strings.TrimPrefix(*lr.MedicalCertificatePath, "/")
			dto.MedicalCertificateURL = &u
		}
		for _, it := range lr.Items {
			dto.Items = append(dto.Items, AdminLeaveItemDTO{
				ID:        it.ID,
				StartDate: it.StartDate.Format("2006-01-02"),
				EndDate:   it.EndDate.Format("2006-01-02"),
				Category:  it.Category,
				DaysCount: int(it.DaysCount),
				Note:      it.Note,
			})
		}
		if lr.Status == "approved" {
			lrCopy := lr
			dto.PdfPayload = buildAdminLeavePdfPayload(&lrCopy)
		}
		dtos = append(dtos, dto)
	}

	dOpts := make([]SimpleOptionDTO, 0, len(depts))
	for _, d := range depts {
		dOpts = append(dOpts, SimpleOptionDTO{ID: d.ID, Name: d.Name})
	}

	return &AdminLeavesResponse{
		LeaveRequests: dtos,
		Departments:   dOpts,
		Year:          year,
		Month:         month,
		Stats:         stats,
		Page:          page,
		Limit:         limit,
		TotalRows:     total,
		TotalPages:    int((total + limit - 1) / limit),
	}, nil
}

func (s *Service) VerifyStaffAttendance(ctx context.Context, targetUserID uint, dateStr string) (*VerifyAttendanceResponse, error) {
	if targetUserID == 0 {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "ID staf wajib diisi."}
	}
	target, err := s.repo.FindStaffWithRelations(ctx, targetUserID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, &ValidationError{Status: http.StatusNotFound, Message: "Staf tidak ditemukan."}
		}
		return nil, err
	}

	d, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(dateStr), utils.Location())
	if err != nil {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Format tanggal tidak valid."}
	}
	dateISO := d.Format("2006-01-02")

	records, err := s.repo.ListUserAttendanceOnDate(ctx, target.ID, dateISO)
	if err != nil {
		return nil, err
	}

	physical := make([]Attendance, 0)
	notesSet := make(map[string]bool)
	notes := make([]string, 0)

	for _, rec := range records {
		if rec.AttendanceTime != nil {
			physical = append(physical, rec)
		}
		if rec.Note != nil && strings.TrimSpace(*rec.Note) != "" {
			if !notesSet[*rec.Note] {
				notesSet[*rec.Note] = true
				notes = append(notes, *rec.Note)
			}
		}
	}

	ph, err := s.repo.FindPublicHolidayForUserOnDate(ctx, target.Religion, dateISO)
	if err != nil {
		return nil, err
	}

	var resp VerifyAttendanceResponse
	resp.Staff.ID = target.ID
	resp.Staff.Name = target.Name
	resp.Staff.Position = "-"
	if target.Position != nil {
		resp.Staff.Position = target.Position.Name
	}
	resp.Staff.Department = "-"
	if target.Department != nil {
		resp.Staff.Department = target.Department.Name
	}

	dayNamesID := map[time.Weekday]string{
		time.Sunday:    "Minggu",
		time.Monday:    "Senin",
		time.Tuesday:   "Selasa",
		time.Wednesday: "Rabu",
		time.Thursday:  "Kamis",
		time.Friday:    "Jumat",
		time.Saturday:  "Sabtu",
	}

	resp.Date = dateISO
	resp.DayName = dayNamesID[d.Weekday()]
	resp.FormattedDate = fmt.Sprintf("%s, %s", resp.DayName, d.Format("02 January 2006"))
	resp.IsPhysicalPresent = len(physical) > 0
	resp.IsHoliday = ph != nil
	if ph != nil {
		resp.HolidayName = &ph.Name
	}
	resp.IsWeekend = d.Weekday() == time.Saturday || d.Weekday() == time.Sunday
	resp.TotalTaps = len(physical)
	resp.Notes = notes
	resp.RawRecordsCount = len(records)

	if len(physical) > 0 {
		firstIn := physical[0]
		inStr := firstIn.AttendanceTime.In(utils.Location()).Format("15:04:05")
		resp.FirstIn = &inStr
		resp.Device = firstIn.Device
		resp.IPAddress = firstIn.IPAddress

		loc := extractLocationInfo(firstIn)
		if loc.Label != "-" {
			lbl := loc.Label
			resp.Location = &lbl
		}
		if loc.Coords != "" {
			c := loc.Coords
			resp.LocationCoords = &c
		}

		if len(physical) > 1 {
			lastOut := physical[len(physical)-1]
			outStr := lastOut.AttendanceTime.In(utils.Location()).Format("15:04:05")
			resp.LastOut = &outStr
		}
	}

	return &resp, nil
}

func buildAdminLeavePdfPayload(lr *LeaveRequest) *PdfPayloadDTO {
	deptName := "-"
	if lr.Department != nil {
		deptName = lr.Department.Name
	} else if lr.User != nil && lr.User.Department != nil {
		deptName = lr.User.Department.Name
	}
	posName := "-"
	if lr.User != nil && lr.User.Position != nil {
		posName = lr.User.Position.Name
	}
	approverName := "Atasan / Sistem"
	if lr.Approver != nil {
		approverName = lr.Approver.Name
	}

	pdfItems := make([]PdfPayloadItemDTO, 0, len(lr.Items))
	for _, it := range lr.Items {
		s := it.StartDate.Format("02/01/2006")
		e := it.EndDate.Format("02/01/2006")
		period := s
		if s != e {
			period = s + " - " + e
		}
		note := "-"
		if it.Note != nil && strings.TrimSpace(*it.Note) != "" {
			note = *it.Note
		}
		pdfItems = append(pdfItems, PdfPayloadItemDTO{
			Category: it.Category,
			Period:   period,
			Days:     int(it.DaysCount),
			Note:     note,
		})
	}

	startFmt := lr.StartDate.Format("02 Jan 2006")
	endFmt := lr.EndDate.Format("02 Jan 2006")
	dateRange := startFmt
	if !lr.StartDate.Equal(lr.EndDate) {
		dateRange = startFmt + " s/d " + endFmt
	}

	actAt := "-"
	if lr.ActionAt != nil {
		actAt = lr.ActionAt.In(utils.Location()).Format("02 Jan 2006, 15:04") + " WITA"
	}
	actNote := "-"
	if lr.ActionNote != nil && strings.TrimSpace(*lr.ActionNote) != "" {
		actNote = *lr.ActionNote
	}

	staffName := "Staf"
	staffEmail := "-"
	if lr.User != nil {
		staffName = lr.User.Name
		staffEmail = lr.User.Email
	}

	return &PdfPayloadDTO{
		ID:                    lr.ID,
		DocNumber:             fmt.Sprintf("CUTI-%05d", lr.ID),
		StaffName:             staffName,
		StaffEmail:            staffEmail,
		Department:            deptName,
		Position:              posName,
		DateRange:             dateRange,
		StartDateISO:          lr.StartDate.Format("2006-01-02"),
		TotalDays:             int(lr.TotalDays),
		Reason:                lr.Reason,
		StatusLabel:           "DISETUJUI",
		ApproverName:          approverName,
		ActionAt:              actAt,
		ActionNote:            actNote,
		CreatedAt:             lr.CreatedAt.In(utils.Location()).Format("02 Jan 2006, 15:04") + " WITA",
		HasMedicalCertificate: lr.MedicalCertificatePath != nil && *lr.MedicalCertificatePath != "",
		Items:                 pdfItems,
	}
}

// --- Helpers ---

type locationInfo struct {
	Label  string
	Coords string
	Lat    *float64
	Lng    *float64
}

func extractLocationInfo(att Attendance) locationInfo {
	if att.AttendanceTime == nil {
		return locationInfo{Label: "-"}
	}
	if att.Latitude != nil && att.Longitude != nil {
		name := "GPS"
		if att.LocationName != nil && *att.LocationName != "" {
			name = *att.LocationName
		}
		dist := ""
		if att.DistanceMeters != nil {
			dist = fmt.Sprintf(" (%dm)", int(math.Round(*att.DistanceMeters)))
		}
		coords := fmt.Sprintf("%.6f, %.6f", *att.Latitude, *att.Longitude)
		return locationInfo{Label: name + dist, Coords: coords, Lat: att.Latitude, Lng: att.Longitude}
	}
	lbl := "-"
	if att.LocationName != nil && *att.LocationName != "" {
		lbl = *att.LocationName
	} else if att.IPAddress != nil && *att.IPAddress != "" {
		lbl = "IP: " + *att.IPAddress
	}
	return locationInfo{Label: lbl}
}

func buildDisplayNote(inNote string, outNote *string) string {
	outStr := ""
	if outNote != nil {
		outStr = strings.TrimSpace(*outNote)
	}
	inTrim := strings.TrimSpace(inNote)
	if inTrim != "" && outStr != "" {
		return "In: " + inTrim + " | Out: " + outStr
	}
	if inTrim != "" {
		return inTrim
	}
	if outStr != "" {
		return outStr
	}
	return "-"
}

func matchAbsenceType(note string, allowed []string, fallback string) string {
	firstPart := strings.TrimSpace(strings.Split(note, ":")[0])
	for _, t := range allowed {
		if firstPart == t {
			return t
		}
	}
	lower := strings.ToLower(note)
	for _, t := range allowed {
		if strings.HasPrefix(lower, strings.ToLower(t)) {
			return t
		}
	}
	return fallback
}

func timeStringSeconds(t string) int {
	parts := strings.Split(strings.TrimSpace(t), ":")
	h, m, s := 0, 0, 0
	if len(parts) > 0 {
		h, _ = strconv.Atoi(parts[0])
	}
	if len(parts) > 1 {
		m, _ = strconv.Atoi(parts[1])
	}
	if len(parts) > 2 {
		s, _ = strconv.Atoi(parts[2])
	}
	return h*3600 + m*60 + s
}

func formatHHMMSS(totalSec int) string {
	if totalSec <= 0 {
		return "00:00:00"
	}
	h := totalSec / 3600
	m := (totalSec % 3600) / 60
	s := totalSec % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

func formatSignedHHMMSS(totalSec int) string {
	if totalSec == 0 {
		return "00:00:00"
	}
	sign := ""
	abs := totalSec
	if abs < 0 {
		sign = "-"
		abs = -abs
	}
	return sign + formatHHMMSS(abs)
}

func formatDurationShort(totalSec int) string {
	if totalSec <= 0 {
		return "0m"
	}
	h := totalSec / 3600
	m := (totalSec % 3600) / 60
	if h > 0 {
		return fmt.Sprintf("%dj %dm", h, m)
	}
	if m > 0 {
		return fmt.Sprintf("%dm", m)
	}
	return "<1m"
}

func parseDateOrDefault(s string, def time.Time, loc *time.Location) (time.Time, error) {
	if strings.TrimSpace(s) == "" {
		return def, nil
	}
	return time.ParseInLocation("2006-01-02", strings.TrimSpace(s), loc)
}

func parseDateTime(day, tStr string, loc *time.Location) (time.Time, error) {
	layout := "2006-01-02 15:04:05"
	if len(strings.TrimSpace(tStr)) == 5 {
		layout = "2006-01-02 15:04"
	}
	return time.ParseInLocation(layout, day+" "+strings.TrimSpace(tStr), loc)
}

func dateOnly(t time.Time) time.Time {
	loc := utils.Location()
	in := t.In(loc)
	return time.Date(in.Year(), in.Month(), in.Day(), 0, 0, 0, 0, loc)
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }

func minDateStr(vals ...string) string {
	best := vals[0]
	for _, v := range vals[1:] {
		if v < best {
			best = v
		}
	}
	return best
}

func maxDateStr(vals ...string) string {
	best := vals[0]
	for _, v := range vals[1:] {
		if v > best {
			best = v
		}
	}
	return best
}
