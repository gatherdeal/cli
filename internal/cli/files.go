package cli

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/gatherdeal/cli/internal/auth"
	storagev1 "github.com/gatherdeal/cli/internal/generated/storage/v1"
	"github.com/gatherdeal/cli/internal/output"
	"github.com/gatherdeal/cli/internal/storage"
)

const (
	uploadOperation = "storage.files.upload"
	maxUploadBytes  = 200 << 20
	fileWaitTimeout = 5 * time.Minute
	// pendingFileID stands for the file_id of a file that is not uploaded yet.
	pendingFileID = "00000000-0000-0000-0000-000000000000"
)

var (
	flagFilename = FlagSpec{Name: "filename", Kind: kindString, Usage: "Name of the uploaded file, required when reading standard input (default: the file's name). Its extension sets the MIME type."}
	flagFile     = FlagSpec{Name: "file", Kind: kindString, Usage: "Upload this file (a path, or - for standard input; at most 200 MiB) and put its file_id into the --input member named by type. --dry-run uploads nothing."}
)

func fileCommands() []*Command {
	outlet := flagOutlet
	outlet.Usage = "Outlet id (UUID) the file belongs to (default: the organization)."
	upload := &Command{
		Operation: uploadOperation, Summary: "Upload a file, wait until it is ready and print its file_id. Uploaded files cannot be deleted.",
		Args:  []ArgSpec{{Name: "path", Usage: "File to upload, or - for standard input; at most 200 MiB."}},
		Flags: append(append([]FlagSpec{}, targetFlags...), outlet, flagFilename), Output: "json", Network: true, Run: runFileUpload,
	}
	upload.Write = &WritePolicy{Confirmation: ConfirmConfig, Preview: previewFileUpload}
	upload.Flags = append(upload.Flags, upload.Write.flags(upload.Contract())...)
	download := &Command{
		App: "storage", Path: []string{"storage", "files", "download"}, Summary: "Download a file.",
		Args: []ArgSpec{{Name: "file_id", Usage: "File id (UUID)."}},
		Flags: append(append([]FlagSpec{}, targetFlags...), flagOutlet,
			FlagSpec{Name: "output", Kind: kindString, Required: true, Usage: "Where to write the file: a path (replaced if it exists), or - for standard output."}),
		Output: "json", Network: true, Run: runFileDownload,
	}
	return []*Command{upload, download}
}

func (inv *Invocation) storageClient() (*storage.Client, error) {
	t, err := inv.resolveTarget(false)
	if err != nil {
		return nil, err
	}
	cred, err := inv.loadCredential(t)
	if err != nil {
		return nil, err
	}
	base, ok := t.disc.ServiceURL(storagev1.Service)
	if !ok {
		return nil, output.Errorf(output.ExitUnclassified, output.CodeServiceMissing, "%s does not advertise the Storage API", t.origin)
	}
	return storage.New(inv.httpClient(t, cred.token), inv.Env.HTTPBase, base)
}

// fileSource is the local file of an upload. file is nil when a dry run has
// standard input, which is then left unread.
type fileSource struct {
	file     *os.File
	Filename string `json:"filename"`
	Size     int64  `json:"size_bytes,omitempty"`
	MimeType string `json:"mime_type"`
	spooled  bool
}

func (s *fileSource) close() {
	if s.file == nil {
		return
	}
	_ = s.file.Close()
	if s.spooled {
		_ = os.Remove(s.file.Name())
	}
}

