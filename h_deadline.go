package trusttunnel

// NeedAdditionalReadDeadline: a stream over an HTTP body has no deadlines of its own. The caller
// wraps it for them, as it does an HTTP/3 client stream; without that SetReadDeadline only failed,
// and an inbound could not sniff any TrustTunnel connection.
func (h *httpConn) NeedAdditionalReadDeadline() bool {
	return true
}

// NeedAdditionalReadDeadline is not promoted through the embedded net.Conn.
func (c *udpConn) NeedAdditionalReadDeadline() bool {
	return true
}
