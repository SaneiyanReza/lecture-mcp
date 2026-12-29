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
	"path/filepath"
)

var version = "0.1.0-dev" // overridden by a reviewed release build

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
func asrFlags(f *flag.FlagSet, c *lecture.ASRConfig) {
	f.StringVar(&c.Engine, "asr-engine", "auto", "auto (configured multilingual external preferred), tinyasr, whisper, or external")
	f.BoolVar(&c.PreferExternal, "prefer-external-auto", false, "operator-configured multilingual external ASR for known and unknown spoken languages")
	f.StringVar(&c.Runner, "asr-runner", "", "absolute path to an independently installed local ASR runner")
	f.StringVar(&c.RunnerScript, "asr-runner-script", "", "optional trusted absolute script for an existing interpreter, operator configured only")
	f.StringVar(&c.Model, "asr-model", "", "absolute local model path for the external runner (operator configuration)")
	f.StringVar(&c.WhisperPython, "whisper-python", "", "absolute existing Python with faster-whisper installed; skips uv provisioning")
	f.BoolVar(&c.Offline, "asr-offline", false, "prevent automatic ASR dependency/model downloads (does not restrict recording link download)")
}
func respectExplicitWhisperModel(f *flag.FlagSet, c *lecture.ASRConfig) error {
	explicit := false
	f.Visit(func(v *flag.Flag) {
		if v.Name == "model" {
			explicit = true
		}
	})
	if !explicit {
		return nil
	}
	switch c.Engine {
	case "", "auto":
		c.Engine = "whisper"
	case "external", "tinyasr":
		return fmt.Errorf("--model selects Whisper; use --asr-model for an external runner")
	}
	return nil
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
	case "setup":
		if len(args) < 2 || args[1] != "tinyasr" {
			return fmt.Errorf("usage: lecture-mcp setup tinyasr [options]")
		}
		for i, a := range args[2:] {
			if a == "--multilingual" {
				opts := append([]string{}, args[2:2+i]...)
				opts = append(opts, args[3+i:]...)
				return setupMultilingualTinyASR(ctx, opts)
			}
		}
		return setupTinyASR(ctx, args[2:])
	case "doctor":
		f := flag.NewFlagSet("doctor", flag.ContinueOnError)
		ff := f.String("ffmpeg", "ffmpeg", "FFmpeg executable")
		uv := f.String("uv", "uv", "uv executable")
		model := f.String("model", "small", "model name or local directory")
		var asr lecture.ASRConfig
		asrFlags(f, &asr)
		lang := f.String("language", "fa", "language for ASR setup check")
		if e := f.Parse(args[1:]); e != nil {
			return e
		}
		result := lecture.CheckSetup(*ff, *uv, *model)
		result["asr"] = lecture.CheckASRSetup(asr, *lang)
		return printJSON(result)
	case "config":
		f := flag.NewFlagSet("config", flag.ContinueOnError)
		exe, err := currentExecutable()
		if err != nil {
			return err
		}
		client := f.String("client", "cursor", "cursor, codex, or claude")
		command := f.String("executable", exe, "absolute LectureMCP executable path")
		root := f.String("data-dir", lecture.DefaultRoot(), "private data directory")
		ff := f.String("ffmpeg", "ffmpeg", "FFmpeg executable or absolute path")
		uv := f.String("uv", "uv", "uv executable or absolute path")
		model := f.String("model", "small", "default Whisper model name or verified local directory")
		var asr lecture.ASRConfig
		asrFlags(f, &asr)
		if err = f.Parse(args[1:]); err != nil {
			return err
		}
		dir, err := filepath.Abs(*root)
		if err != nil {
			return err
		}
		output, err := configText(*client, *command, dir, *ff, *uv, *model, asr.Engine, asr.Runner, asr.Model, asr.WhisperPython, asr.RunnerScript, asr.Offline, asr.PreferExternal)
		if err != nil {
			return err
		}
		fmt.Print(output)
		return nil
	case "prompt":
		fmt.Print(lecture.ExamPrompt)
		return nil
	case "serve":
		f := flag.NewFlagSet("serve", flag.ContinueOnError)
		root := f.String("data-dir", lecture.DefaultRoot(), "private data directory")
		ff := f.String("ffmpeg", "ffmpeg", "FFmpeg executable")
		uv := f.String("uv", "uv", "uv executable")
		model := f.String("model", "small", "default Whisper model name or verified local directory")
		var asr lecture.ASRConfig
		asrFlags(f, &asr)
		useSetup := f.Bool("use-tinyasr-setup", false, "reuse the verified default TinyASR setup under --data-dir")
		setupNode := f.String("setup-node", "node", "existing Node executable for verified setup reuse")
		if e := f.Parse(args[1:]); e != nil {
			return e
		}
		if *useSetup {
			var found bool
			var e error
			asr, found, e = configuredSetupASR(*root, *setupNode, asr)
			if e != nil {
				// A failed optional engine does not make extraction or media export unavailable.
				// Do not silently substitute Whisper; only an explicit Whisper request can opt out.
				fmt.Fprintln(os.Stderr, "Optional TinyASR profile verification failed:", e)
				asr.SetupError = "TinyASR profile could not be verified; review local setup or explicitly request Whisper. Media-only requests are available."
			} else if found {
				fmt.Fprintln(os.Stderr, "Using verified local TinyASR setup.")
			} else {
				fmt.Fprintln(os.Stderr, "No active TinyASR setup; media-only and configured Whisper remain available. No setup download was started.")
			}
		}
		return serve(ctx, *root, *ff, *uv, *model, asr)
	case "prepare":
		f := flag.NewFlagSet("prepare", flag.ContinueOnError)
		root := f.String("data-dir", lecture.DefaultRoot(), "private data directory")
		var o lecture.Options
		asrFlags(f, &o.ASR)
		f.StringVar(&o.AudioFocus, "audio-focus", "", "all, hosts, presenters, or speaker:<numeric ID>")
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
		if e := respectExplicitWhisperModel(f, &o.ASR); e != nil {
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
		asrFlags(f, &o.ASR)
		f.StringVar(&o.AudioFocus, "audio-focus", "", "all, hosts, presenters, or speaker:<numeric ID>")
		f.StringVar(&o.FFmpeg, "ffmpeg", "ffmpeg", "FFmpeg executable")
		f.StringVar(&o.Language, "language", "auto", "Whisper language")
		f.StringVar(&o.Model, "model", "small", "Whisper model")
		f.StringVar(&o.Transcriber, "uv", "uv", "uv executable")
		if e := f.Parse(args[1:]); e != nil {
			return e
		}
		if e := respectExplicitWhisperModel(f, &o.ASR); e != nil {
			return e
		}
		m, e := lecture.TranscribeExisting(ctx, *root, *id, o)
		if e != nil {
			return e
		}
		return printJSON(lecture.Describe(*root, m))
	case "export":
		f := flag.NewFlagSet("export", flag.ContinueOnError)
		root := f.String("data-dir", lecture.DefaultRoot(), "private data directory")
		id := f.String("id", "", "lecture ID")
		format := f.String("format", "mp3", "mp3, wav, or mp4")
		videoMode := f.String("video-mode", "auto", "MP4 mode: auto, screen, or preview")
		ff := f.String("ffmpeg", "ffmpeg", "FFmpeg executable")
		if e := f.Parse(args[1:]); e != nil {
			return e
		}
		if *format == "mp4" {
			out, e := lecture.ExportVideo(ctx, *root, *id, *ff, *videoMode)
			if e != nil {
				return e
			}
			return printJSON(out)
		}
		out, e := lecture.ExportAudio(ctx, *root, *id, *format, *ff)
		if e != nil {
			return e
		}
		return printJSON(out)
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
	fmt.Fprintln(os.Stderr, "Usage: lecture-mcp <setup|doctor|config|prepare|transcribe|export|inspect|content|prompt|serve|version> [options]")
	fmt.Fprintln(os.Stderr, "Multilingual TinyASR: lecture-mcp setup tinyasr --multilingual --language fa,en --client codex --data-dir <private-dir> (plan only; add --yes after review)")
	return errors.New("choose a command (see README)")
}
