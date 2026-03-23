package identity

import (
	sdk "github.com/taubyte/go-sdk"
	"github.com/taubyte/go-sdk/database"
	"github.com/taubyte/go-sdk/event"
)

//export identity_resolve
func identity_resolve(e uint32) {
	h, err := event.HTTP(e)
	if err != nil {
		return
	}

	slug := h.Query().Get("slug")
	if slug == "" {
		h.Write([]byte(`{"error":"slug required"}`))
		h.Headers().Set("Content-Type", "application/json")
		h.Return(400)
		return
	}

	db, err := database.New("db_identity_store")
	if err != nil {
		h.Write([]byte(`{"error":"database unavailable"}`))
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

func init() {
	sdk.SetExport(identity_resolve)
}
