package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rubiojr/gasdb/_server/templates"
	"github.com/rubiojr/gasdb/_server/translations"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestWebSearchFuel(t *testing.T) {
	for raw, want := range map[string]string{
		"":               templates.FuelGasoline95,
		"gasolina95":     templates.FuelGasoline95,
		"gasolina98e5":   templates.FuelGasoline98,
		"GASOLEO":        templates.FuelDiesel,
		"gasoleoa":       templates.FuelDiesel,
		"gasoleoPremium": templates.FuelPremiumDiesel,
		"glp":            templates.FuelGasoline95,
	} {
		assert.Equal(t, want, webSearchFuel(raw), raw)
	}
}

func TestWebSearchResultsByFuel(t *testing.T) {
	fixture, _ := apiFixture(t, true)
	h := webSearchHandler{storage: fixture.storage, geocoder: fixture.geocoder, logger: fixture.logger, mapStyle: DefaultMapStyle}
	get := func(query string) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.search(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/search?lang=en"+query, http.NoBody))
		require.Equal(t, http.StatusOK, w.Code)
		return w.Body.String()
	}

	page := get("&location=Testville&radius=5&fuel=gasoleoPremium")
	cards := strings.Split(page, `<article id="station-`)[1:]
	require.Len(t, cards, 4)
	assert.Contains(t, cards[0], "Premium near", "equal prices put the nearest first")
	assert.Contains(t, cards[0], `data-cheapest`)
	assert.Contains(t, cards[0], `<span class="led">1.200</span>`)
	assert.Contains(t, cards[1], "Premium far")
	assert.NotContains(t, cards[1], `data-cheapest`, "only the first cheapest station is marked")
	assert.Contains(t, cards[3], "No premium", "stations without the fuel come last")
	assert.Contains(t, cards[3], `<span class="led is-na" aria-hidden="true">—</span>`)
	assert.Contains(t, page, `href="/search?fuel=gasoleo&amp;lang=en&amp;location=Testville&amp;radius=5" class="fuel-btn fuel-gasoleo"`)
	assert.Contains(t, page, `class="fuel-btn fuel-gasoleoPremium" aria-label="Premium Diesel" aria-current="true"`)
	assert.Equal(t, 1, strings.Count(page, ` aria-current="true">`), "one fuel is current")
	assert.Contains(t, page, `name="fuel" value="gasoleoPremium"`, "searching again keeps the fuel")
	assert.Contains(t, page, `value="Testville"`, "the search form shows the search")
	assert.Contains(t, page, `name="radius" value="5" checked`)
	assert.Contains(t, page, `id="latitude" name="lat" value=""`, "a place search doesn't keep coordinates")

	page = get("&lat=0.01&lng=0&radius=2.5")
	assert.Contains(t, page, `id="latitude" name="lat" value="0.01"`, "a coordinate search keeps them to search again")
	assert.Contains(t, page, `name="radius" value="2.5" checked`, "a custom radius is offered too")
	assert.Contains(t, page, `class="fuel-btn fuel-gasolina95" aria-label="Gasoline 95" aria-current="true"`)
	assert.Contains(t, page, `name="fuel" value="gasolina95"`, "without a fuel, the search compares gasoline 95")
}
