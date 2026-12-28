package rules

import (
	"strings"
)

type LeadScore string

const (
	ScoreHot  LeadScore = "HOT"
	ScoreWarm LeadScore = "WARM"
	ScoreCold LeadScore = "COLD"
)

var hotKeywords = []string{
	"emergency", "pain", "bleed", "urgent", "now", "today", "severe", "hurt",
}

var warmKeywords = []string{
	"appointment", "book", "schedule", "price", "cost", "consult", "available", "tomorrow",
}

func ScoreMessage(message string) LeadScore {
	lower := strings.ToLower(message)

	for _, kw := range hotKeywords {
		if strings.Contains(lower, kw) {
			return ScoreHot
		}
	}

	for _, kw := range warmKeywords {
		if strings.Contains(lower, kw) {
			return ScoreWarm
		}
	}

	return ScoreCold
}
