package websocket

import "net/http"

func UpgradeResponse(w http.ResponseWriter, r *http.Request, acceptKey string) error {
	w.Header().Set("Upgrade", "websocket")
	w.Header().Set("Connection", "Upgrade")
	w.Header().Set("Sec-WebSocket-Accept", acceptKey)
	w.Header().Set("Sec-WebSocket-Version", "13")

	// Send 101 status
	w.WriteHeader(http.StatusSwitchingProtocols)

	// flush to make sure headers are sent
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
	return nil
}
