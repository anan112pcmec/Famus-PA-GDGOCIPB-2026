// Package aimodel = daftar model AI yang diizinkan dan tugas yang boleh dikerjakan tiap model.
package aimodel

import "slices"

type Capability string

const (
	AnalyzeText      Capability = "analyze_text"      // analisa pesan teks
	AnalyzeMedia     Capability = "analyze_media"     // analisa pesan + media
	Reply            Capability = "reply"             // membalas pesan
	SummarizeAnalyze Capability = "summarize_analyze" // tanya jawab AI, klasifikasi kontak/grup/komunitas
)

const (
	Gemma3_27B       = "gemma-3-27b-it"
	Gemini35Lite     = "gemini-3.5-flash-lite"
	Gemini38Flash    = "gemini-3.8-flash"
	GeminiHelium     = "gemini-helium"
	Gemma4_26B_A4B   = "gemma-4-26b-a4b-it"
	ModeSafe         = "safe_well_monitoring"
	ModeUnsafe       = "unsafe_realtime_monitoring"
	DefaultTextModel = Gemma3_27B
)

var catalog = map[string][]Capability{
	Gemma3_27B:     {AnalyzeText, Reply},
	Gemini35Lite:   {AnalyzeText, AnalyzeMedia, Reply},
	Gemini38Flash:  {SummarizeAnalyze, AnalyzeText, AnalyzeMedia, Reply},
	GeminiHelium:   {SummarizeAnalyze},
	Gemma4_26B_A4B: {AnalyzeText, Reply},
}

func Known(model string) bool { _, ok := catalog[model]; return ok }

// Allows true kalau model boleh mengerjakan semua capability yang diminta.
func Allows(model string, caps ...Capability) bool {
	have, ok := catalog[model]
	if !ok {
		return false
	}
	for _, c := range caps {
		if !slices.Contains(have, c) {
			return false
		}
	}
	return true
}

// ValidMode memeriksa nama mode monitoring.
func ValidMode(mode string) bool { return mode == ModeSafe || mode == ModeUnsafe }
