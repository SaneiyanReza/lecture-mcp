package lecture

import "sort"

type SpeechGap struct {
	StartMS int64 `json:"start_ms"`
	EndMS   int64 `json:"end_ms"`
}

// RecognitionCoverage is an interval summary, not an ASR confidence score.
// Empty spans may represent genuine silence, omitted speech, capture gaps, or
// recognition failure. Completed inference is not proof of complete coverage.
type RecognitionCoverage struct {
	FirstSegmentMS       int64       `json:"first_segment_ms"`
	LastSegmentMS        int64       `json:"last_segment_ms"`
	RecognizedIntervalMS int64       `json:"recognized_interval_ms"`
	LongGapCount         int         `json:"long_gap_count"`
	LargestGaps          []SpeechGap `json:"largest_unrecognized_gaps"`
	Meaning              string      `json:"meaning"`
}

func coverageOf(m Manifest) *RecognitionCoverage {
	if len(m.Transcript) == 0 || m.DurationMS <= 0 {
		return nil
	}
	spans := make([]SpeechGap, 0, len(m.Transcript))
	for _, s := range m.Transcript {
		start, end := max(int64(0), s.StartMS), min(m.DurationMS, s.EndMS)
		if end > start {
			spans = append(spans, SpeechGap{start, end})
		}
	}
	if len(spans) == 0 {
		return nil
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].StartMS < spans[j].StartMS })
	out := &RecognitionCoverage{FirstSegmentMS: spans[0].StartMS, LargestGaps: []SpeechGap{}, Meaning: "Intervals of recognized text only, not a measure of audible speech or ASR accuracy. Gaps may be silence, missing audio, or missed speech."}
	gaps := []SpeechGap{}
	addGap := func(a, b int64) {
		if b-a >= 30000 {
			gaps = append(gaps, SpeechGap{a, b})
		}
	}
	end := int64(0)
	addGap(0, spans[0].StartMS)
	for i, s := range spans {
		if s.StartMS > end {
			if i > 0 {
				addGap(end, s.StartMS)
			}
			out.RecognizedIntervalMS += s.EndMS - s.StartMS
			end = s.EndMS
		} else if s.EndMS > end {
			out.RecognizedIntervalMS += s.EndMS - end
			end = s.EndMS
		}
	}
	out.LastSegmentMS = end
	// An unfinished transcript has no right-hand coverage claim yet.
	if m.TranscriptState != "partial" {
		addGap(end, m.DurationMS)
	}
	out.LongGapCount = len(gaps)
	sort.SliceStable(gaps, func(i, j int) bool { return gaps[i].EndMS-gaps[i].StartMS > gaps[j].EndMS-gaps[j].StartMS })
	if len(gaps) > 10 {
		gaps = gaps[:10]
	}
	out.LargestGaps = append(out.LargestGaps, gaps...)
	return out
}
