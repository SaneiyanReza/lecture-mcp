package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/SaneiyanReza/lecture-mcp/internal/lecture"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type startExportArgs struct {
	ID     string `json:"id" jsonschema:"Lecture ID returned by prepare_lecture"`
	Format string `json:"format" jsonschema:"mp3, wav or mp4"`
	Mode   string `json:"mode,omitempty" jsonschema:"For MP4 only: auto, screen, preview"`
}
type exportJobIDArgs struct {
	JobID string `json:"job_id"`
}
type exportJob struct {
	JobID      string               `json:"job_id"`
	LectureID  string               `json:"lecture_id"`
	Format     string               `json:"format"`
	Mode       string               `json:"mode,omitempty"`
	State      string               `json:"state"`
	Output     *lecture.MediaExport `json:"output,omitempty"`
	Error      string               `json:"error,omitempty"`
	NextAction string               `json:"next_action"`
}
type exportEntry struct {
	state  exportJob
	cancel context.CancelFunc
}
type exportManager struct {
	mu           sync.Mutex
	entries      map[string]*exportEntry
	active       map[string]string
	order        []string
	root, ffmpeg string
	ctx          context.Context
}

func newExportManager(ctx context.Context, root, ffmpeg string) *exportManager {
	return &exportManager{entries: map[string]*exportEntry{}, active: map[string]string{}, root: root, ffmpeg: ffmpeg, ctx: ctx}
}
func (m *exportManager) start(a startExportArgs) (exportJob, error) {
	a.Format = strings.ToLower(strings.TrimSpace(a.Format))
	a.Mode = strings.ToLower(strings.TrimSpace(a.Mode))
	if a.Format != "mp3" && a.Format != "wav" && a.Format != "mp4" {
		return exportJob{}, fmt.Errorf("format must be mp3, wav or mp4")
	}
	if a.Format == "mp4" {
		if a.Mode == "" {
			a.Mode = "auto"
		}
		if a.Mode != "auto" && a.Mode != "screen" && a.Mode != "preview" {
			return exportJob{}, fmt.Errorf("MP4 mode must be auto, screen or preview")
		}
	} else if a.Mode != "" {
		return exportJob{}, fmt.Errorf("mode is supported only for MP4")
	}
	dir, e := lecture.Dir(m.root, a.ID)
	if e != nil {
		return exportJob{}, e
	}
	if _, e = lecture.LoadManifest(dir); e != nil {
		return exportJob{}, fmt.Errorf("lecture evidence not found; prepare the lecture first")
	}
	key := a.ID + ":" + a.Format + ":" + a.Mode
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.active[key]; ok {
		return m.entries[m.active[key]].state, nil
	}
	// Keep background encoding bounded. Other requests can still poll, retrieve evidence or cancel.
	if len(m.active) >= 2 {
		return exportJob{}, fmt.Errorf("two media exports are already active; wait or cancel one before starting another")
	}
	id := lecture.NewID()
	ctx, cancel := context.WithCancel(m.ctx)
	j := exportJob{JobID: id, LectureID: a.ID, Format: a.Format, Mode: a.Mode, State: "running", NextAction: "Poll get_export_status using job_id; do not claim a file is ready until complete."}
	m.entries[id] = &exportEntry{state: j, cancel: cancel}
	m.active[key] = id
	m.order = append(m.order, id)
	for len(m.order) > 128 {
		oldest := m.order[0]
		old := m.entries[oldest]
		if old.state.State == "running" || old.state.State == "cancelling" {
			break
		}
		delete(m.entries, oldest)
		m.order = m.order[1:]
	}
	go func() {
		defer cancel()
		var result lecture.MediaExport
		var err error
		if a.Format == "mp4" {
			result, err = lecture.ExportVideo(ctx, m.root, a.ID, m.ffmpeg, a.Mode)
		} else {
			result, err = lecture.ExportAudio(ctx, m.root, a.ID, a.Format, m.ffmpeg)
		}
		// The actual completed artifact wins a cancellation race. No partial path is returned.
		m.mu.Lock()
		defer m.mu.Unlock()
		delete(m.active, key)
		if err == nil {
			j.State = "complete"
			j.Output = &result
			j.NextAction = "Return the completed local file and its evidence limitations to the user."
		} else if ctx.Err() != nil {
			j.State = "cancelled"
			j.NextAction = "Export cancelled. Extracted lecture evidence is retained; start_export again to retry."
		} else {
			j.State = "failed"
			j.Error = err.Error()
			j.NextAction = "Report this failure; use the corresponding media mode or resolve the stated dependency."
		}
		m.entries[id].state = j
	}()
	return j, nil
}
func (m *exportManager) status(id string, cancel bool) (exportJob, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e := m.entries[id]
	if e == nil {
		return exportJob{}, fmt.Errorf("export job not found (it may belong to a prior server instance); restart start_export to reuse existing finished output or encode again")
	}
	if cancel && e.state.State == "running" {
		e.state.State = "cancelling"
		e.state.NextAction = "Poll get_export_status until cancelled or complete."
		e.cancel()
	}
	// If the operator deleted a completed file, avoid returning a stale success.
	if e.state.State == "complete" && e.state.Output != nil {
		if fi, err := os.Stat(e.state.Output.Path); err != nil || !fi.Mode().IsRegular() || fi.Size() != e.state.Output.Bytes {
			e.state.State = "failed"
			e.state.Output = nil
			e.state.Error = "completed media no longer available"
			e.state.NextAction = "Call start_export again."
		}
	}
	return e.state, nil
}
func registerExportJobs(srv *mcp.Server, manager *exportManager) {
	mcp.AddTool(srv, &mcp.Tool{Name: "start_export", Description: "Start asynchronous local MP3, WAV or MP4 encoding. Repeated identical active requests reuse a job; poll get_export_status. No ASR required."}, func(_ context.Context, _ *mcp.CallToolRequest, a startExportArgs) (*mcp.CallToolResult, any, error) {
		j, e := manager.start(a)
		if e != nil {
			return nil, nil, e
		}
		return result(j)
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "get_export_status", Description: "Poll asynchronous media encoding. Only complete includes a playable local file."}, func(_ context.Context, _ *mcp.CallToolRequest, a exportJobIDArgs) (*mcp.CallToolResult, any, error) {
		j, e := manager.status(a.JobID, false)
		if e != nil {
			return nil, nil, e
		}
		return result(j)
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "cancel_export", Description: "Cancel an active asynchronous media export by job_id. Request only when user wants it stopped. Existing lecture evidence is retained."}, func(_ context.Context, _ *mcp.CallToolRequest, a exportJobIDArgs) (*mcp.CallToolResult, any, error) {
		j, e := manager.status(a.JobID, true)
		if e != nil {
			return nil, nil, e
		}
		return result(j)
	})
}
