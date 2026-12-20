package trusttunnel

import (
	"net/http"
	"testing"
)

func TestHiddifyServerTakesBothHeaders(t *testing.T) {
	service := &Service{users: map[string]string{"user": "pass"}}
	for _, header := range []string{"Proxy-Authorization", "Authorization"} {
		request := &http.Request{Header: http.Header{header: {"Basic dXNlcjpwYXNz"}}}
		if username, ok := service.verify(requestAuthorization(request)); !ok || username != "user" {
			t.Fatalf("%s: refused", header)
		}
	}
	request := &http.Request{Header: http.Header{"Proxy-Authorization": {"Basic dXNlcjp3cm9uZw=="}}}
	if _, ok := service.verify(requestAuthorization(request)); ok {
		t.Fatal("a wrong password was taken")
	}
	// Proxy-Authorization wins when both are there
	request = &http.Request{Header: http.Header{"Proxy-Authorization": {"Basic dXNlcjpwYXNz"}, "Authorization": {"Basic dXNlcjp3cm9uZw=="}}}
	if _, ok := service.verify(requestAuthorization(request)); !ok {
		t.Fatal("Authorization was taken before Proxy-Authorization")
	}
}
