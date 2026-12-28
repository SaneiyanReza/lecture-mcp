package lecture

import (
	"context"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const speakerFixture = `<root>
<Message time="0"><Object><id>1</id><role>owner</role><name>private name</name></Object><Object><id>2</id><role>viewer</role><name>private name</name></Object></Message>
<Message time="0"><String>streamAdded</String><Object><streamPublisherID>1</streamPublisherID><streamName>cameraVoip_0_1</streamName><startTime>0</startTime></Object></Message>
<Message time="1000"><String>streamAdded</String><Object><streamPublisherID>2</streamPublisherID><streamName>cameraVoip_0_2</streamName><startTime>1000</startTime></Object></Message>
<Message time="1800"><Object><id>2</id><role>presenter</role></Object></Message>
<Message time="2000"><String>streamAdded</String><Object><streamPublisherID>2</streamPublisherID><streamName>cameraVoip_0_3</streamName><startTime>2000</startTime></Object></Message>
<Message time="3000"/>
</root>`

func TestSpeakerRolesAtStreamStart(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "mainstream.xml")
	if err := os.WriteFile(main, []byte(speakerFixture), 0600); err != nil {
		t.Fatal(err)
	}
	files := []string{main, filepath.Join(dir, "cameraVoip_0_1.flv"), filepath.Join(dir, "cameraVoip_0_2.flv"), filepath.Join(dir, "cameraVoip_0_3.flv")}
	ss, dur := streams(files)
	if len(ss) != 3 || dur != 3000 || ss[0].Role != "owner" || ss[1].Role != "viewer" || ss[2].Role != "presenter" {
		t.Fatalf("bad role timeline: %+v", ss)
	}
	for focus, want := range map[string]int{"all": 3, "hosts": 1, "presenters": 2, "speaker:2": 2, "speaker:77": 0} {
		if got := len(selectFocus(ss, focus)); got != want {
			t.Fatalf("%s: got %d, want %d", focus, got, want)
		}
	}
	summaries := summarizeSpeakers(ss)
	if len(summaries) != 2 || summaries[1].Streams != 2 || strings.Join(summaries[1].Roles, ",") != "presenter,viewer" {
		t.Fatalf("unexpected summaries: %+v", summaries)
	}
	for _, bad := range []string{"speaker:../private", "speaker:alice", "professor", "speaker:1/2"} {
		if _, err := AudioFocus(bad); err == nil {
			t.Fatalf("accepted invalid focus %s", bad)
		}
	}
}
func TestFocusedMixPreservesTimeAndExcludesOtherUser(t *testing.T) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("FFmpeg unavailable")
	}
	dir := t.TempDir()
	var ss []audioStream
	for i, role := range []string{"owner", "viewer"} {
		p := filepath.Join(dir, role+".flv")
		cmd := exec.Command(ff, "-nostdin", "-v", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=0.5", "-c:a", "libmp3lame", "-f", "flv", p)
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("fixture creation: %v %s", err, b)
		}
		ss = append(ss, audioStream{Path: p, Start: int64(i * 1000), Publisher: []string{"1", "2"}[i], Role: role})
	}
	for name, focus := range map[string]string{"all.wav": "all", "host.wav": "hosts"} {
		got, dur, _, err := mixSelectedAudio(context.Background(), ff, selectFocus(ss, focus), 2000, dir, name)
		if err != nil || got != name || dur != 2000 {
			t.Fatalf("mix: %s %d %v", got, dur, err)
		}
		wav, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		energy := func(start, end int) int {
			total := 0
			for i := 44 + start*sampleRate*2/1000; i < 44+end*sampleRate*2/1000; i += 2 {
				n := int(int16(binary.LittleEndian.Uint16(wav[i:])))
				if n < 0 {
					n = -n
				}
				total += n
			}
			return total
		}
		if energy(100, 400) == 0 {
			t.Fatal("host signal missing")
		}
		if (energy(1100, 1400) > 0) != (focus == "all") {
			t.Fatalf("wrong other-speaker signal for %s", focus)
		}
	}
}
func TestFocusedTranscriptMissingPublisherFailsWithoutFallback(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "raw"), 0700); err != nil {
		t.Fatal(err)
	}
	m := Manifest{Audio: "lecture.wav"}
	if _, err := transcribeFocused(context.Background(), dir, &m, Options{AudioFocus: "speaker:999"}); err == nil || !strings.Contains(err.Error(), "no audio streams match") {
		t.Fatalf("expected explicit missing focus failure, got %v", err)
	}
}
