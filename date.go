package main

import (
	"fmt"
	"strings"
	"time"
)

// jalaliMonths and jalaliWeekdays (weekday index 0 = Sunday).
var jalaliMonths = [...]string{
	"فروردین", "اردیبهشت", "خرداد", "تیر", "مرداد", "شهریور",
	"مهر", "آبان", "آذر", "دی", "بهمن", "اسفند",
}

var jalaliWeekdays = [...]string{
	"یکشنبه", "دوشنبه", "سه‌شنبه", "چهارشنبه", "پنجشنبه", "جمعه", "شنبه",
}

// gregorianToJalali converts a Gregorian date to the Solar Hijri calendar.
func gregorianToJalali(gy, gm, gd int) (jy, jm, jd int) {
	gDaysInMonth := [...]int{0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334}
	gy2 := gy
	if gm > 2 {
		gy2++
	}
	days := 355666 + 365*gy + (gy2+3)/4 - (gy2+99)/100 + (gy2+399)/400 + gd + gDaysInMonth[gm-1]
	jy = -1595 + 33*(days/12053)
	days %= 12053
	jy += 4 * (days / 1461)
	days %= 1461
	if days > 365 {
		jy += (days - 1) / 365
		days = (days - 1) % 365
	}
	if days < 186 {
		jm = 1 + days/31
		jd = 1 + days%31
	} else {
		jm = 7 + (days-186)/30
		jd = 1 + (days-186)%30
	}
	return
}

func toPersianDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune('۰' + (r - '0'))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// formatDate renders the date line according to the selected locale.
func formatDate(t time.Time, locale, layout string) string {
	if locale == "fa" {
		jy, jm, jd := gregorianToJalali(t.Year(), int(t.Month()), t.Day())
		wd := jalaliWeekdays[int(t.Weekday())]
		return toPersianDigits(fmt.Sprintf("%s %d %s %d", wd, jd, jalaliMonths[jm-1], jy))
	}
	if layout == "" {
		layout = "Monday, 02 January 2006"
	}
	return t.Format(layout)
}
