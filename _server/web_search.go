package main

import (
	"errors"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/rubiojr/gasdb/_server/internal/search"
	"github.com/rubiojr/gasdb/_server/templates"
	"github.com/rubiojr/gasdb/_server/translations"
	"github.com/rubiojr/gasdb/internal/gasdb"
	"github.com/rubiojr/gasdb/pkg/api"
	"github.com/tkrajina/gpxgo/gpx"
)

const DefaultRadius = 5.0 // km

const metersPerKilometer = 1000

type webSearchHandler struct {
	storage  *gasdb.Storage
	geocoder *locationGeocoder
	logger   *slog.Logger
	mapStyle string
}

func (h webSearchHandler) search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	t := translations.GetTranslations(translations.GetLanguageFromQuery(query.Get("lang")))
	location, latStr, lngStr := query.Get("location"), query.Get("lat"), query.Get("lng")
	if location == "" && (latStr == "" || lngStr == "") {
		renderHome(w, r, h.storage, h.logger, t)
		return
	}

	radius := webSearchRadius(query.Get("radius"))
	fuelType := query.Get("fuel")
	if fuelType == "" {
		fuelType = fuelGasoline95
	}

	var point geocodedLocation
	if location != "" {
		var err error
		point, err = h.geocoder.lookup(r.Context(), location)
		if err != nil {
			h.renderLookupError(w, r, location, radius, err, &t)
			return
		}
	} else {
		lat, err := strconv.ParseFloat(latStr, 64)
		if err != nil {
			http.Error(w, "Invalid latitude value", http.StatusBadRequest)
			return
		}
		lng, err := strconv.ParseFloat(lngStr, 64)
		if err != nil {
			http.Error(w, "Invalid longitude value", http.StatusBadRequest)
			return
		}
		point.lat, point.lng = lat, lng
	}

	radiusMeters := radius * metersPerKilometer
	nearby, err := h.storage.NearbyPrices(r.Context(), point.lat, point.lng, radiusMeters)
	if err != nil {
		http.Error(w, "Error finding nearby stations: "+err.Error(), http.StatusInternalServerError)
		return
	}
	stations := webSearchStations(nearby, point, radiusMeters, fuelType)

	var suggestions []search.RadiusSuggestion
	if len(stations) == 0 {
		// Use the cached snapshot instead of logging extra nearby searches.
		prices, err := h.storage.GetLastPrices(r.Context())
		if err != nil {
			h.logger.Error("Error getting wider-radius suggestions", "error", err)
		} else {
			suggestions = search.SuggestRadii(prices.ListaEESSPrecio, point.lat, point.lng, radius, query)
		}
	}
	resultsMap := newResultsMap(stations, point.lat, point.lng, radius, fuelType, h.mapStyle)
	page := templates.ResultsPage(stations, location, point.name, point.lat, point.lng, radius, nil, suggestions, resultsMap, t)
	if err := page.Render(r.Context(), w); err != nil {
		h.logger.Error("Error rendering results page", "error", err)
	}
}

func (h webSearchHandler) renderLookupError(
	w http.ResponseWriter, r *http.Request, location string, radius float64, lookupErr error, t *translations.Translations,
) {
	status := http.StatusNotFound
	if !errors.Is(lookupErr, errLocationNotFound) {
		status = http.StatusServiceUnavailable
		t.LocationNotFound = t.LocationSearchUnavailable
		h.logger.Error("Location lookup failed", "error", lookupErr)
	}
	w.WriteHeader(status)
	page := templates.ResultsPage(nil, location, "", 0, 0, radius, lookupErr, nil, templates.ResultsMap{}, *t)
	if err := page.Render(r.Context(), w); err != nil {
		h.logger.Error("Error rendering location lookup error page", "error", err)
	}
}

func webSearchRadius(raw string) float64 {
	radius, err := strconv.ParseFloat(raw, 64)
	if err != nil || radius <= 0 {
		return DefaultRadius
	}
	return radius
}

func webSearchStations(nearby []*api.GasStation, point geocodedLocation, radiusMeters float64, fuelType string) []api.StationWithDistance {
	stations := make([]api.StationWithDistance, 0, len(nearby))
	for _, station := range nearby {
		stationLat, stationLng, ok := search.StationCoordinates(station)
		if !ok {
			continue
		}
		distance := gpx.Distance2D(point.lat, point.lng, stationLat, stationLng, true)
		if distance <= radiusMeters {
			stations = append(stations, api.StationWithDistance{Station: station, Distance: distance})
		}
	}

	sort.Slice(stations, func(i, j int) bool {
		priceI := getFuelPrice(stations[i].Station, fuelType)
		priceJ := getFuelPrice(stations[j].Station, fuelType)
		if priceI > 0 && priceJ > 0 {
			return priceI < priceJ
		}
		if priceI > 0 && priceJ == 0 {
			return true
		}
		if priceI == 0 && priceJ > 0 {
			return false
		}
		return stations[i].Distance < stations[j].Distance
	})
	return stations
}

func getFuelPrice(station *api.GasStation, fuelType string) float64 {
	raw := stationFuelPrice(station, strings.ToLower(fuelType))
	price, err := strconv.ParseFloat(strings.Replace(raw, ",", ".", 1), 64)
	if err != nil {
		return 0
	}
	return price
}

func stationFuelPrice(station *api.GasStation, fuelType string) string {
	switch fuelType {
	case "gasolina95e10":
		return station.PrecioGasolina95E10
	case fuelGasoline98, "gasolina98e5":
		return station.PrecioGasolina98E5
	case "gasolina98e10":
		return station.PrecioGasolina98E10
	case "gasolina95premium":
		return station.PrecioGasolina95E5Prem
	case fuelDiesel, "gasoleoa":
		return station.PrecioGasoleoA
	case "gasoleob":
		return station.PrecioGasoleoB
	case fuelPremiumDieselLower:
		return station.PrecioGasoleoPremium
	case "biodiesel":
		return station.PrecioBiodiesel
	case "bioetanol":
		return station.PrecioBioetanol
	case "glp", "gaseslicuados":
		return station.PrecioGasesLicuados
	case "gnc", "gasnatural":
		return station.PrecioGasNaturalComp
	case "gnl", "gasnaturallicuado":
		return station.PrecioGasNaturalLicuado
	case "hidrogeno":
		return station.PrecioHidrogeno
	default:
		// Gasoline 95 E5, including the gasolina95 and gasolina95e5 aliases.
		return station.PrecioGasolina95E5
	}
}
