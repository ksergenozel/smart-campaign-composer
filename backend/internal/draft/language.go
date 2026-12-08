package draft

func LanguageName(code string) string {
	switch code {
	case "tr":
		return "Turkish"
	case "en":
		return "English"
	case "fr":
		return "French"
	case "it":
		return "Italian"
	case "de":
		return "German"
	default:
		return ""
	}
}