// openSource opens path, or copies standard input to a temporary file: an
// upload declares its size first.
func (inv *Invocation) openSource(path string, dryRun bool) (_ *fileSource, err error) {
	s := &fileSource{Filename: inv.str("filename")}
	if path == "-" && s.Filename == "" {
		return nil, usageError("--filename is required to read standard input")
	}
	if s.Filename == "" {
		s.Filename = filepath.Base(path)
	}
	s.MimeType = "application/octet-stream"
	if t, _, err := mime.ParseMediaType(mime.TypeByExtension(filepath.Ext(s.Filename))); err == nil {
		s.MimeType = t
	}
	if path == "-" && dryRun {
		return s, nil
	}
	defer func() {
		if err != nil {
			s.close()
		}
	}()
	if path == "-" {
		if inv.Env.Stdin == nil {
			return nil, usageError("standard input is unavailable")
		}
		if s.file, err = os.CreateTemp("", "gatherdeal-upload-*"); err != nil {
			return nil, output.Errorf(output.ExitUnclassified, output.CodeInternal, "cannot create a temporary file").WithCause(err)
		}
		s.spooled = true
		if s.Size, err = io.Copy(s.file, io.LimitReader(inv.Env.Stdin, maxUploadBytes+1)); err != nil {
			return nil, usageError("cannot read standard input: %v", err)
		}
		if _, err = s.file.Seek(0, io.SeekStart); err != nil {
			return nil, output.Errorf(output.ExitUnclassified, output.CodeInternal, "cannot read the temporary file").WithCause(err)
		}
	} else {
		if s.file, err = os.Open(path); err != nil {
			return nil, usageError("cannot open the file: %v", err)
		}
		info, err := s.file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			return nil, usageError("%s is not a regular file", path)
		}
		s.Size = info.Size()
	}
	if s.Size == 0 {
		return nil, usageError("the file is empty")
	}
	if s.Size > maxUploadBytes {
		return nil, usageError("the file exceeds 200 MiB")
	}
	return s, nil
}

// upload creates the file under key, sends its bytes unless they are already
// there, and waits until it is ready. The id is returned once the file exists.
func (inv *Invocation) upload(ctx context.Context, src *fileSource, key string) (string, error) {
	client, err := inv.storageClient()
	if err != nil {
		return "", err
	}
	if err := inv.recordWriteKey(); err != nil {
		return "", err
	}
	outlet := selectedOutlet(inv)
	created, correlation, err := client.Create(ctx, &storagev1.CreateFileUploadInput{Filename: src.Filename, Size: src.Size, MimeType: src.MimeType}, outlet, key)
	inv.Meta.CorrelationID = correlation
	if err != nil {
		return "", auth.Explain(err)
	}
	if created.Upload != nil {
		status, err := client.Put(ctx, created.Upload, src.file, src.Size)
		switch {
		case err != nil:
			// The answer was lost; the file's state tells whether the bytes arrived.
			file, _, readErr := client.Read(ctx, created.FileID, outlet)
			if readErr != nil || file.FileStatus == storagev1.FileStatusAwaitingUpload {
				return created.FileID, err
			}
		case status/100 == 2, status == http.StatusConflict, status == http.StatusPreconditionFailed:
			// 409 and 412: the bytes may be there already.
		default:
			return created.FileID, output.Errorf(output.ExitUnavailable, output.CodeUpstream, "the upload answered HTTP %d", status)
		}
	}
	return created.FileID, inv.awaitFile(ctx, client, created.FileID, outlet)
}

func (inv *Invocation) awaitFile(ctx context.Context, client *storage.Client, id, outlet string) error {
	deadline := inv.Env.now().Add(fileWaitTimeout)
	for {
		file, correlation, err := client.Read(ctx, id, outlet)
		inv.Meta.CorrelationID = correlation
		if err != nil {
			return auth.Explain(err)
		}
		switch file.FileStatus {
		case storagev1.FileStatusReady:
			return nil
		case storagev1.FileStatusAwaitingUpload, storagev1.FileStatusProcessing:
		default:
			return output.Errorf(output.ExitConflict, output.CodeFileUnavailable, "the file is %s", file.FileStatus)
		}
		if !inv.Env.now().Before(deadline) {
			e := output.Errorf(output.ExitUnavailable, output.CodeFileNotReady, "the file is still %s", file.FileStatus)
			e.Retryable = true
			return e
		}
		if err := inv.Env.sleep(ctx, 2*time.Second); err != nil {
			return err
		}
	}
}

func previewFileUpload(_ context.Context, inv *Invocation) (any, error) {
	if err := validateOutlet(inv); err != nil {
		return nil, err
	}
	src, err := inv.openSource(inv.Args[0], true)
	if err != nil {
		return nil, err
	}
	defer src.close()
	if _, err := inv.storageClient(); err != nil {
		return nil, err
	}
	return src, nil
}

