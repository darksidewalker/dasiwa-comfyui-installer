package launcher

import (
	"strings"
	"testing"
)

func TestWindowsScriptTrustsCertifiWithoutOverridingUser(t *testing.T) {
	script := windowsScript(true)
	want := `if not defined SSL_CERT_FILE if exist "%~dp0venv\Lib\site-packages\certifi\cacert.pem" set "SSL_CERT_FILE=%~dp0venv\Lib\site-packages\certifi\cacert.pem"`
	if !strings.Contains(script, want+"\n") {
		t.Fatalf("missing certifi line:\n%s", script)
	}
	if strings.Index(script, want) > strings.Index(script, "python.exe main.py") {
		t.Fatal("SSL_CERT_FILE must be set before ComfyUI starts")
	}
	if !strings.Contains(script, `set PATH=%~dp0ffmpeg\bin;%PATH%`) {
		t.Fatal("ffmpeg PATH line missing")
	}
}

func TestUnixScriptLeavesSystemTrustAlone(t *testing.T) {
	if strings.Contains(unixScript(false), "SSL_CERT_FILE") {
		t.Fatal("Linux Python already uses the system CA store")
	}
}
