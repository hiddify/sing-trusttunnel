package trusttunnel

import (
	"net/http"

	"github.com/sagernet/sing/common"
)

// hServerHTTP2 lets a client send more before it is read. Go's server takes 1 MB for the whole connection, so
// uploads got one megabyte in a round trip: at most 140 Mbit/s at 60 ms, for all streams together.
func hServerHTTP2() *http.HTTP2Config {
	if common.LowMemory {
		return nil
	}
	return &http.HTTP2Config{
		MaxReceiveBufferPerConnection: 16 << 20,
		MaxReceiveBufferPerStream:     4 << 20,
	}
}
