package websocket

import (
	"crypto/sha1"
	"encoding/base64"
	"net/http"
	"strings"
)

const websocketGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

func ValidateHandshake(r *http.Request) bool {
	if !strings.EqualFold(r.Header.Get("Connection"), "upgrade") {
		return false
	}
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		return false
	}
	if r.Header.Get("Sec-WebSocket-Key") == "" {
		return false
	}
	if r.Header.Get("Sec-WebSocket-Version") != "13" {
		return false
	}

	return true
}

// GenerateAcceptKey creates the Sec-WebSocket-Accept header value
func GenerateAcceptKey(key string) string {
	hash := sha1.New()
	hash.Write([]byte(key + websocketGUID))
	return base64.StdEncoding.EncodeToString(hash.Sum(nil))
}
