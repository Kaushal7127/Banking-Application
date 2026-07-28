package main

import "strings"

func validPhone(phone string) bool {

	if len(phone) != 10 {
		return false
	}

	for _, ch := range phone {
		if ch < '0' || ch > '9' {
			return false
		}
	}

	return true
}

func validEmail(email string) bool {

	if strings.Contains(email, "@") && strings.Contains(email, ".") {
		return true
	}

	return false
}
