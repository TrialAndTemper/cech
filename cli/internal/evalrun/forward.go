package evalrun

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// The kinds of frame the forwarder writes on its stdout, each a kind
// byte, a 4-byte big-endian length and that many bytes.
const (
	// frameReady says the forwarder listens on otlpPort.
	frameReady = 0
	// frameExport is one export: a 4-byte length, the JSON of its
	// method, path and content headers, and its body's first maxExport
	// bytes.
	frameExport = 1
	// frameMark echoes a line cech eval wrote on the forwarder's stdin.
	frameMark = 2
	// maxFrame bounds a frame's length: an export's body and its
	// headers.
	maxFrame = maxExport + 64<<10
)

// forwarderJS answers each request on otlpPort with 200 once it has
// written it as an export frame on its stdout, and echoes each line on
// its stdin as a mark frame. On Linux, Node.js writes to a pipe at
// once, so a frame is on its way before the answer and before any
// later mark. It ends when its stdin does.
var forwarderJS = fmt.Sprintf(`"use strict";
const http = require("http");
const max = %d;
function frame(kind, payload) {
  const h = Buffer.alloc(5);
  h.writeUInt8(kind, 0);
  h.writeUInt32BE(payload.length, 1);
  process.stdout.write(Buffer.concat([h, payload]));
}
http.createServer((req, res) => {
  const chunks = [];
  let kept = 0;
  req.on("data", (c) => {
    if (kept < max) {
      const k = c.subarray(0, max - kept);
      chunks.push(k);
      kept += k.length;
    }
  });
  req.on("end", () => {
    const meta = Buffer.from(JSON.stringify({
      method: req.method, path: req.url,
      type: req.headers["content-type"] || "", encoding: req.headers["content-encoding"] || "",
    }));
    const n = Buffer.alloc(4);
    n.writeUInt32BE(meta.length, 0);
    frame(%d, Buffer.concat([n, meta, ...chunks]));
    res.writeHead(200, { "Content-Type": "application/x-protobuf" });
    res.end();
  });
}).listen(%d, () => frame(%d, Buffer.alloc(0)));
let pending = "";
process.stdin.setEncoding("utf8");
process.stdin.on("data", (d) => {
  pending += d;
  let i;
  while ((i = pending.indexOf("\n")) >= 0) {
    const line = pending.slice(0, i);
    pending = pending.slice(i + 1);
    if (line) frame(%d, Buffer.from(line));
  }
});
process.stdin.on("end", () => process.exit(0));
`, maxExport, frameExport, otlpPort, frameReady, frameMark)

// stream is a command running with its stdin and stdout connected.
type stream struct {
	in   io.WriteCloser
	out  io.ReadCloser
	wait func() error
	// stderr gives the end of what the command wrote on its stderr, or
	// is nil.
	stderr func() string
}

// streamCommand starts name with args, its stdin and stdout connected,
// until ctx ends. It keeps the end of the command's stderr, so an error
// can say why the command stopped.
func streamCommand(ctx context.Context, name string, args ...string) (stream, error) {
	cmd := exec.CommandContext(ctx, name, args...) // #nosec G204 -- the engine and its arguments are cech's own
	tail := &tailBuffer{}
	cmd.Stderr = tail
	in, err := cmd.StdinPipe()
	if err != nil {
		return stream{}, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return stream{}, err
	}
	if err := cmd.Start(); err != nil {
		return stream{}, err
	}
	wait := sync.OnceValue(cmd.Wait)
	return stream{in: in, out: out, wait: wait, stderr: func() string {
		// The command's stdout has ended, so it is ending too; waiting
		// for it lets its last stderr in, but never for long.
		done := make(chan struct{})
		go func() { _ = wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
		return tail.String()
	}}, nil
}

// tailBuffer keeps the last 2*maxStderr bytes written to it.
type tailBuffer struct {
	mu sync.Mutex
	b  []byte
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, p...)
	if over := len(t.b) - 2*maxStderr; over > 0 {
		t.b = t.b[over:]
	}
	return len(p), nil
}

func (t *tailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.b)
}

// forwarder is the running forwarder of a batch.
type forwarder struct {
	s stream
	// mu guards waiting and n; the reader takes it to wake a Flush, so
	// nothing that can block is done while holding it.
	mu      sync.Mutex
	waiting map[string]chan struct{}
	n       int
	// write keeps marks written on the forwarder's stdin whole when
	// runs flush at once.
	write sync.Mutex
	// done is closed when the forwarder's stdout ends, and err then
	// says why.
	done chan struct{}
	err  error
}

