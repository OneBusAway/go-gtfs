package gtfs

import (
	"slices"
	"time"
)

// BookingWindow gives the published boundaries for an advance booking. A
// zero OpensAt means the rule does not specify an earliest booking time.
type BookingWindow struct {
	OpensAt  time.Time
	ClosesAt time.Time
}

// PriorDayBookingWindow resolves a prior-day Flex rule for a travel service
// date in the agency's timezone. Calendar exceptions count when the rule
// names a booking service. With no booking service, all calendar days count.
// It returns false for other booking types or when the window cannot be
// determined from the rule and feed.
func (feed *Static) PriorDayBookingWindow(rule BookingRule, travelDate time.Time) (BookingWindow, bool) {
	if rule.Type != BookingType_PriorDays || travelDate.IsZero() {
		return BookingWindow{}, false
	}
	var service *Service
	if rule.PriorNoticeServiceId != "" {
		index := slices.IndexFunc(feed.Services, func(service Service) bool {
			return service.Id == rule.PriorNoticeServiceId
		})
		if index < 0 {
			return BookingWindow{}, false
		}
		service = &feed.Services[index]
	}

	closes, ok := priorBookingTime(travelDate, rule.PriorNoticeLastDay, rule.PriorNoticeLastTime, service)
	if !ok {
		return BookingWindow{}, false
	}
	window := BookingWindow{ClosesAt: closes}
	if rule.PriorNoticeStartDay == nil && rule.PriorNoticeStartTime == nil {
		return window, true
	}
	opens, ok := priorBookingTime(travelDate, rule.PriorNoticeStartDay, rule.PriorNoticeStartTime, service)
	if !ok || opens.After(closes) {
		return BookingWindow{}, false
	}
	window.OpensAt = opens
	return window, true
}

// SameDayBookingWindow reports the advance booking window for a same-day
// rule and a known pickup instant. Supply the travel service date in the
// agency timezone, even if the actual pickup is after midnight. Minute-based
// notice is measured as elapsed time before pickup. When the rule supplies
// a prior-day opening time instead, it uses the travel service date.
func (rule BookingRule) SameDayBookingWindow(serviceDate, pickup time.Time) (BookingWindow, bool) {
	minimum := rule.PriorNoticeDurationMin
	if rule.Type != BookingType_SameDay || serviceDate.IsZero() || pickup.IsZero() || minimum == nil || *minimum < 0 {
		return BookingWindow{}, false
	}
	pickup = pickup.In(serviceDate.Location())
	window := BookingWindow{ClosesAt: pickup.Add(-time.Duration(*minimum) * time.Minute)}
	startDay, startTime := rule.PriorNoticeStartDay, rule.PriorNoticeStartTime
	if maximum := rule.PriorNoticeDurationMax; maximum != nil {
		if *maximum < *minimum || startDay != nil || startTime != nil {
			return BookingWindow{}, false
		}
		window.OpensAt = pickup.Add(-time.Duration(*maximum) * time.Minute)
	} else if startDay != nil || startTime != nil {
		if startDay == nil || *startDay < 0 || startTime == nil || *startTime < 0 {
			return BookingWindow{}, false
		}
		opens, ok := bookingTimeOnCalendarDay(serviceDate, *startDay, *startTime)
		if !ok || opens.After(window.ClosesAt) {
			return BookingWindow{}, false
		}
		window.OpensAt = opens
	}
	return window, true
}

func priorBookingTime(travelDate time.Time, days *int32, offset *time.Duration, service *Service) (time.Time, bool) {
	if days == nil || *days < 1 || offset == nil || *offset < 0 {
		return time.Time{}, false
	}
	if service == nil {
		return bookingTimeOnCalendarDay(travelDate, *days, *offset)
	}

	// Compare dates as civil days in the travel location. GTFS calendar
	// dates themselves have no timezone.
	localDate := func(date time.Time) time.Time {
		year, month, day := date.Date()
		return time.Date(year, month, day, 12, 0, 0, 0, travelDate.Location())
	}
	first, last := service.StartDate, service.EndDate
	for _, date := range service.AddedDates {
		if first.IsZero() || date.Before(first) {
			first = date
		}
		if date.After(last) {
			last = date
		}
	}
	if first.IsZero() || last.IsZero() {
		return time.Time{}, false
	}

	earliest := localDate(first)
	day := localDate(travelDate).AddDate(0, 0, -1)
	if latest := localDate(last); day.After(latest) {
		day = latest
	}
	remaining := *days
	for ; !day.Before(earliest); day = day.AddDate(0, 0, -1) {
		if service.ActiveOn(day) {
			remaining--
			if remaining == 0 {
				return ServiceTime(day, *offset), true
			}
		}
	}
	return time.Time{}, false
}

func bookingTimeOnCalendarDay(travelDate time.Time, days int32, offset time.Duration) (time.Time, bool) {
	// Move the calendar label before resolving it in the agency timezone.
	// Adding directly to local midnight can select the previous civil day.
	year, month, day := travelDate.Date()
	label := time.Date(year, month, day, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -int(days))
	if label.Year() < 1 {
		return time.Time{}, false
	}
	date, err := parseServiceDate(label.Format("20060102"), travelDate.Location())
	if err != nil {
		return time.Time{}, false
	}
	return ServiceTime(date, offset), true
}
