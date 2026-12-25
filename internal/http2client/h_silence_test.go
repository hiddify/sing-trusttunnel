package http2client

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

// hLineConn can go silent, as when a NAT forgot it: what is sent is taken and lost.
type hLineConn struct {
	net.Conn
	dead    atomic.Bool
	written atomic.Int64
}

func (c *hLineConn) Write(p []byte) (int, error) {
	c.written.Add(int64(len(p)))
	if c.dead.Load() {
		return len(p), nil
	}
	return c.Conn.Write(p)
}

// A dead connection ends its streams, and the next one gets another; a quiet one sends nothing and stays.
func TestH_SilentConnectionIsAsked(t *testing.T) {
	defer func(timeout time.Duration) { hSilenceTimeout = timeout }(hSilenceTimeout)
	hSilenceTimeout = 300 * time.Millisecond
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		b := make([]byte, 1024)
		for {
			n, err := r.Body.Read(b)
			if string(b[:n]) != "quiet" {
				w.Write(b[:n])
				w.(http.Flusher).Flush()
			}
			if err != nil {
				return
			}
		}
	}))
	server.Config.Protocols = new(http.Protocols)
	server.Config.Protocols.SetUnencryptedHTTP2(true)
	server.Start()
	defer server.Close()
	var line *hLineConn
	dials := 0
	client := NewClient(func(ctx context.Context) (net.Conn, error) {
		conn, err := new(net.Dialer).DialContext(ctx, "tcp", server.Listener.Addr().String())
		line = &hLineConn{Conn: conn}
		dials++
		return line, err
	})
	defer client.Close()
	open := func() *StreamConn {
		stream, err := client.Open(context.Background(), Request{Method: http.MethodConnect, Authority: "example.com:443"}, false)
		if err != nil {
			t.Fatal(err)
		}
		stream.SetReadDeadline(time.Now().Add(5 * time.Second))
		return stream
	}
	echo := func(stream *StreamConn) error {
		if _, err := stream.Write([]byte("ping")); err != nil {
			return err
		}
		_, err := io.ReadFull(stream, make([]byte, 4))
		return err
	}
	stream := open()
	if err := echo(stream); err != nil {
		t.Fatal(err)
	}
	// no answer to a request: it asks once, and the answer to that is enough
	if _, err := stream.Write([]byte("quiet")); err != nil {
		t.Fatal(err)
	}
	time.Sleep(4 * hSilenceTimeout)
	written := line.written.Load()
	time.Sleep(3 * hSilenceTimeout)
	if line.written.Load() != written {
		t.Fatal("a quiet connection sends something")
	}
	if err := echo(stream); err != nil || dials != 1 {
		t.Fatal("a quiet connection was closed: ", err)
	}
	time.Sleep(50 * time.Millisecond) // the server's last frames come first
	line.dead.Store(true)
	started := time.Now()
	if err := echo(stream); !errors.Is(err, os.ErrDeadlineExceeded) || time.Since(started) > 3*time.Second {
		t.Fatal("after ", time.Since(started), ": ", err)
	}
	if err := echo(open()); err != nil || dials != 2 {
		t.Fatal("no new connection: ", err)
	}
}
