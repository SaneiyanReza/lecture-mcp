package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/SaneiyanReza/lecture-mcp/internal/lecture"
	"os"
	"os/signal"
)

const version = "0.1.0-dev"

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if e := run(ctx, os.Args[1:]); e != nil {
		fmt.Fprintln(os.Stderr, "lecture-mcp:", e)
		os.Exit(1)
	}
}
func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return usage()
	}
	switch args[0] {
	case "version":
		fmt.Println(version)
		return nil
	case "help", "--help", "-h":
		_ = usage()
		return nil
	case "doctor":
		f := flag.NewFlagSet("doctor", flag.ContinueOnError)
		ff := f.String("ffmpeg", "ffmpeg", "FFmpeg executable")
		uv := f.String("uv", "uv", "uv executable")
		model := f.String("model", "small", "model name or local directory")
		if e := f.Parse(args[1:]); e != nil {
			return e
		}
		return printJSON(lecture.CheckSetup(*ff, *uv, *model))
	case "prompt":
		fmt.Print(lecture.ExamPrompt)
		return nil
	case "serve":
		f := flag.NewFlagSet("serve", flag.ContinueOnError)
		root := f.String("data-dir", lecture.DefaultRoot(), "private data directory")
		ff := f.String("ffmpeg", "ffmpeg", "FFmpeg executable")
		uv := f.String("uv", "uv", "uv executable")
		model := f.String("model", "small", "default Whisper model name or verified local directory")
		if e := f.Parse(args[1:]); e != nil {
			return e
		}
		return serve(ctx, *root, *ff, *uv, *model)
	case "prepare":
		f := flag.NewFlagSet("prepare", flag.ContinueOnError)
		root := f.String("data-dir", lecture.DefaultRoot(), "private data directory")
		var o lecture.Options
		f.StringVar(&o.Input, "input", "", "authorized recording link or ZIP")
		f.BoolVar(&o.ForceRefresh, "force-refresh", false, "ignore cached recording and process again")
		f.StringVar(&o.ScreenVideo, "screen-video", "", "optional authorized local video of the recorded screen")
		f.Int64Var(&o.ScreenStartMS, "screen-start-ms", 0, "screen video start offset in lecture milliseconds")
		f.StringVar(&o.Title, "title", "", "lecture title")
		f.StringVar(&o.Language, "language", "auto", "Whisper language, e.g. fa")
		f.StringVar(&o.Model, "model", "small", "Whisper model")
		f.StringVar(&o.FFmpeg, "ffmpeg", "ffmpeg", "FFmpeg executable")
		f.StringVar(&o.Transcriber, "uv", "uv", "uv executable")
		f.BoolVar(&o.SkipTranscript, "skip-transcript", false, "only extract evidence")
		if e := f.Parse(args[1:]); e != nil {
			return e
		}
		m, e := lecture.Prepare(ctx, *root, o)
		if e != nil {
			return e
		}
		return printJSON(lecture.Describe(*root, m))
	case "transcribe":
		f := flag.NewFlagSet("transcribe", flag.ContinueOnError)
		root := f.String("data-dir", lecture.DefaultRoot(), "private data directory")
		id := f.String("id", "", "lecture ID")
		var o lecture.Options
		f.StringVar(&o.Language, "language", "auto", "Whisper language")
		f.StringVar(&o.Model, "model", "small", "Whisper model")
		f.StringVar(&o.Transcriber, "uv", "uv", "uv executable")
		if e := f.Parse(args[1:]); e != nil {
			return e
		}
		m, e := lecture.TranscribeExisting(ctx, *root, *id, o)
		if e != nil {
			return e
		}
		return printJSON(lecture.Describe(*root, m))
	case "inspect", "content":
		f := flag.NewFlagSet(args[0], flag.ContinueOnError)
		root := f.String("data-dir", lecture.DefaultRoot(), "private data directory")
		id := f.String("id", "", "lecture ID")
		start := f.Int64("start-ms", 0, "window start")
		win := f.Int64("window-ms", 300000, "window size")
		if e := f.Parse(args[1:]); e != nil {
			return e
		}
		dir, e := lecture.Dir(*root, *id)
		if e != nil {
			return e
		}
		m, e := lecture.LoadEvidenceManifest(dir)
		if e != nil {
			return e
		}
		if args[0] == "inspect" {
			return printJSON(lecture.Describe(*root, m))
		}
		c, e := lecture.Content(m, *start, *win)
		if e != nil {
			return e
		}
		return printJSON(c)
	default:
		return usage()
	}
}
func usage() error {
	fmt.Fprintln(os.Stderr, "Usage: lecture-mcp <doctor|prepare|transcribe|inspect|content|prompt|serve|version> [options]")
	return errors.New("choose a command (see README)")
}
