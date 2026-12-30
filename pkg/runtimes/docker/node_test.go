/*
Copyright © 2020-2023 The k3d Author(s)

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/

package docker

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	k3d "github.com/k3d-io/k3d/v5/pkg/types"
)

// Docker may acknowledge an exec attach before its process starts. Its zero-valued
// initial inspection is indistinguishable from successful completion.
func TestExecCompletionAfterAttach(t *testing.T) {
	var finished atomic.Bool
	var importing atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/_ping"):
			w.Header().Set("API-Version", "1.45")
			fmt.Fprint(w, "OK")
		case strings.HasSuffix(r.URL.Path, "/containers/json"):
			fmt.Fprint(w, `[{"Id":"node"}]`)
		case strings.HasSuffix(r.URL.Path, "/containers/node/exec"):
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `{"Id":"exec"}`)
		case strings.HasSuffix(r.URL.Path, "/exec/exec/start"):
			_, _ = io.Copy(io.Discard, r.Body)
			conn, stream, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Error(err)
				return
			}
			defer conn.Close()
			fmt.Fprint(stream, "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: tcp\r\n\r\n")
			if err := stream.Flush(); err != nil {
				t.Error(err)
				return
			}
			if importing.Load() {
				raw, err := io.ReadAll(stream)
				if err != nil || string(raw) != "image-archive" {
					t.Errorf("unexpected stdin: %q, %v", raw, err)
				}
				finished.Store(true)
				return // a silent successful command should finish at EOF.
			}
			// Give the client time to inspect the newly created exec.
			time.Sleep(100 * time.Millisecond)
			finished.Store(true)
			fmt.Fprint(stream, "process failed")
			stream.Flush()
		case strings.HasSuffix(r.URL.Path, "/exec/exec/json"):
			code := 0
			if finished.Load() && !importing.Load() {
				code = 7
			}
			fmt.Fprintf(w, `{"Running":false,"ExitCode":%d}`, code)
		default:
			t.Errorf("unexpected Docker endpoint: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	t.Setenv("DOCKER_HOST", "tcp://"+strings.TrimPrefix(server.URL, "http://"))
	t.Setenv("DOCKER_CONTEXT", "")
	t.Setenv("DOCKER_API_VERSION", "1.45")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	logs, err := (Docker{}).ExecInNodeGetLogs(ctx, &k3d.Node{Name: "test"}, []string{"some-command"})
	if err == nil || !strings.Contains(err.Error(), "exit code '7'") {
		t.Fatalf("expected final process exit code 7; got %v", err)
	}
	got, err := io.ReadAll(logs)
	if err != nil || string(got) != "process failed" {
		t.Fatalf("unexpected exec logs: %q, %v", got, err)
	}

	importing.Store(true)
	finished.Store(false)
	err = (Docker{}).ExecInNodeWithStdin(ctx, &k3d.Node{Name: "test"}, []string{"import"}, io.NopCloser(strings.NewReader("image-archive")))
	if err != nil || !finished.Load() {
		t.Fatalf("silent import did not finish: %v", err)
	}
}

// A process that writes more than the buffers between it and k3d can hold only
// exits if k3d reads its output while it is still running.
func TestExecWithLargeOutput(t *testing.T) {
	output := strings.Repeat("x", 16<<20)
	var exited atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/_ping"):
			w.Header().Set("API-Version", "1.45")
			fmt.Fprint(w, "OK")
		case strings.HasSuffix(r.URL.Path, "/containers/json"):
			fmt.Fprint(w, `[{"Id":"node"}]`)
		case strings.HasSuffix(r.URL.Path, "/containers/node/exec"):
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `{"Id":"exec"}`)
		case strings.HasSuffix(r.URL.Path, "/exec/exec/start"):
			_, _ = io.Copy(io.Discard, r.Body)
			conn, _, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Error(err)
				return
			}
			defer conn.Close()
			fmt.Fprint(conn, "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: tcp\r\n\r\n")
			_, _ = io.WriteString(conn, output) // blocks until the client has read enough of it
			exited.Store(true)
		case strings.HasSuffix(r.URL.Path, "/exec/exec/json"):
			fmt.Fprintf(w, `{"Running":%t,"ExitCode":0}`, !exited.Load())
		default:
			t.Errorf("unexpected Docker endpoint: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	t.Setenv("DOCKER_HOST", "tcp://"+strings.TrimPrefix(server.URL, "http://"))
	t.Setenv("DOCKER_CONTEXT", "")
	t.Setenv("DOCKER_API_VERSION", "1.45")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logs, err := (Docker{}).ExecInNodeGetLogs(ctx, &k3d.Node{Name: "test"}, []string{"some-command"})
	if err != nil {
		t.Fatalf("expected the process to exit successfully; got %v", err)
	}
	got, err := io.ReadAll(logs)
	if err != nil || string(got) != output {
		t.Fatalf("expected %d bytes of output; got %d, %v", len(output), len(got), err)
	}
}
