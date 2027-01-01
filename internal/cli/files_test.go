package cli

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const testFileID = "66666666-6666-6666-6666-666666666666"

// fakeStorage answers one file: an upload target until the bytes arrive, then
// its state.
type fakeStorage struct {
	uploadKeys []string
	uploads    []string
	puts       int
	bytes      []byte
}

func (s *fakeStorage) handle(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/storage/v1/files/uploads":
			s.uploadKeys = append(s.uploadKeys, r.Header.Get("Idempotency-Key"))
			s.uploads = append(s.uploads, string(body))
			target := `,"upload":{"method":"PUT","url":"https://bucket.example.com/signed/put","headers":{"Content-Type":"application/octet-stream","X-Signed":"yes"},"expires_at":"2026-10-24T11:00:00Z"}`
			if s.bytes != nil {
				target = ""
			}
			writeJSON(w, 200, `{"status":"success","file_id":"`+testFileID+`"`+target+`}`)
		case "/signed/put":
			s.puts++
			s.bytes = body
			if r.Header.Get("Authorization") != "" || r.Header.Get("User-Agent") != "" || r.Header.Get("X-Signed") != "yes" || r.ContentLength != int64(len(body)) {
				t.Errorf("unexpected PUT headers %v", r.Header)
			}
		case "/storage/v1/files/public-reads":
			writeJSON(w, 200, `{"status":"success","results":{"items":[{"index":0,"ok":true,"data":{"file_id":"`+testFileID+`","file_status":"ready","mime_type":"image/png","size_bytes":`+strconv.Itoa(len(s.bytes))+`,"url":"https://bucket.example.com/signed/get"}}]}}`)
		case "/signed/get":
			if r.Header.Get("Authorization") != "" {
				t.Error("the download sent a credential")
			}
			_, _ = w.Write(s.bytes)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
	}
}

func TestSendFileFromStandardInput(t *testing.T) {
	f, te := loggedIn(t)
	storage := &fakeStorage{}
	f.storage = storage.handle(t)
	var messages []string
	f.whatsapp = func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		messages = append(messages, string(body))
		writeJSON(w, 200, `{"status":"success","message":{"id":"55555555-5555-5555-5555-555555555555"}}`)
	}
	args := []string{"whatsapp", "messages", "create", "--input", `{"chat_id":"` + waAgentID + `","type":"image"}`, "--file", "-", "--filename", "a.png", "--idempotency-key", "send-a-png"}

	te.stdin = "png bytes"
	if res := te.run(append(args, "--dry-run")...); res.exit != 0 || len(storage.uploads)+len(messages) != 0 {
		t.Fatalf("dry run: %s", res.stdout)
	}
	for range 2 {
		if res := te.run(append(args, "--send")...); res.exit != 0 {
			t.Fatalf("send: %s %s", res.stdout, res.stderr)
		}
	}
	// The rerun reuses the file: same upload request and key, no second PUT.
	if storage.puts != 1 || string(storage.bytes) != "png bytes" || len(storage.uploads) != 2 ||
		storage.uploadKeys[0] != storage.uploadKeys[1] || storage.uploadKeys[0] == "send-a-png" ||
		storage.uploads[0] != storage.uploads[1] || !strings.Contains(storage.uploads[0], `"filename":"a.png","size":9,"mime_type":"image/png"`) {
		t.Fatalf("uploads: %v %v, %d puts", storage.uploadKeys, storage.uploads, storage.puts)
	}
	if len(messages) != 2 || !strings.Contains(messages[0], `"image":{"file_id":"`+testFileID+`"}`) || !strings.Contains(messages[0], `"chat_id":"`+waAgentID+`"`) {
		t.Fatalf("messages: %v", messages)
	}
}

func TestFileUploadAndDownload(t *testing.T) {
	f, te := loggedIn(t)
	storage := &fakeStorage{}
	f.storage = storage.handle(t)
	f.whatsapp = func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, 200, `{"status":"success","message":{"id":"55555555-5555-5555-5555-555555555555"}}`)
	}
	dir := t.TempDir()
	source, copied := filepath.Join(dir, "report.pdf"), filepath.Join(dir, "copy.pdf")
	if err := os.WriteFile(source, []byte("pdf bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	res := te.run("storage", "files", "upload", source, "--yes")
	if res.exit != 0 || res.data()["file_id"] != testFileID || storage.puts != 1 {
		t.Fatalf("upload: %s %s", res.stdout, res.stderr)
	}
	res = te.run("storage", "files", "download", testFileID, "--output", copied)
	if got, err := os.ReadFile(copied); res.exit != 0 || err != nil || string(got) != "pdf bytes" {
		t.Fatalf("download: %s %v", res.stdout, err)
	}
	res = te.run("whatsapp", "messages", "create", "--send", "--input", `{"chat_id":"`+waAgentID+`","type":"document"}`, "--file", source)
	if res.exit != 0 || !strings.Contains(storage.uploads[1], `"filename":"report.pdf"`) {
		t.Fatalf("send: %s %s", res.stdout, res.stderr)
	}
}

func TestFetchChatMessageMediaSends(t *testing.T) {
	f, te := loggedIn(t)
	var keys []string
	f.whatsapp = func(w http.ResponseWriter, r *http.Request) {
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		writeJSON(w, 200, `{"status":"success"}`)
	}
	res := te.run("whatsapp", "chat-messages", "fetch-media", waAgentID)
	if res.exit != 0 || len(keys) != 1 || keys[0] == "" {
		t.Fatalf("fetch-media: %s keys=%v", res.stdout, keys)
	}
}

// A replay while the file is processing still offers the target, and a second
// PUT answers 412: the bytes are there.
func TestUploadAlreadySent(t *testing.T) {
	f, te := loggedIn(t)
	storage := &fakeStorage{}
	handle := storage.handle(t)
	f.storage = func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/signed/put" {
			w.WriteHeader(http.StatusPreconditionFailed)
			return
		}
		handle(w, r)
	}
	te.stdin = "bytes"
	if res := te.run("storage", "files", "upload", "-", "--filename", "a.txt", "--yes"); res.exit != 0 || res.data()["file_id"] != testFileID {
		t.Fatalf("upload: %s", res.stdout)
	}
}