func runFileUpload(ctx context.Context, inv *Invocation) (any, error) {
	if err := validateOutlet(inv); err != nil {
		return nil, err
	}
	src, err := inv.openSource(inv.Args[0], false)
	if err != nil {
		return nil, err
	}
	defer src.close()
	id, err := inv.upload(ctx, src, inv.Meta.Write.IdempotencyKey)
	if id == "" {
		return nil, err
	}
	result := struct {
		FileID string `json:"file_id"`
		*fileSource
	}{id, src}
	if err != nil {
		return result, inv.addHint(err, "Run the command again with --idempotency-key "+inv.Meta.Write.IdempotencyKey+" to continue this upload.")
	}
	return result, nil
}

func runFileDownload(ctx context.Context, inv *Invocation) (any, error) {
	path := inv.str("output")
	inv.rawOutput = path == "-"
	if path == "" {
		return nil, usageError("flag --output is required")
	}
	if inv.rawOutput && inv.isSet("jq") {
		return nil, usageError("--jq cannot be used with --output -")
	}
	id := inv.Args[0]
	if !uuidRE.MatchString(id) {
		return nil, usageError("file_id must be a UUID")
	}
	if err := validateOutlet(inv); err != nil {
		return nil, err
	}
	client, err := inv.storageClient()
	if err != nil {
		return nil, err
	}
	file, correlation, err := client.Read(ctx, id, selectedOutlet(inv))
	inv.Meta.CorrelationID = correlation
	if err != nil {
		return nil, auth.Explain(err)
	}
	if file.URL == "" {
		if file.FileStatus == storagev1.FileStatusUnavailable {
			return nil, output.Errorf(output.ExitConflict, output.CodeFileUnavailable, "the file is unavailable")
		}
		e := output.Errorf(output.ExitUnavailable, output.CodeFileNotReady, "the file is %s", file.FileStatus)
		e.Retryable = true
		return nil, e
	}
	if inv.rawOutput {
		_, err := client.Get(ctx, file.URL, inv.Env.Stdout)
		return nil, err
	}
	// A failed download leaves no partial file behind. 0o666 gives a new file
	// the umask's default mode; a replaced file keeps its own.
	partial, err := os.OpenFile(filepath.Join(filepath.Dir(path), ".gatherdeal-download-"+rand.Text()), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666) //nolint:gosec // a new file takes the umask default
	if err != nil {
		return nil, usageError("cannot write --output: %v", err)
	}
	defer os.Remove(partial.Name())
	defer partial.Close()
	if info, err := os.Stat(path); err == nil {
		if err := partial.Chmod(info.Mode().Perm()); err != nil {
			return nil, usageError("cannot write --output: %v", err)
		}
	}
	size, err := client.Get(ctx, file.URL, partial)
	if err != nil {
		return nil, err
	}
	if err := partial.Close(); err != nil {
		return nil, usageError("cannot write --output: %v", err)
	}
	if err := os.Rename(partial.Name(), path); err != nil {
		return nil, usageError("cannot write --output: %v", err)
	}
	return struct {
		FileID   string `json:"file_id"`
		Path     string `json:"path"`
		Size     int64  `json:"size_bytes"`
		MimeType string `json:"mime_type"`
	}{id, path, size, file.MimeType}, nil
}

// addHint appends hint to the hint err has, the login recovery included.
func (inv *Invocation) addHint(err error, hint string) error {
	e := output.AsError(inv.authRecovery(err))
	return e.WithHint(strings.TrimSpace(e.Hint + " " + hint))
}

