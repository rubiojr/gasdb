package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rubiojr/gasdb/_server/translations"
	"github.com/stretchr/testify/assert"
)

func TestWebSearch(t *testing.T) {
	fixture, _ := apiFixture(t, true)
	h := webSearchHandler{storage: fixture.storage, geocoder: fixture.geocoder, logger: fixture.logger, mapStyle: DefaultMapStyle}
	tr := translations.GetEnglishTranslations()
	for _, tt := range []struct {
		query  string
		status int
		text   string
	}{
		{"", http.StatusOK, tr.HomeTitle},
		{"&location=missing", http.StatusNotFound, tr.LocationNotFound},
		{"&location=down", http.StatusServiceUnavailable, tr.LocationSearchUnavailable},
		{"&location=Testville&lat=broken&lng=broken", http.StatusOK, "Testville, Testshire"},
		{"&lat=broken&lng=0", http.StatusBadRequest, "Invalid latitude value"},
		{"&lat=0&lng=broken", http.StatusBadRequest, "Invalid longitude value"},
		{"&lat=0&lng=0&radius=broken", http.StatusOK, "5.0 km"},
	} {
		t.Run(tt.query, func(t *testing.T) {
			r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/search?lang=en"+tt.query, http.NoBody)
			w := httptest.NewRecorder()
			h.search(w, r)
			assert.Equal(t, tt.status, w.Code)
			assert.Contains(t, w.Body.String(), tt.text)
		})
	}
}
