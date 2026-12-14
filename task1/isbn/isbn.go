package isbn

import "strings"

func Clean(s string) string {
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, " ", "")
	return s
}

func digitValue(c byte, last bool) (int, bool) {
	if c >= '0' && c <= '9' {
		return int(c - '0'), true
	}
	if last && (c == 'X' || c == 'x') {
		return 10, true
	}
	return 0, false
}

func Valid10(s string) bool {
	s = Clean(s)
	if len(s) != 10 {
		return false
	}
	sum := 0
	for i := 0; i < 10; i++ {
		d, ok := digitValue(s[i], i == 9)
		if !ok {
			return false
		}
		sum += d * (10 - i)
	}
	return sum%11 == 0
}

func CheckDigit(first9 string) (byte, bool) {
	first9 = Clean(first9)
	if len(first9) != 9 {
		return 0, false
	}
	sum := 0
	for i := 0; i < 9; i++ {
		d, ok := digitValue(first9[i], false)
		if !ok {
			return 0, false
		}
		sum += d * (10 - i)
	}
	r := (11 - sum%11) % 11
	if r == 10 {
		return 'X', true
	}
	return byte('0' + r), true
}
