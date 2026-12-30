package nodes

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strings"
	"sync"

	"golang.org/x/sys/cpu"

	"github.com/darksidewalker/dasiwa-comfyui-installer/internal/native/runutil"
)

var llamaRequirement = regexp.MustCompile(`(?i)^llama[-_]cpp[-_]python\b`)
var cudaVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+$`)

// avx512Ceiling is the first llama-cpp-python release built with AVX-512; it
// dies with an illegal instruction (Windows 0xc000001d) on CPUs lacking
// AVX-512. 0.3.36 is the last build that runs on every CPU.
const avx512Ceiling = "<0.3.37"

// avx512Supported reports whether this machine's CPU can run an AVX-512 build.
// The installer runs on the target machine, so this is the target's CPU; on
// non-x86 it is false, which keeps the safe cap.
func avx512Supported() bool { return cpu.X86.HasAVX512F }

// llamaConstraint keeps the requirement's own floor and adds the AVX-512 cap
// only when the CPU needs it; on an AVX-512 CPU the cap is lifted so the
// newest wheel is allowed.
func llamaConstraint(line string, avx512 bool) string {
	parts := []string{}
	for _, p := range strings.Split(line, ",") {
		if p = strings.TrimSpace(p); p != "" && p != avx512Ceiling {
			parts = append(parts, p)
		}
	}
	if !avx512 {
		parts = append(parts, avx512Ceiling)
	}
	return strings.Join(parts, ",")
}

// nvidiaRuntimeNeeded reports whether the NVIDIA CUDA runtime DLL packages must
// be installed beside llama-cpp. Only Windows NVIDIA builds need them on disk;
// the worker exposes them to the offload via os.add_dll_directory. Linux, AMD
// and CPU keep their own DLL resolution and are left alone.
func nvidiaRuntimeNeeded(goos, cuda string) bool {
	return goos == "windows" && strings.TrimSpace(cuda) != ""
}

func llamaIndex(cuda string) (string, error) {
	cuda = strings.TrimSpace(cuda)
	tag := "cpu"
	if cuda != "" {
		if !cudaVersion.MatchString(cuda) {
			return "", fmt.Errorf("invalid Torch CUDA version %q", cuda)
		}
		tag = "cu" + strings.ReplaceAll(cuda, ".", "")
	}
	return "https://abetlen.github.io/llama-cpp-python/whl/" + tag, nil
}

// Install this native dependency separately so its runtime dependencies are
// resolved despite the deliberately --no-deps bulk node install.
func prepareLlama(ctx context.Context, env []string, python, reqPath string, logf runutil.LogFunc) error {
	data, err := os.ReadFile(reqPath)
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(strings.SplitN(line, "#", 2)[0])
		if !llamaRequirement.MatchString(line) {
			continue
		}
		cuda, err := runutil.Output(ctx, "", env, python, "-c", "import torch; print(torch.version.cuda or '')")
		if err != nil {
			return fmt.Errorf("cannot select llama-cpp-python wheel: Torch CUDA probe failed: %s: %w", strings.TrimSpace(cuda), err)
		}
		index, err := llamaIndex(cuda)
		if err != nil {
			return err
		}
		avx512 := avx512Supported()
		req := llamaConstraint(line, avx512)
		if avx512 {
			log(logf, "CPU has AVX-512: allowing the newest llama-cpp-python wheel ("+req+").")
		} else {
			log(logf, "CPU lacks AVX-512: capping llama-cpp-python below the 0.3.37 AVX-512 line to "+req+".")
		}
		log(logf, "Installing llama-cpp-python binary wheel from "+index+" (Python/platform compatibility checked by uv; no source build)...")
		args := []string{"pip", "install", "--python", python, "--only-binary", "llama-cpp-python", "--reinstall-package", "llama-cpp-python", "--index", index, req}
		if err := runutil.Command(ctx, logf, "", env, "uv", args...); err != nil {
			return fmt.Errorf("llama-cpp-python wheel installation from %s did not complete; requires a wheel matching the requirement, Python, OS/architecture, Linux glibc and Torch CUDA backend. No compiler build or CPU fallback was attempted: %w", index, err)
		}
		if nvidiaRuntimeNeeded(runtime.GOOS, cuda) {
			log(logf, "Installing NVIDIA CUDA runtime DLLs (cuda-runtime, cublas, nvrtc) for the llama-cpp GPU offload...")
			nv := []string{"pip", "install", "--python", python, "nvidia-cuda-runtime", "nvidia-cublas", "nvidia-cuda-nvrtc"}
			if err := runutil.Command(ctx, logf, "", env, "uv", nv...); err != nil {
				log(logf, "NVIDIA CUDA runtime install did not complete; the GPU offload may fall back to CPU: "+err.Error())
			}
		}
	}
	return nil
}

type dependencyLog struct {
	mu   sync.Mutex
	text string
}

func (d *dependencyLog) capture(logf runutil.LogFunc) runutil.LogFunc {
	return func(line string) {
		d.mu.Lock()
		d.text += line + "\n"
		if len(d.text) > 32768 {
			d.text = d.text[len(d.text)-32768:]
		}
		d.mu.Unlock()
		log(logf, line)
	}
}

func dependencyFailure(output string) string {
	lower := strings.ToLower(output)
	var details []string
	for _, line := range strings.Split(output, "\n") {
		low := strings.ToLower(line)
		if strings.Contains(low, "failed to build") || strings.Contains(low, "failed to download") ||
			strings.Contains(low, "fatal error:") || strings.Contains(low, "error:") ||
			strings.Contains(low, "could not find") || strings.Contains(low, "no solution found") ||
			strings.Contains(low, "no module named") || strings.Contains(low, "microsoft visual c++") {
			details = append(details, strings.TrimSpace(line))
		}
	}
	if strings.Contains(lower, "nmake") && (strings.Contains(lower, "no such file") || strings.Contains(lower, "not found")) {
		details = append(details, "Missing build tool: nmake (not found in the build environment).")
	}
	if strings.Contains(lower, "cmake_c_compiler not set") {
		details = append(details, "Missing C compiler: CMAKE_C_COMPILER is not set.")
	}
	if strings.Contains(lower, "cmake_cxx_compiler not set") {
		details = append(details, "Missing C++ compiler: CMAKE_CXX_COMPILER is not set.")
	}
	if len(details) == 0 {
		return "See the preceding build/resolver output for the exact cause; no missing tool could be identified reliably."
	}
	return strings.Join(details, " ")
}
