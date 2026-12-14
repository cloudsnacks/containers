// file-credential-provider is a kubelet image credential provider that answers
// with a username and password read from files, for registries that only take
// static credentials. Mount the files from a Secret and they can rotate without
// a restart: they are read on every request.
//
// "file-credential-provider install DIR" copies the binary into DIR, so an init
// container can put it where the kubelet (or another consumer of the same
// protocol) looks for providers.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const apiVersion = "credentialprovider.kubelet.k8s.io/v1"

type request struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Image      string `json:"image"`
}

type authConfig struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type response struct {
	APIVersion    string                `json:"apiVersion"`
	Kind          string                `json:"kind"`
	CacheKeyType  string                `json:"cacheKeyType"`
	CacheDuration string                `json:"cacheDuration"`
	Auth          map[string]authConfig `json:"auth"`
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == "install" {
		if err := install(os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	dir := flag.String("credentials-dir", "", "directory holding the files username and password")
	match := flag.String("match", "", "image prefix the credentials are for, such as ghcr.io/example/; also the auth key returned")
	cache := flag.String("cache-duration", "5m", "how long the caller may cache the answer")
	flag.Parse()
	if *dir == "" || *match == "" {
		fmt.Fprintln(os.Stderr, "--credentials-dir and --match are required")
		os.Exit(2)
	}

	resp, err := provide(os.Stdin, *dir, *match, *cache)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := json.NewEncoder(os.Stdout).Encode(resp); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func provide(in io.Reader, dir, match, cache string) (*response, error) {
	var req request
	if err := json.NewDecoder(in).Decode(&req); err != nil {
		return nil, fmt.Errorf("reading the request: %w", err)
	}
	if req.APIVersion != apiVersion || req.Kind != "CredentialProviderRequest" {
		return nil, fmt.Errorf("unsupported request %s %s, want %s CredentialProviderRequest", req.APIVersion, req.Kind, apiVersion)
	}

	resp := &response{
		APIVersion:    apiVersion,
		Kind:          "CredentialProviderResponse",
		CacheKeyType:  "Image",
		CacheDuration: cache,
		Auth:          map[string]authConfig{},
	}
	if !strings.HasPrefix(req.Image, match) {
		return resp, nil
	}

	username, err := readValue(filepath.Join(dir, "username"))
	if err != nil {
		return nil, err
	}
	password, err := readValue(filepath.Join(dir, "password"))
	if err != nil {
		return nil, err
	}
	resp.Auth[match] = authConfig{Username: username, Password: password}
	return resp, nil
}

func readValue(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	v := strings.TrimSpace(string(b))
	if v == "" {
		return "", errors.New(path + " is empty")
	}
	return v, nil
}

func install(dir string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	src, err := os.Open(self)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.CreateTemp(dir, ".file-credential-provider-*")
	if err != nil {
		return err
	}
	defer os.Remove(dst.Name())
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		return err
	}
	if err := dst.Chmod(0o755); err != nil {
		dst.Close()
		return err
	}
	if err := dst.Close(); err != nil {
		return err
	}
	return os.Rename(dst.Name(), filepath.Join(dir, "file-credential-provider"))
}
