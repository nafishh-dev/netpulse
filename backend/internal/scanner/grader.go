package scanner

import (
	"net/http"
	"sort"
	"strings"
	"unicode"

	"github.com/nafishh-dev/netpulse/backend/internal/domain"
)

var securityHeaders = [...]string{
	"Strict-Transport-Security",
	"Content-Security-Policy",
	"X-Frame-Options",
	"X-Content-Type-Options",
	"Referrer-Policy",
}

func GradeHeaders(headers http.Header) ([]domain.HeaderAssessment, int, domain.SecurityGrade) {
	assessments := make([]domain.HeaderAssessment, 0, len(securityHeaders))
	totalScore := 0
	for _, name := range securityHeaders {
		rawValues := headerValues(headers, name)
		present := false
		for _, value := range rawValues {
			if hasMeaningfulHeaderValue(value) {
				present = true
				break
			}
		}

		headerScore := 0
		if present {
			headerScore = 20
			totalScore += headerScore
		}
		assessments = append(assessments, domain.HeaderAssessment{
			Name:    name,
			Present: present,
			Value:   sanitizeHeaderValues(rawValues),
			Score:   headerScore,
		})
	}
	return assessments, totalScore, GradeForScore(totalScore)
}

func GradeForScore(score int) domain.SecurityGrade {
	switch {
	case score >= 90:
		return domain.GradeA
	case score >= 75:
		return domain.GradeB
	case score >= 60:
		return domain.GradeC
	case score >= 40:
		return domain.GradeD
	default:
		return domain.GradeF
	}
}

func headerValues(headers http.Header, name string) []string {
	keys := make([]string, 0, len(headers))
	for key := range headers {
		if strings.EqualFold(key, name) {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)

	var values []string
	for _, key := range keys {
		values = append(values, headers[key]...)
	}
	return values
}

func hasMeaningfulHeaderValue(value string) bool {
	for _, character := range value {
		if !unicode.IsControl(character) && !unicode.IsSpace(character) {
			return true
		}
	}
	return false
}
