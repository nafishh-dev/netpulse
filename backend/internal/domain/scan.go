package domain

type ScanStatus string

const (
	ScanStatusUp   ScanStatus = "UP"
	ScanStatusDown ScanStatus = "DOWN"
)

type SecurityGrade string

const (
	GradeA SecurityGrade = "A"
	GradeB SecurityGrade = "B"
	GradeC SecurityGrade = "C"
	GradeD SecurityGrade = "D"
	GradeF SecurityGrade = "F"
)

type HeaderAssessment struct {
	Name    string `json:"name"`
	Present bool   `json:"present"`
	Value   string `json:"value"`
	Score   int    `json:"score"`
}

type ScanResult struct {
	Status        ScanStatus         `json:"status"`
	StatusCode    int                `json:"status_code"`
	LatencyMS     int                `json:"latency_ms"`
	SecurityScore int                `json:"security_score"`
	Grade         SecurityGrade      `json:"grade"`
	Headers       []HeaderAssessment `json:"headers"`
}