// startForwarder starts the batch's forwarder attached, so its exports
// reach cech eval on the engine's own connection to its containers,
// which works where the engine runs in a virtual machine, and hands
// each export to h as it arrives. It returns once the forwarder
// listens.
func (b *Batch) startForwarder(ctx context.Context, h http.Handler) error {
	args := append(append([]string{
		"run", "--rm", "--interactive", "--name", b.otlp, "--network", b.internal, "--network-alias", otlpHost, "--read-only",
	}, append(b.e.confined(b.id), b.e.user()...)...),
		b.s.Image, "node", "--eval", forwarderJS)
	open := b.e.stream
	if open == nil {
		open = streamCommand
	}
	// The forwarder lives as long as the batch, not as ctx, which only
	// bounds the start; Close ends it.
	life := context.WithoutCancel(ctx)
	s, err := open(life, b.e.bin, args...)
	if err != nil {
		return err
	}
	f := &forwarder{s: s, waiting: map[string]chan struct{}{}, done: make(chan struct{})}
	ready := make(chan struct{})
	go f.read(life, h, ready)
	b.fwd = f
	select {
	case <-ready:
		return nil
	case <-f.done:
		return f.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// read hands each export frame to h, in the order the forwarder wrote
// them, and wakes the Flush waiting for each mark.
func (f *forwarder) read(ctx context.Context, h http.Handler, ready chan struct{}) {
	r := bufio.NewReaderSize(f.s.out, 64<<10)
	readyOnce := sync.OnceFunc(func() { close(ready) })
	var err error
	for {
		var head [5]byte
		if _, err = io.ReadFull(r, head[:]); err != nil {
			break
		}
		size := binary.BigEndian.Uint32(head[1:])
		if size > maxFrame {
			err = fmt.Errorf("a frame of %d bytes", size)
			break
		}
		payload := make([]byte, size)
		if _, err = io.ReadFull(r, payload); err != nil {
			break
		}
		switch head[0] {
		case frameReady:
			readyOnce()
		case frameExport:
			deliverFrame(ctx, payload, h)
		case frameMark:
			f.mu.Lock()
			if c := f.waiting[string(payload)]; c != nil {
				close(c)
				delete(f.waiting, string(payload))
			}
			f.mu.Unlock()
		}
	}
	if errors.Is(err, io.EOF) {
		err = errors.New("it ended")
	}
	if f.s.stderr != nil {
		if tail := stderrTail(f.s.stderr()); tail != "" {
			err = fmt.Errorf("%w: %s", err, tail)
		}
	}
	f.err = fmt.Errorf("the telemetry forwarder's stream broke: %w", err)
	close(f.done)
}

// savedExport is the JSON before an export's body.
type savedExport struct {
	Method   string `json:"method"`
	Path     string `json:"path"`
	Type     string `json:"type"`
	Encoding string `json:"encoding"`
}

// deliverFrame hands the export in payload to h as the request the
// harness sent. One whose headers do not decode, or whose path, the
// one part a run chooses, is not a plain path, names no run's logs and
// is dropped.
func deliverFrame(ctx context.Context, payload []byte, h http.Handler) {
	if len(payload) < 4 {
		return
	}
	n := binary.BigEndian.Uint32(payload)
	if int64(n) > int64(len(payload)-4) {
		return
	}
	var x savedExport
	if json.Unmarshal(payload[4:4+n], &x) != nil {
		return
	}
	if u, err := url.ParseRequestURI(x.Path); err != nil || u.Host != "" || !strings.HasPrefix(x.Path, "/") {
		return
	}
	req, err := http.NewRequestWithContext(ctx, x.Method, "http://"+otlpHost+x.Path, bytes.NewReader(payload[4+n:]))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", x.Type)
	if x.Encoding != "" {
		req.Header.Set("Content-Encoding", x.Encoding)
	}
	h.ServeHTTP(&discardResponse{header: http.Header{}}, req)
}

// Flush returns once every export the forwarder answered before the
// call has reached the receiver, so a run whose container has ended
// has all its telemetry in. It writes a mark on the forwarder's stdin
// and waits for the forwarder to echo it after those exports. If the
// forwarder's stream broke, exports may be lost, and it says so.
func (b *Batch) Flush(ctx context.Context) error {
	f := b.fwd
	c := make(chan struct{})
	f.mu.Lock()
	f.n++
	mark := fmt.Sprintf("mark-%d", f.n)
	f.waiting[mark] = c
	f.mu.Unlock()
	f.write.Lock()
	_, err := io.WriteString(f.s.in, mark+"\n")
	f.write.Unlock()
	if err != nil {
		return fmt.Errorf("asking the telemetry forwarder for its exports: %w", err)
	}
	select {
	case <-c:
		return nil
	case <-f.done:
		return f.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// stop ends the forwarder by closing its stdin, and waits for it.
func (f *forwarder) stop() {
	_ = f.s.in.Close()
	<-f.done
	_ = f.s.wait()
}

// discardResponse takes the receiver's answer, which no one reads: the
// receiver counts an export it rejects itself.
type discardResponse struct{ header http.Header }

func (d *discardResponse) Header() http.Header         { return d.header }
func (d *discardResponse) Write(p []byte) (int, error) { return len(p), nil }
func (d *discardResponse) WriteHeader(int)             {}
