package main

import (
	"github.com/taubyte/go-sdk/database"
	"github.com/taubyte/go-sdk/event"
)

//export identity_resolve
func identity_resolve(e event.Event) {
	h, err := e.HTTP()
	if err != nil {
		return
	}

	slug, err := h.Query().Get("slug")
	if err != nil || slug == "" {
		h.Write([]byte(`{"error":"slug required"}`))
		h.Headers().Set("Content-Type", "application/json")
		h.Return(400)
		return
	}

	db, err := database.New("db_identity_store")
	if err != nil {
		h.Write([]byte(`{"error":"database unavailable"}`))
		h.Headers().Set("Content-Type", "application/json")
		h.Return(503)
		return
	}
	defer db.Close()

	data, err := db.Get("/identity/store/" + slug)
	if err != nil {
		h.Write([]byte(`{"error":"identity not found","slug":"` + slug + `"}`))
		h.Headers().Set("Content-Type", "application/json")
		h.Return(404)
		return
	}

	h.Write(data)
	h.Headers().Set("Content-Type", "application/json")
	h.Return(200)
}

func main() {}
