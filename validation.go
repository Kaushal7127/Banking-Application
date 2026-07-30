package main

import "regexp"

func validPhone(phone string) bool {

	phoneRegex := regexp.MustCompile(`^[0-9]{10}$`)

	return phoneRegex.MatchString(phone)
}

func validEmail(email string) bool {

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

	return emailRegex.MatchString(email)
}
