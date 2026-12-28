package lecture

import (
	"os/exec"
	"path/filepath"
)

func CheckSetup(ffmpeg, uv, model string) map[string]any {
	result := map[string]any{"network_checked": false, "model": model, "gpu_driver_detected": false, "device_policy": "auto: use CUDA only when runtime libraries are available, otherwise CPU"}
	if p, e := exec.LookPath(ffmpeg); e == nil {
		result["ffmpeg"] = p
		if probe, err := ffprobeFor(p); err == nil {
			result["ffprobe"] = probe
		} else {
			result["ffprobe"] = "missing (MP3 and sampled preview can still work)"
		}
	} else {
		result["ffmpeg"] = "missing"
		result["ffprobe"] = "not checked without FFmpeg"
	}
	if p, e := exec.LookPath(uv); e == nil {
		result["uv"] = p
	} else {
		result["uv"] = "missing"
	}
	if p, e := exec.LookPath("pdftotext"); e == nil {
		result["pdftotext"] = p
	} else {
		result["pdftotext"] = "optional; PDF text extraction unavailable"
	}
	if _, e := exec.LookPath("nvidia-smi"); e == nil {
		result["gpu_driver_detected"] = true
	}
	if e := validateModel(model); e != nil {
		result["model_status"] = e.Error()
	} else if filepath.IsAbs(model) {
		result["model_status"] = "local model files present"
	} else {
		result["model_status"] = "named model; first use may download weights"
	}
	return result
}

// CheckASRSetup is offline and never executes an operator-provided binary.
func CheckASRSetup(c ASRConfig, language string) map[string]any {
	result := map[string]any{"configured_engine": c.Engine, "language": language, "runner_executed": false, "offline": c.Offline}
	engine, e := c.Select(language)
	if e != nil {
		result["status"] = e.Error()
		return result
	}
	result["selected_engine"] = engine
	if engine == "external" {
		if _, e = c.executable(); e != nil {
			result["status"] = e.Error()
		} else {
			result["status"] = "local external executable/model path present; runtime not tested"
		}
	} else {
		if c.WhisperPython != "" {
			if !filepath.IsAbs(c.WhisperPython) {
				result["status"] = "Whisper Python must be absolute"
			} else if p, e := exec.LookPath(c.WhisperPython); e == nil {
				result["status"] = "existing Python path present; faster-whisper imports not tested"
				result["whisper_python"] = p
			} else {
				result["status"] = "configured Python unavailable"
			}
		} else {
			result["status"] = "Whisper; see uv/model status"
		}
	}
	return result
}