// fileMembers are the members of a request body that take a file: objects
// with a file_id, in order of name.
func fileMembers(schema map[string]any) []string {
	defs, _ := schema["$defs"].(map[string]any)
	var takesFile func(any) bool
	takesFile = func(v any) bool {
		m, _ := v.(map[string]any)
		if ref, ok := m["$ref"].(string); ok {
			return takesFile(defs[strings.TrimPrefix(ref, "#/$defs/")])
		}
		if properties, ok := m["properties"].(map[string]any); ok {
			_, found := properties["file_id"]
			return found
		}
		alternatives, _ := m["oneOf"].([]any)
		return slices.ContainsFunc(alternatives, takesFile)
	}
	var members []string
	properties, _ := schema["properties"].(map[string]any)
	for name, property := range properties {
		if takesFile(property) {
			members = append(members, name)
		}
	}
	slices.Sort(members)
	return members
}

// addFileFlags gives a write whose --input takes a file id the --file flag,
// which uploads the file first.
func addFileFlags(c *Command) {
	if c.Operation == "" || c.Write == nil ||
		!slices.ContainsFunc(c.Flags, func(f FlagSpec) bool { return f.Name == flagInput.Name }) {
		return
	}
	members := fileMembers(requestSchemas()[c.Operation])
	if len(members) == 0 {
		return
	}
	c.Flags = append(c.Flags, flagFile, flagFilename)
	preview := c.Write.Preview
	c.Run = withFile(members, preview, c.Run)
	c.Write.Preview = withFile(members, preview, preview)
}

type commandFunc = func(context.Context, *Invocation) (any, error)

// withFile uploads --file, sets its id in the body member that type selects
// and runs next. The whole request passes preview before the upload.
func withFile(members []string, preview, next commandFunc) commandFunc {
	return func(ctx context.Context, inv *Invocation) (any, error) {
		if !inv.isSet("file") {
			if inv.isSet("filename") {
				return nil, usageError("--filename requires --file")
			}
			return next(ctx, inv)
		}
		path := inv.str("file")
		if path == "-" && inv.str("input") == "-" {
			return nil, usageError("--file - and --input - both read standard input")
		}
		raw, err := ReadBody[json.RawMessage](inv.str("input"), inv.Env.Stdin)
		if err != nil {
			return nil, err
		}
		var body, member map[string]json.RawMessage
		var kind string
		if err := json.Unmarshal(*raw, &body); err != nil {
			return nil, decodeError("--input", err)
		}
		_ = json.Unmarshal(body["type"], &kind)
		if !slices.Contains(members, kind) {
			return nil, usageError("--file needs an --input type of %s", strings.Join(members, ", "))
		}
		if body[kind] != nil {
			if err := json.Unmarshal(body[kind], &member); err != nil {
				return nil, decodeError("--input", err)
			}
		}
		if _, set := member["file_id"]; set {
			return nil, usageError("--file cannot be combined with %s.file_id", kind)
		}
		if member == nil {
			member = map[string]json.RawMessage{}
		}
		setFile := func(id string) error {
			member["file_id"], _ = json.Marshal(id)
			if body[kind], err = json.Marshal(member); err != nil {
				return decodeError("--input", err)
			}
			data, err := json.Marshal(body)
			if err != nil {
				return decodeError("--input", err)
			}
			*inv.strs["input"] = string(data)
			return nil
		}
		if err := setFile(pendingFileID); err != nil {
			return nil, err
		}
		src, err := inv.openSource(path, inv.Meta.Write.DryRun)
		if err != nil {
			return nil, err
		}
		defer src.close()
		if inv.Meta.Write.DryRun {
			inv.Env.stderrf("Dry run: %s is not uploaded; file_id is a placeholder.\n", src.Filename)
			return next(ctx, inv)
		}
		inv.Meta.Write.DryRun = true
		_, err = preview(ctx, inv)
		inv.Meta.Write.DryRun = false
		if err != nil {
			return nil, err
		}
		key := inv.Meta.Write.IdempotencyKey
		// The same command key uploads the same file again.
		sum := sha256.Sum256([]byte("file:" + key))
		id, err := inv.upload(ctx, src, hex.EncodeToString(sum[:16]))
		if err != nil {
			return nil, inv.addHint(err, fmt.Sprintf("Nothing was sent. Run the command again with --idempotency-key %s to reuse the upload.", key))
		}
		if err := setFile(id); err != nil {
			return nil, err
		}
		return next(ctx, inv)
	}
}
