package install

import (
	"path/filepath"

	"github.com/darksidewalker/dasiwa-comfyui-installer/internal/native/runutil"
)

// withCertifiTrust lets install.py scripts run by the installer verify HTTPS on a
// fresh Windows whose root store is still lazily populated (see launcher).
func withCertifiTrust(env []string, comfyPath, goos string) []string {
	if goos != "windows" || runutil.GetEnv(env, "SSL_CERT_FILE") != "" {
		return env
	}
	bundle := filepath.Join(comfyPath, "venv", "Lib", "site-packages", "certifi", "cacert.pem")
	if !fileExists(bundle) {
		return env
	}
	return runutil.SetEnv(env, "SSL_CERT_FILE", bundle)
}
