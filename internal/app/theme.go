package app

// Color is an opaque RGB colour.
type Color struct{ R, G, B uint8 }

func rgb(v uint32) Color { return Color{uint8(v >> 16), uint8(v >> 8), uint8(v)} }

// Theme holds every colour the interface uses. Values follow the DevLang
// tokens: warm white for light, pure black for dark, one blue accent, and
// green / amber / red used only for meaning.
type Theme struct {
	Bg, Rail, Surface, Surface2, Border Color
	Text, Muted, Faint                  Color
	Accent, AccentSoft, AccentText      Color
	OnAccent                            Color
	Good, Warn, Bad                     Color
	GoodSoft, WarnSoft, BadSoft         Color
}

var LightTheme = Theme{
	Bg:         rgb(0xFAF9F6),
	Rail:       rgb(0xF2F0EA),
	Surface:    rgb(0xFFFFFF),
	Surface2:   rgb(0xF4F2ED),
	Border:     rgb(0xE1DED6),
	Text:       rgb(0x17181C),
	Muted:      rgb(0x6C7076),
	Faint:      rgb(0x9B9FA6),
	Accent:     rgb(0x0A6CFF),
	AccentSoft: rgb(0xE7EFFE),
	AccentText: rgb(0x0B57CC),
	OnAccent:   rgb(0xFFFFFF),
	Good:       rgb(0x1B7F3B),
	Warn:       rgb(0xA96A00),
	Bad:        rgb(0xC0392B),
	GoodSoft:   rgb(0xE6F4EA),
	WarnSoft:   rgb(0xFBF0DC),
	BadSoft:    rgb(0xFBEAE8),
}

var DarkTheme = Theme{
	Bg:         rgb(0x000000),
	Rail:       rgb(0x0A0A0B),
	Surface:    rgb(0x111113),
	Surface2:   rgb(0x1A1A1D),
	Border:     rgb(0x26262A),
	Text:       rgb(0xF3F4F6),
	Muted:      rgb(0x9CA0A6),
	Faint:      rgb(0x6B6F75),
	Accent:     rgb(0x3D9BFF),
	AccentSoft: rgb(0x0F2440),
	AccentText: rgb(0x86C2FF),
	OnAccent:   rgb(0x04121F),
	Good:       rgb(0x3CC46B),
	Warn:       rgb(0xEBA13C),
	Bad:        rgb(0xFF6B5F),
	GoodSoft:   rgb(0x0E2A18),
	WarnSoft:   rgb(0x2B2010),
	BadSoft:    rgb(0x2E1513),
}

// ThemeFor returns the palette for the effective mode.
func ThemeFor(dark bool) Theme {
	if dark {
		return DarkTheme
	}
	return LightTheme
}
