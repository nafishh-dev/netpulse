package scanner

import (
	"net/http"
	"strings"
	"testing"

	"github.com/nafishh-dev/netpulse/backend/internal/domain"
)

func TestGradeHeadersScoresAndGrades(t *testing.T) {
	tests := []struct {
		headerCount int
		wantScore   int
		wantGrade   domain.SecurityGrade
	}{
		{headerCount: 0, wantScore: 0, wantGrade: domain.GradeF},
		{headerCount: 1, wantScore: 20, wantGrade: domain.GradeF},
		{headerCount: 2, wantScore: 40, wantGrade: domain.GradeD},
		{headerCount: 3, wantScore: 60, wantGrade: domain.GradeC},
		{headerCount: 4, wantScore: 80, wantGrade: domain.GradeB},
		{headerCount: 5, wantScore: 100, wantGrade: domain.GradeA},
	}

	for _, test := range tests {
		t.Run(string(rune('0'+test.headerCount))+"_headers", func(t *testing.T) {
			headers := make(http.Header)
			for _, name := range securityHeaders[:test.headerCount] {
				headers.Set(name, "enabled")
			}
			assessments, score, grade := GradeHeaders(headers)
			if score != test.wantScore {
				t.Errorf("score = %d, want %d", score, test.wantScore)
			}
			if grade != test.wantGrade {
				t.Errorf("grade = %q, want %q", grade, test.wantGrade)
			}
			if len(assessments) != len(securityHeaders) {
				t.Fatalf("got %d header assessments, want %d", len(assessments), len(securityHeaders))
			}
			for index, assessment := range assessments {
				wantPresent := index < test.headerCount
				if assessment.Present != wantPresent {
					t.Errorf("assessment %q present = %v, want %v", assessment.Name, assessment.Present, wantPresent)
				}
				wantHeaderScore := 0
				if wantPresent {
					wantHeaderScore = 20
				}
				if assessment.Score != wantHeaderScore {
					t.Errorf("assessment %q score = %d, want %d", assessment.Name, assessment.Score, wantHeaderScore)
				}
			}
		})
	}
}

func TestGradeForScoreBoundaries(t *testing.T) {
	tests := []struct {
		score int
		grade domain.SecurityGrade
	}{
		{score: 0, grade: domain.GradeF},
		{score: 39, grade: domain.GradeF},
		{score: 40, grade: domain.GradeD},
		{score: 59, grade: domain.GradeD},
		{score: 60, grade: domain.GradeC},
		{score: 74, grade: domain.GradeC},
		{score: 75, grade: domain.GradeB},
		{score: 89, grade: domain.GradeB},
		{score: 90, grade: domain.GradeA},
		{score: 100, grade: domain.GradeA},
	}
	for _, test := range tests {
		if got := GradeForScore(test.score); got != test.grade {
			t.Errorf("GradeForScore(%d) = %q, want %q", test.score, got, test.grade)
		}
	}
}

func TestGradeHeadersIsCaseInsensitive(t *testing.T) {
	headers := http.Header{
		"strict-transport-security": {"max-age=31536000"},
		"cOnTeNt-SeCuRiTy-PoLiCy":   {"default-src 'self'"},
		"x-frame-options":           {"DENY"},
		"x-content-type-options":    {"nosniff"},
		"referrer-policy":           {"no-referrer"},
	}

	_, score, grade := GradeHeaders(headers)
	if score != 100 || grade != domain.GradeA {
		t.Fatalf("score and grade = %d/%s, want 100/A", score, grade)
	}
}

func TestGradeHeadersRejectsEmptyOrControlOnlyValues(t *testing.T) {
	headers := http.Header{
		"Strict-Transport-Security": {""},
		"Content-Security-Policy":   {" \t "},
		"X-Frame-Options":           {"\x00\r\n\x7f"},
	}

	assessments, score, grade := GradeHeaders(headers)
	if score != 0 || grade != domain.GradeF {
		t.Fatalf("score and grade = %d/%s, want 0/F", score, grade)
	}
	for _, assessment := range assessments[:3] {
		if assessment.Present {
			t.Errorf("header %q with invalid value marked present", assessment.Name)
		}
	}
}

func TestSanitizeHeaderValueRemovesControlCharacters(t *testing.T) {
	got := sanitizeHeaderValue("safe\r\n\x00\x7f\u0085value")
	if want := "safevalue"; got != want {
		t.Fatalf("sanitizeHeaderValue() = %q, want %q", got, want)
	}
}

func TestSanitizeHeaderValueTruncatesByRune(t *testing.T) {
	input := strings.Repeat("é", maxHeaderValueRunes+1)
	got := sanitizeHeaderValue(input)
	if runeCount := len([]rune(got)); runeCount != maxHeaderValueRunes {
		t.Fatalf("got %d runes, want %d", runeCount, maxHeaderValueRunes)
	}
	if !strings.HasSuffix(got, "é") {
		t.Fatal("sanitized value did not preserve the final complete multi-byte rune")
	}
}

func TestGradeHeadersSanitizesXSSPayloadAfterScoring(t *testing.T) {
	headers := http.Header{"Content-Security-Policy": {"<script>alert(1)</script>\r\n"}}
	assessments, score, _ := GradeHeaders(headers)
	if score != 20 || !assessments[1].Present {
		t.Fatalf("raw header should score as present before sanitization: score=%d assessment=%+v", score, assessments[1])
	}
	if got, want := assessments[1].Value, "<script>alert(1)</script>"; got != want {
		t.Fatalf("sanitized value = %q, want %q", got, want)
	}
}
