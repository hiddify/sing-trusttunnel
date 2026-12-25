package http2client

import (
	"os"
	"time"
)

// hSilenceTimeout is how long nothing may come over a connection on which something was sent, until it is asked
// with a PING, and then how long the answer may take. A variable for the tests.
var hSilenceTimeout = 15 * time.Second

// hSilence finds out that a connection is dead: the line was gone for a while, or a NAT forgot it. All streams
// share it, and TCP itself notices after a quarter of an hour, so every request hung until then.
//
// It asks only when a stream sent something and nothing came back, so a quiet connection sends nothing and the
// device may sleep. All of it is under the connection's access.
type hSilence struct {
	timer *time.Timer
	armed bool
	asked time.Time // when something was first sent after heard
	heard time.Time
	ping  time.Time // when it asked
}

// hAsked is called when a stream sends something.
func (cc *clientConn) hAsked() {
	s := &cc.silence
	if !s.asked.After(s.heard) {
		s.asked = time.Now()
	}
	if s.armed || cc.err != nil {
		return
	}
	s.armed = true
	if s.timer == nil {
		s.timer = time.AfterFunc(hSilenceTimeout, cc.hCheckSilence)
	} else {
		s.timer.Reset(hSilenceTimeout)
	}
}

// hCheckSilence runs while something was sent, not on a quiet connection.
func (cc *clientConn) hCheckSilence() {
	cc.access.Lock()
	s := &cc.silence
	if cc.err != nil || !s.asked.After(s.heard) {
		s.armed = false
		cc.access.Unlock()
		return
	}
	if s.ping.After(s.heard) {
		if left := hSilenceTimeout - time.Since(s.ping); left > 0 {
			s.timer.Reset(left)
			cc.access.Unlock()
			return
		}
		s.armed = false
		cc.access.Unlock()
		cc.close(os.ErrDeadlineExceeded)
		return
	}
	left := hSilenceTimeout - time.Since(s.asked)
	if left <= 0 {
		left = hSilenceTimeout
		s.ping = time.Now()
		cc.queueControl(func(w *frameWriter) error { return w.WritePing(false, [8]byte{}) })
	}
	s.timer.Reset(left)
	cc.access.Unlock()
}
