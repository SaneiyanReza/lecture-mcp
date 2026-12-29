package lecture

import "testing"

func TestRecognitionCoverageBoundsOverlapAndGaps(t *testing.T) {
	m := Manifest{DurationMS: 240000, TranscriptState: "complete", Transcript: []Segment{{StartMS: 40000, EndMS: 50000}, {StartMS: 45000, EndMS: 60000}, {StartMS: 110000, EndMS: 120000}, {StartMS: 200000, EndMS: 250000}}}
	c := coverageOf(m)
	if c == nil || c.FirstSegmentMS != 40000 || c.LastSegmentMS != 240000 || c.RecognizedIntervalMS != 70000 || c.LongGapCount != 3 || c.LargestGaps[0] != (SpeechGap{120000, 200000}) {
		t.Fatalf("bad coverage: %+v", c)
	}
	m.TranscriptState = "partial"
	m.Transcript = m.Transcript[:2]
	c = coverageOf(m)
	if c.LongGapCount != 1 || c.LastSegmentMS != 60000 {
		t.Fatalf("partial coverage falsely marks unprocessed trailing time: %+v", c)
	}
	if coverageOf(Manifest{DurationMS: 10000}) != nil {
		t.Fatal("empty transcript gives coverage claim")
	}
}
