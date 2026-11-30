package launcher

import (
	"os"
	"path/filepath"
	"runtime"
)

// WindowsCertifiBundle is certifi's CA bundle inside the Windows venv, relative to ComfyUI.
const WindowsCertifiBundle = `venv\Lib\site-packages\certifi\cacert.pem`

func Create(comfyPath string) error {
	hasFFmpeg := dirExists(filepath.Join(comfyPath, "ffmpeg", "bin"))
	if runtime.GOOS == "windows" {
		return os.WriteFile(filepath.Join(comfyPath, "run_comfyui.bat"), []byte(windowsScript(hasFFmpeg)), 0o644)
	}
	return os.WriteFile(filepath.Join(comfyPath, "run_comfyui.sh"), []byte(unixScript(hasFFmpeg)), 0o755)
}

func windowsScript(hasFFmpeg bool) string {
	pathLine := ""
	if hasFFmpeg {
		pathLine = "set PATH=%~dp0ffmpeg\\bin;%PATH%\n"
	}
	// The uv-managed Python only trusts roots already in the Windows store, which a
	// fresh Windows fills lazily; urllib/aiohttp (ComfyUI-Manager node updates) then fail
	// with CERTIFICATE_VERIFY_FAILED. On Windows SSL_CERT_FILE is loaded in addition to
	// the store, so corporate/private CAs keep working; a user-set value wins.
	certLine := "if not defined SSL_CERT_FILE if exist \"%~dp0" + WindowsCertifiBundle + "\" set \"SSL_CERT_FILE=%~dp0" + WindowsCertifiBundle + "\"\n"
	return "@echo off\n" +
		"cd /d \"%~dp0\"\n" +
		pathLine +
		certLine +
		"start http://127.0.0.1:8188\n" +
		"venv\\Scripts\\python.exe main.py --enable-manager --preview-method auto\n" +
		"pause"
}

func unixScript(hasFFmpeg bool) string {
	pathLine := ""
	if hasFFmpeg {
		pathLine = "export PATH=\"$(dirname \"$0\")/ffmpeg/bin:$PATH\"\n"
	}
	return "#!/bin/bash\n" +
		"cd \"$(dirname \"$0\")\"\n" +
		pathLine +
		"(sleep 5 && xdg-open http://127.0.0.1:8188) &\n" +
		"./venv/bin/python main.py --enable-manager --preview-method auto\n"
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
