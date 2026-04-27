package httpfs

import (
	"os"
	"testing"
	"time"
)

func TestGhgetNoToken(t *testing.T) {
	_, err := GhgetBytes("test.txt")
	if err == nil {
		t.Error("expected error without token")
		return
	}
	if err.Error() != "maybe github token required" {
		t.Errorf("unexpected error: %v", err)
		return
	}
	t.Log("got expected error: maybe github token required")
}

func TestGhgetWithToken(t *testing.T) {
	token := os.Getenv("githubtoken")
	if token == "" {
		t.Skip("skip: githubtoken not set")
	}
	GhsetToken(token)

	data, err := GhgetBytes("test.txt")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
		return
	}
	if len(data) == 0 {
		t.Error("empty data")
		return
	}
	t.Logf("got %d bytes", len(data))
}

func TestGhgetFileNoToken(t *testing.T) {
	tmpfile := "/tmp/ghrelease_test_output_notoken.txt"
	err := GhgetFile("test.txt", tmpfile)
	if err == nil {
		os.Remove(tmpfile)
		t.Error("expected error without token")
		return
	}
	if err.Error() != "maybe github token required" {
		t.Errorf("unexpected error: %v", err)
		return
	}
	t.Log("got expected error: maybe github token required")
}

func TestGhgetFileWithToken(t *testing.T) {
	token := os.Getenv("githubtoken")
	if token == "" {
		t.Skip("skip: githubtoken not set")
	}
	GhsetToken(token)

	tmpfile := "/tmp/ghrelease_test_output.txt"
	err := GhgetFile("test.txt", tmpfile)
	if err != nil {
		t.Error(err)
		return
	}
	t.Logf("saved to %s", tmpfile)
	os.Remove(tmpfile)
}

func TestGhputBytes(t *testing.T) {
	token := os.Getenv("githubtoken")
	if token == "" {
		t.Skip("skip: githubtoken not set")
	}
	GhsetToken(token)

	testData := []byte("hello from test " + time.Now().Format(time.RFC3339))
	err := GhputBytes("test_upload_bytes.txt", testData)
	if err != nil {
		t.Error(err)
	}
}

func TestGhputFile(t *testing.T) {
	token := os.Getenv("githubtoken")
	if token == "" {
		t.Skip("skip: githubtoken not set")
	}
	GhsetToken(token)

	tmpfile := "/tmp/ghrelease_test_upload.txt"
	os.WriteFile(tmpfile, []byte("hello from test file"), 0644)
	defer os.Remove(tmpfile)

	err := GhputFile("test_upload_file.txt", tmpfile)
	if err != nil {
		t.Error(err)
	}
}

func TestGhdel(t *testing.T) {
	token := os.Getenv("githubtoken")
	if token == "" {
		t.Skip("skip: githubtoken not set")
	}
	GhsetToken(token)

	err := Ghdel("test_upload_file.txt")
	if err != nil {
		t.Error(err)
	}
}

func TestGhrename(t *testing.T) {
	token := os.Getenv("githubtoken")
	if token == "" {
		t.Skip("skip: githubtoken not set")
	}
	GhsetToken(token)

	err := Ghrename("test_upload_file.txt", "test_upload_renamed.txt")
	if err != nil {
		t.Error(err)
	}
}
