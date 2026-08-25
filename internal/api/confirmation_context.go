package api

import "net/http"

// confirmationDrillID lets the client preserve the currently focused
// drill while the confirmation request is routed through the dashboard.
func confirmationDrillID(r *http.Request) string {
	if selected := r.Header.Get("X-Drill-Context"); selected != "" {
		return selected
	}
	return r.PathValue("id")
}
