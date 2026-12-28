package lecture

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

const sampleRate = 16000
const maxDurationMS int64 = 12 * 60 * 60 * 1000

type audioStream struct {
	Path      string
	Start     int64
	Publisher string
	Role      string
}

func streams(files []string) ([]audioStream, int64) {
	var main string
	paths := map[string]string{}
	for _, p := range files {
		base := strings.ToLower(filepath.Base(p))
		paths[base] = p
		if base == "mainstream.xml" {
			main = p
		}
	}
	var result []audioStream
	var dur int64
	if main != "" {
		r, e := parseXML(main)
		if e == nil {
			seen := map[string]bool{}
			roles := map[string]string{}
			r.walk("Message", func(m *node) {
				t := m.millis()
				if t > dur {
					dur = t
				}
				// Capture only numeric publisher IDs and recognized room roles; never names or logins.
				m.walk("Object", func(o *node) {
					id, role := o.field("id"), strings.ToLower(o.field("role"))
					if speakerIDPattern.MatchString(id) && (role == "owner" || role == "host" || role == "presenter" || role == "viewer" || role == "participant") {
						roles[id] = role
					}
				})
				if m.child("String").value() != "streamAdded" {
					return
				}
				m.walk("Object", func(o *node) {
					name := strings.ToLower(filepath.Base(o.field("streamName")))
					if name == "." || name == "" {
						return
					}
					p := paths[name+".flv"]
					if p == "" || seen[p] {
						return
					}
					if !strings.HasPrefix(name, "cameravoip") && !strings.HasPrefix(name, "voip") {
						return
					}
					seen[p] = true
					start := int64(o.num("startTime", float64(t)))
					if start < 0 {
						start = 0
					}
					publisher := o.field("streamPublisherID")
					if !speakerIDPattern.MatchString(publisher) {
						publisher = ""
					}
					result = append(result, audioStream{Path: p, Start: start, Publisher: publisher, Role: roles[publisher]})
				})
			})
		}
	}
	if len(result) == 0 {
		// A single standalone audio stream can be safely placed at zero.
		var candidates []string
		for _, p := range files {
			n := strings.ToLower(filepath.Base(p))
			if strings.HasSuffix(n, ".flv") && (strings.HasPrefix(n, "voip") || strings.HasPrefix(n, "cameravoip")) {
				candidates = append(candidates, p)
			}
		}
		if len(candidates) == 1 {
			result = append(result, audioStream{Path: candidates[0]})
		}
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].Start < result[j].Start })
	return result, dur
}
func mixAudio(ctx context.Context, ffmpeg string, files []string, dir string) (string, int64, []string, error) {
	ss, dur := streams(files)
	return mixSelectedAudio(ctx, ffmpeg, ss, dur, dir, "lecture.wav")
}

func mixSelectedAudio(ctx context.Context, ffmpeg string, ss []audioStream, dur int64, dir, name string) (string, int64, []string, error) {
	if len(ss) == 0 {
		return "", dur, []string{"No timed audio streams recognized."}, nil
	}
	if dur > maxDurationMS {
		return "", 0, nil, errors.New("recording exceeds 12 hour limit")
	}
	if ffmpeg == "" {
		ffmpeg = "ffmpeg"
	}
	executable, e := exec.LookPath(ffmpeg)
	if e != nil {
		return "", dur, []string{"FFmpeg unavailable: audio and transcript not extracted."}, nil
	}
	output := filepath.Join(dir, name)
	f, e := os.OpenFile(output, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if e != nil {
		return "", 0, nil, e
	}
	keep := false
	defer func() {
		f.Close()
		if !keep {
			_ = os.Remove(output)
		}
	}()
	if e = f.Truncate(44 + dur*sampleRate*2/1000); e != nil {
		return "", 0, nil, e
	}
	var success, failed int
	var maxEnd int64
	for _, s := range ss {
		if e = ctx.Err(); e != nil {
			return "", dur, nil, e
		}
		if s.Start > maxDurationMS {
			failed++
			continue
		}
		// Each stream has its own timestamps; preserve gap/silence within that stream.
		cmd := exec.CommandContext(ctx, executable, "-nostdin", "-v", "error", "-copyts", "-i", s.Path, "-map", "0:a:0", "-af", "aresample=async=1:first_pts=0", "-ar", "16000", "-ac", "1", "-f", "s16le", "pipe:1")
		cmd.Stderr = io.Discard
		out, err := cmd.StdoutPipe()
		if err != nil {
			failed++
			continue
		}
		if err = cmd.Start(); err != nil {
			failed++
			continue
		}
		offset := int64(44) + s.Start*sampleRate/1000*2
		end, err := overlay(f, out, offset, 44+maxDurationMS*sampleRate*2/1000)
		if err != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return "", dur, nil, err
		}
		if err = cmd.Wait(); err != nil || end == offset {
			failed++
			continue
		}
		success++
		if end > maxEnd {
			maxEnd = end
		}
	}
	if success == 0 {
		f.Close()
		_ = os.Remove(output)
		return "", dur, []string{"No decodable audio streams."}, nil
	}
	dataLen := dur * sampleRate * 2 / 1000
	if maxEnd-44 > dataLen {
		dataLen = maxEnd - 44
	}
	if e = f.Truncate(44 + dataLen); e != nil {
		return "", dur, nil, e
	}
	if _, e = f.WriteAt(wavHeader(uint32(dataLen)), 0); e != nil {
		return "", dur, nil, e
	}
	warnings := []string{fmt.Sprintf("Audio alignment reconstructed from stream events: %d decoded, %d unavailable/no audio. Verify uncertain timestamps.", success, failed)}
	keep = true
	return name, dataLen * 1000 / (sampleRate * 2), warnings, nil
}
func overlay(f *os.File, in io.Reader, offset, limit int64) (int64, error) {
	buffer := make([]byte, 32768)
	existing := make([]byte, len(buffer))
	for {
		n, e := io.ReadFull(in, buffer)
		if n%2 != 0 {
			return offset, errors.New("invalid PCM sample")
		}
		if n > 0 {
			if offset+int64(n) > limit {
				return offset, errors.New("audio exceeds duration limit")
			}
			clear(existing[:n])
			_, err := f.ReadAt(existing[:n], offset)
			if err != nil && err != io.EOF {
				return offset, err
			}
			for i := 0; i < n; i += 2 {
				v := int32(int16(binary.LittleEndian.Uint16(buffer[i:]))) + int32(int16(binary.LittleEndian.Uint16(existing[i:])))
				if v > 32767 {
					v = 32767
				}
				if v < -32768 {
					v = -32768
				}
				binary.LittleEndian.PutUint16(buffer[i:], uint16(int16(v)))
			}
			if _, err = f.WriteAt(buffer[:n], offset); err != nil {
				return offset, err
			}
			offset += int64(n)
		}
		if e == io.EOF || e == io.ErrUnexpectedEOF {
			return offset, nil
		}
		if e != nil {
			return offset, e
		}
	}
}
func wavHeader(n uint32) []byte {
	b := make([]byte, 44)
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:], n+36)
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], 1)
	binary.LittleEndian.PutUint32(b[24:], sampleRate)
	binary.LittleEndian.PutUint32(b[28:], sampleRate*2)
	binary.LittleEndian.PutUint16(b[32:], 2)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], n)
	return b
}
