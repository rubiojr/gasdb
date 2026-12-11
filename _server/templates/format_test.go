package templates

import (
	"testing"

	"github.com/rubiojr/gasdb/_server/translations"
	"github.com/rubiojr/gasdb/pkg/api"
	"github.com/stretchr/testify/assert"
)

func TestProvinceName(t *testing.T) {
	tests := map[string]string{
		"PALMAS (LAS)":           "Las Palmas",
		"BALEARS (ILLES)":        "Illes Balears",
		"CORUÑA (A)":             "A Coruña",
		"RIOJA (LA)":             "La Rioja",
		"ÁVILA":                  "Ávila",
		"SANTA CRUZ DE TENERIFE": "Santa Cruz de Tenerife",
		"ARABA/ÁLAVA":            "Araba/Álava",
		"VALENCIA / VALÈNCIA":    "Valencia / València",
		" SORIA ":                "Soria",
		"":                       "",
	}
	for in, want := range tests {
		assert.Equal(t, want, provinceName(in), in)
	}
}

func TestTitleCase(t *testing.T) {
	tests := map[string]string{
		"CALLE EDUARDO SAAVEDRA, 24":             "Calle Eduardo Saavedra, 24",
		"AVENIDA EUROPA  EN  SORIA, 28":          "Avenida Europa en Soria, 28",
		"ZONA CENTRO COMERCIAL CALLE A, SN":      "Zona Centro Comercial Calle A, s/n",
		"CARRETERA N-122 KM 12,5":                "Carretera N-122 Km 12,5",
		"POLIGONO VALCORBA PARC Nº 52, SUR D-13": "Poligono Valcorba Parc Nº 52, Sur D-13",
		"DE LA PAZ": "De la Paz",
	}
	for in, want := range tests {
		assert.Equal(t, want, titleCase(in), in)
	}
}

func TestPriceFormatting(t *testing.T) {
	es := translations.GetSpanishTranslations()
	en := translations.GetEnglishTranslations()
	assert.Equal(t, "1,459", priceNumber("1,459", es))
	assert.Equal(t, "1.459", priceNumber("1,459", en))
	assert.Equal(t, "1,300", priceNumber("1,3", es), "prices keep three decimals")
	for _, invalid := range []string{"", "0", "-1,2", "abc", "NaN", "Inf"} {
		assert.Empty(t, priceNumber(invalid, es), invalid)
	}
	assert.Equal(t, "1,459 €", formatPrice("1,459", es))
	assert.Equal(t, es.NotAvailable, formatPrice("", es))
	assert.Equal(t, "2,5 km", formatKM(2468, es))
	assert.Equal(t, "2.5 km", formatKM(2468, en))
}

func TestSelectedFuel(t *testing.T) {
	tr := translations.GetSpanishTranslations()
	assert.Equal(t, FuelDiesel, selectedFuel(FuelDiesel, tr).Key)
	assert.Equal(t, "Diésel", selectedFuel(FuelDiesel, tr).Label, "labels drop the price list colon")
	assert.Equal(t, FuelGasoline95, selectedFuel("glp", tr).Key, "unknown fuels fall back to gasoline 95")
	station := &api.GasStation{
		PrecioGasolina95E5: "1", PrecioGasolina98E5: "2", PrecioGasoleoA: "3", PrecioGasoleoPremium: "4",
	}
	for key, want := range map[string]string{FuelGasoline95: "1", FuelGasoline98: "2", FuelDiesel: "3", FuelPremiumDiesel: "4"} {
		assert.Equal(t, want, stationFuelPrice(station, key), key)
	}
}

func TestCheapestIndex(t *testing.T) {
	stations := []api.StationWithDistance{
		{Station: &api.GasStation{PrecioGasolina95E5: "1,3"}},
		{Station: &api.GasStation{PrecioGasoleoA: "1,5"}},
		{Station: &api.GasStation{PrecioGasoleoA: "1,6"}},
	}
	assert.Equal(t, 0, cheapestIndex(stations, FuelGasoline95))
	assert.Equal(t, 1, cheapestIndex(stations, FuelDiesel), "stations without the fuel are skipped")
	assert.Equal(t, -1, cheapestIndex(stations, FuelPremiumDiesel))
}

func TestRadiusChoices(t *testing.T) {
	assert.Equal(t, []float64{5, 10, 25, 50}, radiusChoices(10))
	assert.Equal(t, []float64{5, 10, 25, 50}, radiusChoices(0))
	assert.Equal(t, []float64{2.5, 5, 10, 25, 50}, radiusChoices(2.5), "a custom radius stays selectable")
	assert.Equal(t, []float64{5, 10, 15, 25, 50}, radiusChoices(15))
}

func TestSearchQueryURL(t *testing.T) {
	tr := translations.GetEnglishTranslations()
	byPlace := SearchQuery{Location: "el Masnou, Barcelona", Lat: 41.4, Lng: 2.3, RadiusKM: 10}
	assert.Equal(t, "/search?fuel=gasoleo&lang=en&location=el+Masnou%2C+Barcelona&radius=10", string(byPlace.url(FuelDiesel, tr)),
		"a place search repeats the place, not the geocoded coordinates")
	byCoords := SearchQuery{Lat: 41.4797, Lng: -2.3118, RadiusKM: 2.5}
	assert.Equal(t, "/search?fuel=gasolina98&lang=en&lat=41.4797&lng=-2.3118&radius=2.5", string(byCoords.url(FuelGasoline98, tr)))
}

func TestSearchFormDefaults(t *testing.T) {
	assert.Equal(t, 5.0, searchRadius(SearchQuery{}))
	assert.Equal(t, 25.0, searchRadius(SearchQuery{RadiusKM: 25}))
	assert.Empty(t, searchCoordinate(SearchQuery{}, 0), "the home page has no coordinates")
	assert.Empty(t, searchCoordinate(SearchQuery{Location: "Soria", Lat: 41.7}, 41.7), "a place search doesn't keep its coordinates")
	assert.Equal(t, "41.7", searchCoordinate(SearchQuery{Lat: 41.7, Lng: -2.4}, 41.7))
}
