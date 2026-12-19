package service

import (
	"strings"
	"time"
)

const timeCardBusinessDayLocationName = "Asia/Shanghai"

func timeCardBusinessDayLocation() *time.Location {
	loc, err := time.LoadLocation(timeCardBusinessDayLocationName)
	if err != nil {
		return time.FixedZone("CST", 8*60*60)
	}
	return loc
}

func addBusinessDaysExpiry(start time.Time, businessDays int) time.Time {
	if start.IsZero() || businessDays <= 0 {
		return time.Time{}
	}
	loc := timeCardBusinessDayLocation()
	cursor := start.In(loc)

	counted := 0
	for counted < businessDays {
		if isBusinessDay(cursor) {
			counted++
			if counted == businessDays {
				return cursor
			}
		}
		cursor = cursor.AddDate(0, 0, 1)
	}
	return time.Time{}
}

func isBusinessDay(t time.Time) bool {
	switch t.In(timeCardBusinessDayLocation()).Weekday() {
	case time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday:
		return true
	default:
		return false
	}
}

func normalizeWorkdayTimeCardSnapshot(pkg *paymentOrderRechargePackageSnapshot) {
	if pkg == nil || pkg.ValidityBusinessDays > 0 {
		return
	}
	if pkg.ValidityHours != 120 {
		return
	}
	if strings.EqualFold(strings.TrimSpace(pkg.ID), "workday-600") || strings.Contains(pkg.Name, "工作日") {
		pkg.ValidityBusinessDays = 5
		pkg.ValidityHours = 0
	}
}
