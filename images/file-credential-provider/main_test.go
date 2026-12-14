package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func credentials(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "username"), []byte("robot\n"), 0o600)
	os.WriteFile(filepath.Join(dir, "password"), []byte("secret\n"), 0o600)
	return dir
}

func req(image string) *strings.Reader {
	return strings.NewReader(`{"apiVersion":"credentialprovider.kubelet.k8s.io/v1","kind":"CredentialProviderRequest","image":"` + image + `"}`)
}

func TestProvideMatching(t *testing.T) {
	resp, err := provide(req("ghcr.io/example/app"), credentials(t), "ghcr.io/example/", "5m")
	if err != nil {
		t.Fatal(err)
	}
	got, ok := resp.Auth["ghcr.io/example/"]
	if !ok || got.Username != "robot" || got.Password != "secret" {
		t.Fatalf("auth = %+v", resp.Auth)
	}
	if resp.APIVersion != apiVersion || resp.CacheKeyType != "Image" {
		t.Fatalf("response = %+v", resp)
	}
}

func TestProvideOtherImage(t *testing.T) {
	resp, err := provide(req("ghcr.io/other/app"), credentials(t), "ghcr.io/example/", "5m")
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Auth) != 0 {
		t.Fatalf("auth = %+v, want none", resp.Auth)
	}
}

func TestProvideMissingFiles(t *testing.T) {
	if _, err := provide(req("ghcr.io/example/app"), t.TempDir(), "ghcr.io/example/", "5m"); err == nil {
		t.Fatal("want an error without credential files")
	}
}

func TestProvideWrongVersion(t *testing.T) {
	in := strings.NewReader(`{"apiVersion":"credentialprovider.kubelet.k8s.io/v1beta1","kind":"CredentialProviderRequest","image":"ghcr.io/example/app"}`)
	if _, err := provide(in, credentials(t), "ghcr.io/example/", "5m"); err == nil {
		t.Fatal("want an error for v1beta1")
	}
}
