package install

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/darksidewalker/dasiwa-comfyui-installer/internal/native/runutil"
)

func TestWithCertifiTrust(t *testing.T) {
	t.Setenv("SSL_CERT_FILE", "")
	os.Unsetenv("SSL_CERT_FILE")
	comfy := t.TempDir()
	bundle := filepath.Join(comfy, "venv", "Lib", "site-packages", "certifi", "cacert.pem")
	base := []string{"PATH=/bin"}
	if got := withCertifiTrust(base, comfy, "windows"); runutil.GetEnv(got, "SSL_CERT_FILE") != "" {
		t.Fatal("must not point at a missing bundle")
	}
	if err := os.MkdirAll(filepath.Dir(bundle), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bundle, []byte("pem"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := runutil.GetEnv(withCertifiTrust(base, comfy, "windows"), "SSL_CERT_FILE"); got != bundle {
		t.Fatalf("SSL_CERT_FILE = %q, want %q", got, bundle)
	}
	if got := runutil.GetEnv(withCertifiTrust(base, comfy, "linux"), "SSL_CERT_FILE"); got != "" {
		t.Fatalf("linux must keep system trust, got %q", got)
	}
	user := append(base, "SSL_CERT_FILE=C:/corp.pem")
	if got := runutil.GetEnv(withCertifiTrust(user, comfy, "windows"), "SSL_CERT_FILE"); got != "C:/corp.pem" {
		t.Fatalf("user value overridden: %q", got)
	}
}
