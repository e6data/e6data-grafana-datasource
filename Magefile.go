//go:build mage

// Magefile drives backend build/test/lint and protobuf code generation.
// Run `mage -l` to list targets.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

// executable must match plugin.json's "executable" field.
const executable = "gpx_e6data"

// targetPlatforms are the OS/arch combinations Grafana may run the backend on.
var targetPlatforms = []struct{ os, arch string }{
	{"linux", "amd64"},
	{"linux", "arm64"},
	{"darwin", "amd64"},
	{"darwin", "arm64"},
	{"windows", "amd64"},
}

// Default target when running `mage` with no arguments.
var Default = BuildAll

func buildBinary(goos, goarch string) error {
	if err := os.MkdirAll("dist", 0o755); err != nil {
		return err
	}
	out := filepath.Join("dist", fmt.Sprintf("%s_%s_%s", executable, goos, goarch))
	if goos == "windows" {
		out += ".exe"
	}
	env := map[string]string{"CGO_ENABLED": "0", "GOOS": goos, "GOARCH": goarch}
	return sh.RunWithV(env, "go", "build", "-trimpath", "-ldflags=-s -w", "-o", out, "./pkg")
}

// BuildAll cross-compiles the backend for every supported platform into dist/.
func BuildAll() error {
	for _, p := range targetPlatforms {
		fmt.Printf("> building %s/%s\n", p.os, p.arch)
		if err := buildBinary(p.os, p.arch); err != nil {
			return err
		}
	}
	return nil
}

// Build groups single-target backend builds.
type Build mg.Namespace

// Backend builds the backend for the host platform.
func (Build) Backend() error { return buildBinary(runtime.GOOS, runtime.GOARCH) }

// Linux builds the backend for linux/amd64 (used by the e2e docker stack).
func (Build) Linux() error { return buildBinary("linux", "amd64") }

// Proto groups code-generation targets for the e6data wire contract.
type Proto mg.Namespace

// Gen regenerates the gRPC stubs from proto/e6x_engine.proto into
// pkg/protocol/engine.
//
// Requires: protoc, protoc-gen-go, protoc-gen-go-grpc on PATH
// (`go install google.golang.org/protobuf/cmd/protoc-gen-go@latest` and
// `.../grpc/cmd/protoc-gen-go-grpc@latest`; protoc via your package manager).
//
// NOTE: the Thrift columnar codec in pkg/protocol/vector is hand-maintained
// (DecodeChunk/EncodeChunk over the Apache Thrift Go runtime) rather than
// generated, so it keeps the Go field names the result decoder relies on. Update
// it by hand when proto/e6x_vector.thrift changes.
func (Proto) Gen() error {
	for _, bin := range []string{"protoc", "protoc-gen-go", "protoc-gen-go-grpc"} {
		if _, err := exec.LookPath(bin); err != nil {
			return fmt.Errorf("required generator %q not found on PATH: %w", bin, err)
		}
	}
	fmt.Println("> generating gRPC stubs from proto/e6x_engine.proto")
	return sh.RunV("protoc",
		"--proto_path=proto",
		"--go_out=pkg/protocol/engine", "--go_opt=paths=source_relative",
		"--go-grpc_out=pkg/protocol/engine", "--go-grpc_opt=paths=source_relative",
		"proto/e6x_engine.proto",
	)
}

// Coverage runs the Go test suite with race detection and coverage, then prints
// the per-function summary. Generated protocol code (pkg/protocol/*) and the main
// entrypoint package are excluded from the measured set.
func Coverage() error {
	if err := os.MkdirAll("coverage", 0o755); err != nil {
		return err
	}
	list, err := sh.Output("go", "list", "./pkg/...")
	if err != nil {
		return err
	}
	var pkgs []string
	for _, p := range strings.Split(strings.TrimSpace(list), "\n") {
		if strings.Contains(p, "/pkg/protocol/") || strings.HasSuffix(p, "/pkg") {
			continue
		}
		pkgs = append(pkgs, p)
	}
	args := append([]string{"test", "-race", "-covermode=atomic", "-coverprofile=coverage/backend.out"}, pkgs...)
	if err := sh.RunV("go", args...); err != nil {
		return err
	}
	return sh.RunV("go", "tool", "cover", "-func=coverage/backend.out")
}
