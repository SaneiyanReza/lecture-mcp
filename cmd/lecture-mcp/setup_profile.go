package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/SaneiyanReza/lecture-mcp/internal/lecture"
)

// Reuse is operator-opt-in. An absent installation is not an error: media-only
// requests work without ASR and ordinary auto retains Whisper. A present but
// invalid installation is never executed or silently replaced.
func configuredSetupASR(root, node string, asr lecture.ASRConfig) (lecture.ASRConfig, bool, error) {
	if asr.Runner != "" || asr.RunnerScript != "" || asr.Model != "" {
		return asr, false, fmt.Errorf("--use-tinyasr-setup cannot be combined with explicit external ASR paths")
	}
	if asr.Engine == "whisper" {
		return asr, false, nil
	}
	dir, err := filepath.Abs(filepath.Join(root, "engines", "tinyasr-fa-v10"))
	if err != nil {
		return asr, false, err
	}
	info, err := os.Lstat(dir)
	if os.IsNotExist(err) {
		if asr.Engine == "external" {
			return asr, false, fmt.Errorf("TinyASR setup not found; run setup tinyasr with the same --data-dir")
		}
		return asr, false, nil
	}
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return asr, false, fmt.Errorf("invalid TinyASR setup directory")
	}
	for _, asset := range tinyASRAssets() {
		if err = verifySetupFile(filepath.Join(dir, asset.Name), asset.Size, asset.SHA256); err != nil {
			return asr, false, fmt.Errorf("TinyASR setup exists but failed verification; do not execute it: %w", err)
		}
	}
	exe, err := exec.LookPath(node)
	if err != nil {
		return asr, false, fmt.Errorf("TinyASR setup exists but Node.js is unavailable; specify --setup-node")
	}
	exe, err = filepath.Abs(exe)
	if err != nil {
		return asr, false, err
	}
	asr.Runner = exe
	asr.RunnerScript = filepath.Join(dir, "runner.cjs")
	asr.Model = dir
	return asr, true, nil
}
