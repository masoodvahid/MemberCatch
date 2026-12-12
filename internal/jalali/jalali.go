// Package jalali converts between Gregorian and Jalali (Solar Hijri) dates and holds the Tehran time zone.
package jalali

import (
	"fmt"
	"time"
	_ "time/tzdata" // embedded zone database: Asia/Tehran works even without system tzdata
)

// Tehran is the time zone used for every date shown or bucketed in the app.
var Tehran = mustZone("Asia/Tehran")

func mustZone(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.FixedZone("IRST", 3*3600+1800) // Iran has no DST since 2022
	}
	return loc
}

// FromGregorian returns the Jalali year, month and day.
func FromGregorian(gy, gm, gd int) (jy, jm, jd int) {
	gdm := []int{0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334}
	gy2 := gy
	if gm > 2 {
		gy2 = gy + 1
	}
	days := 355666 + 365*gy + (gy2+3)/4 - (gy2+99)/100 + (gy2+399)/400 + gd + gdm[gm-1]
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

// ToGregorian returns the Gregorian year, month and day.
func ToGregorian(jy, jm, jd int) (gy, gm, gd int) {
	jy += 1595
	days := -355668 + 365*jy + (jy/33)*8 + ((jy%33)+3)/4 + jd
	if jm < 7 {
		days += (jm - 1) * 31
	} else {
		days += (jm-7)*30 + 186
	}
	gy = 400 * (days / 146097)
	days %= 146097
	if days > 36524 {
		days--
		gy += 100 * (days / 36524)
		days %= 36524
		if days >= 365 {
			days++
		}
	}
	gy += 4 * (days / 1461)
	days %= 1461
	if days > 365 {
		gy += (days - 1) / 365
		days = (days - 1) % 365
	}
	gd = days + 1
	leap := (gy%4 == 0 && gy%100 != 0) || gy%400 == 0
	feb := 28
	if leap {
		feb = 29
	}
	ml := []int{31, feb, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	gm = 1
	for gm <= 12 && gd > ml[gm-1] {
		gd -= ml[gm-1]
		gm++
	}
	return
}

// Date formats t (in Tehran time) as 1405/09/21.
func Date(t time.Time) string {
	t = t.In(Tehran)
	y, m, d := FromGregorian(t.Year(), int(t.Month()), t.Day())
	return fmt.Sprintf("%04d/%02d/%02d", y, m, d)
}

// Month formats t (in Tehran time) as 1405/09.
func Month(t time.Time) string {
	t = t.In(Tehran)
	y, m, _ := FromGregorian(t.Year(), int(t.Month()), t.Day())
	return fmt.Sprintf("%04d/%02d", y, m)
}
