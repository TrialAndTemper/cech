package evalrun

import (
	"bufio"
	"context"
	"encoding/binary"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
)

// fakeForwarder stands in for the forwarder's container: it says it is
// ready, echoes each stdin line as a mark, and writes the frames a test
// sends it on its stdout.
type fakeForwarder struct {
	args   []string
	inR    *io.PipeReader
	inW    *io.PipeWriter
	outR   *io.PipeReader
	outW   *io.PipeWriter
	mu     sync.Mutex
	closed chan struct{}
}

func newFakeForwarder() *fakeForwarder {
	f := &fakeForwarder{closed: make(chan struct{})}
	f.inR, f.inW = io.Pipe()
	f.outR, f.outW = io.Pipe()
	return f
}

func (f *fakeForwarder) open(_ context.Context, _ string, args ...string) (stream, error) {
	f.args = args
	go func() {
		f.frame(frameReady, nil)
		sc := bufio.NewScanner(f.inR)
		for sc.Scan() {
			f.frame(frameMark, []byte(sc.Text()))
		}
		_ = f.outW.Close()
		close(f.closed)
	}()
	return stream{in: f.inW, out: f.outR, wait: func() error { <-f.closed; return nil }}, nil
}

func (f *fakeForwarder) frame(kind byte, payload []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	h := make([]byte, 5)
	h[0] = kind
	binary.BigEndian.PutUint32(h[1:], uint32(len(payload)))
	_, _ = f.outW.Write(append(h, payload...))
}

// export sends an export frame as the forwarder writes it.
func (f *fakeForwarder) export(meta, body string) {
	p := make([]byte, 4)
	binary.BigEndian.PutUint32(p, uint32(len(meta)))
	f.frame(frameExport, append(append(p, meta...), body...))
}

// recorder is a receiver that keeps what it was handed.
type recorder struct {
	mu  sync.Mutex
	got []string
}

func (r *recorder) ServeHTTP(_ http.ResponseWriter, req *http.Request) {
	body, _ := io.ReadAll(req.Body)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.got = append(r.got, strings.Join([]string{req.Method, req.URL.Path, req.Header.Get("Content-Type"), req.Header.Get("Content-Encoding"), string(body)}, " "))
}

func (r *recorder) list() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.got...)
}

// testForwarder starts a batch's forwarder on a fake stream and returns
// the batch, the fake and the receiver.
func testForwarder(t *testing.T) (*Batch, *fakeForwarder, *recorder) {
	t.Helper()
	fw := newFakeForwarder()
	b := testBatch(&fakeEngine{})
	b.e.stream = fw.open
	r := &recorder{}
	if err := b.startForwarder(t.Context(), r); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fw.inW.Close() })
	return b, fw, r
}

const protobufMeta = `{"method":"POST","path":"/r1/v1/logs","type":"application/x-protobuf","encoding":"gzip"}`

// TestFlush checks that Flush returns only once the exports the
// forwarder sent before it have reached the receiver, in order and as
// the harness sent them, and that an export whose path names no run is
// dropped (criteria 15 and 24).
func TestFlush(t *testing.T) {
	b, fw, r := testForwarder(t)
	fw.export(protobufMeta, "first")
	fw.export(`{"method":"POST","path":"http://elsewhere/r1/v1/logs","type":"application/x-protobuf","encoding":""}`, "absolute")
	fw.export(protobufMeta, "second")
	if err := b.Flush(t.Context()); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"POST /r1/v1/logs application/x-protobuf gzip first",
		"POST /r1/v1/logs application/x-protobuf gzip second",
	}
	if got := r.list(); !slices.Equal(got, want) {
		t.Errorf("after Flush the receiver had %q; want %q", got, want)
	}
}

// TestFlushAtOnce checks that runs ending together, each calling Flush,
// each get their own answer.
func TestFlushAtOnce(t *testing.T) {
	b, _, _ := testForwarder(t)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if err := b.Flush(t.Context()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}

// TestFlushBrokenStream checks that Flush says so when the forwarder's
// stream ended or sent a frame too long to be one, so a run whose
// telemetry may be lost counts as one that errors (criterion 24).
func TestFlushBrokenStream(t *testing.T) {
	b, fw, _ := testForwarder(t)
	_ = fw.outW.Close()
	if err := b.Flush(t.Context()); err == nil || !strings.Contains(err.Error(), "broke") {
		t.Errorf("Flush after the stream ended: %v; want an error saying it broke", err)
	}
	b, fw, _ = testForwarder(t)
	h := make([]byte, 5)
	h[0] = frameExport
	binary.BigEndian.PutUint32(h[1:], maxFrame+1)
	// Written before Flush, so the reader meets it before any mark.
	if _, err := fw.outW.Write(h); err != nil {
		t.Fatal(err)
	}
	if err := b.Flush(t.Context()); err == nil || !strings.Contains(err.Error(), "broke") {
		t.Errorf("Flush after a frame too long: %v; want an error saying it broke", err)
	}
}

// TestStartForwarderNotReady checks that a forwarder that ends before it
// listens fails the batch's start.
func TestStartForwarderNotReady(t *testing.T) {
	b := testBatch(&fakeEngine{})
	b.e.stream = func(context.Context, string, ...string) (stream, error) {
		inR, inW := io.Pipe()
		go func() { _, _ = io.Copy(io.Discard, inR) }()
		return stream{in: inW, out: io.NopCloser(strings.NewReader("")), wait: func() error { return nil }}, nil
	}
	if err := b.startForwarder(t.Context(), &recorder{}); err == nil {
		t.Error("a forwarder that never said it was ready started")
	}
}

// TestForwarderStderr checks that when the forwarder's command ends, the
// error says what it wrote on its stderr, as the engine's other commands
// do.
func TestForwarderStderr(t *testing.T) {
	s := stream{
		in: nopWriteCloser{}, out: io.NopCloser(strings.NewReader("")), wait: func() error { return nil },
		stderr: func() string { return "Error: no such image\n" },
	}
	f := &forwarder{s: s, waiting: map[string]chan struct{}{}, done: make(chan struct{})}
	go f.read(t.Context(), http.NotFoundHandler(), make(chan struct{}))
	<-f.done
	if f.err == nil || !strings.Contains(f.err.Error(), "broke") || !strings.Contains(f.err.Error(), "no such image") {
		t.Errorf("error %v; want the stream broke, with the command's stderr", f.err)
	}
}

// TestTailBuffer checks that the stderr buffer keeps only its last
// 2*maxStderr bytes, so a chatty command cannot fill memory.
func TestTailBuffer(t *testing.T) {
	var b tailBuffer
	for range 3 * maxStderr {
		_, _ = b.Write([]byte("a"))
	}
	_, _ = b.Write([]byte("end"))
	if got := b.String(); len(got) != 2*maxStderr || !strings.HasSuffix(got, "end") {
		t.Errorf("kept %d bytes ending %q; want %d ending with the last write", len(got), got[len(got)-3:], 2*maxStderr)
	}
}

type nopWriteCloser struct{}

func (nopWriteCloser) Write(p []byte) (int, error) { return len(p), nil }
func (nopWriteCloser) Close() error                { return nil }
