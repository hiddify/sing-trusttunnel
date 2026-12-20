package trusttunnel

import "net/http"

// requestAuthorization is the credentials of a request: Proxy-Authorization, where the
// TrustTunnel protocol puts them (PROTOCOL.md 9.1), then Authorization, where the clients of
// v0.4.0-beta.1 put them (160bdc8 moved them there, so Hiddify 5.9.x refused them with 403).
func requestAuthorization(request *http.Request) string {
	if value := request.Header.Get("Proxy-Authorization"); value != "" {
		return value
	}
	return request.Header.Get("Authorization")
}
