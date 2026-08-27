package api

import "net/http"

// confirmationDrillID resolves the drill that owns the checkpoint being
// confirmed. The confirmation must act on the drill named in the request
// path so a stale focus from another drill cannot move a checkpoint that
// does not belong to it; the service verifies the checkpoint's ownership
// against this identifier.
func confirmationDrillID(r *http.Request) string {
	return r.PathValue("id")
}
