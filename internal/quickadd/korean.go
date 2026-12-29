package quickadd

import (
	"regexp"
	"strconv"

	"golang.org/x/text/unicode/norm"
)

var (
	koreanMonthRE = regexp.MustCompile(`^(\d{1,2})월$`)
	koreanDayRE   = regexp.MustCompile(`^(\d{1,2})일$`)
	koreanHourRE  = regexp.MustCompile(`^(\d{1,2})시$`)
	koreanMinRE   = regexp.MustCompile(`^(\d{1,2})분$`)
)

func koreanToken(tokens []token, j int) string {
	if t := tok(tokens, j); t != nil {
		return norm.NFC.String(t.norm)
	}
	return ""
}

func koreanClockAt(tokens []token, j int, v *Vocab) (string, int, bool) {
	offset, pm, period := meridiem(tokens, j, v)
	hour := koreanHourRE.FindStringSubmatch(koreanToken(tokens, j+offset))
	if hour == nil {
		return "", 0, false
	}
	h, _ := strconv.Atoi(hour[1])
	n, m := offset+1, 0
	next := koreanToken(tokens, j+n)
	if next == "반" {
		n++
		m = 30
	} else if minute := koreanMinRE.FindStringSubmatch(next); minute != nil {
		n++
		m, _ = strconv.Atoi(minute[1])
	}
	if m > 59 || h > 23 || (period && (h < 1 || h > 12)) {
		return "", 0, false
	}
	if period {
		h = to24(h, pm)
	}
	return clock(h, m), n, true
}
