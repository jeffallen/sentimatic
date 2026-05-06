package srv

import "fmt"

type Lang struct {
	Code           string
	Title          string
	Subtitle       string
	Placeholder    string
	AnalyzeBtn     string
	RecentTitle    string
	EmptyState     string
	ClickReveal    string
	Hide           string
	ErrorEmpty     string
	ErrorTooLong   string
	ErrorFailed    string
	JustNow        string
	MinAgo         string
	MinsAgo        string
	HourAgo        string
	HoursAgo       string
	DayAgo         string
	DaysAgo        string
	Positive       string
	Negative       string
	Neutral        string
	Mixed          string
	Profane        string
}

var langs = map[string]Lang{
	"fr": {
		Code:           "fr",
		Title:          "\U0001F3AD Sentimatic",
		Subtitle:       "C'est quoi l'ambiance\u202f? Entrez du texte pour le savoir.",
		Placeholder:    "Tapez quelque chose ici\u2026 Comment vous sentez-vous aujourd'hui\u202f?",
		AnalyzeBtn:     "\u2728 Analyser le sentiment",
		RecentTitle:    "Analyses récentes",
		EmptyState:     "\U0001F446 Soumettez du texte ci-dessus pour commencer\u202f!",
		ClickReveal:    "Cliquer pour révéler",
		Hide:           "Masquer",
		ErrorEmpty:     "Veuillez entrer du texte",
		ErrorTooLong:   "Texte trop long (max 2000 caractères)",
		ErrorFailed:    "L'analyse a échoué, veuillez réessayer",
		JustNow:        "à l'instant",
		MinAgo:         "il y a 1 min",
		MinsAgo:        "il y a %d min",
		HourAgo:        "il y a 1 heure",
		HoursAgo:       "il y a %d heures",
		DayAgo:         "il y a 1 jour",
		DaysAgo:        "il y a %d jours",
		Positive:       "POSITIF",
		Negative:       "NÉGATIF",
		Neutral:        "NEUTRE",
		Mixed:          "MITIGÉ",
		Profane:        "VULGAIRE",
	},
	"en": {
		Code:           "en",
		Title:          "\U0001F3AD Sentimatic",
		Subtitle:       "What's the vibe? Enter some text and find out.",
		Placeholder:    "Type something here\u2026 How are you feeling today?",
		AnalyzeBtn:     "\u2728 Analyze Sentiment",
		RecentTitle:    "Recent Analyses",
		EmptyState:     "\U0001F446 Submit some text above to get started!",
		ClickReveal:    "Click to reveal",
		Hide:           "Hide",
		ErrorEmpty:     "Please enter some text",
		ErrorTooLong:   "Text too long (max 2000 chars)",
		ErrorFailed:    "Analysis failed, please try again",
		JustNow:        "just now",
		MinAgo:         "1 min ago",
		MinsAgo:        "%d mins ago",
		HourAgo:        "1 hour ago",
		HoursAgo:       "%d hours ago",
		DayAgo:         "1 day ago",
		DaysAgo:        "%d days ago",
		Positive:       "POSITIVE",
		Negative:       "NEGATIVE",
		Neutral:        "NEUTRAL",
		Mixed:          "MIXED",
		Profane:        "PROFANE",
	},
}

func getLang(code string) Lang {
	if l, ok := langs[code]; ok {
		return l
	}
	return langs["fr"]
}

func localTimeAgo(l Lang, d float64, unit string) string {
	n := int(d)
	switch unit {
	case "min":
		if n == 1 {
			return l.MinAgo
		}
		return fmt.Sprintf(l.MinsAgo, n)
	case "hour":
		if n == 1 {
			return l.HourAgo
		}
		return fmt.Sprintf(l.HoursAgo, n)
	case "day":
		if n == 1 {
			return l.DayAgo
		}
		return fmt.Sprintf(l.DaysAgo, n)
	}
	return l.JustNow
}

func localSentimentLabel(l Lang, badge string) string {
	switch badge {
	case "positive":
		return l.Positive
	case "negative":
		return l.Negative
	case "mixed":
		return l.Mixed
	case "profane":
		return l.Profane
	default:
		return l.Neutral
	}
}
