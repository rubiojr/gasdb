package templates

import (
	"math"
	"net/url"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/a-h/templ"
	"github.com/rubiojr/gasdb/_server/translations"
	"github.com/rubiojr/gasdb/pkg/api"
)

// The fuels the site compares, by their search parameter.
const (
	FuelGasoline95    = "gasolina95"
	FuelGasoline98    = "gasolina98"
	FuelDiesel        = "gasoleo"
	FuelPremiumDiesel = "gasoleoPremium"
)

// fuelOption is one of the compared fuels, with its labels.
type fuelOption struct {
	Key   string
	Label string // full name, such as "Gasolina 95"
	Short string // button label, such as "95"
}

func fuelOptions(t translations.Translations) []fuelOption {
	return []fuelOption{
		{FuelGasoline95, fuelLabel(t.Gasoline95), t.Gasoline95Short},
		{FuelGasoline98, fuelLabel(t.Gasoline98), t.Gasoline98Short},
		{FuelDiesel, fuelLabel(t.Diesel), t.DieselShort},
		{FuelPremiumDiesel, fuelLabel(t.PremiumDiesel), t.PremiumDieselShort},
	}
}

// selectedFuel is the option for key, or gasoline 95 for an unknown key.
func selectedFuel(key string, t translations.Translations) fuelOption {
	options := fuelOptions(t)
	for _, option := range options {
		if option.Key == key {
			return option
		}
	}
	return options[0]
}

// fuelLabel drops the colon the price lists put after fuel names.
func fuelLabel(label string) string {
	return strings.TrimSuffix(label, ":")
}

// stationFuelPrice is the station's raw price for one of the compared fuels.
func stationFuelPrice(station *api.GasStation, key string) string {
	switch key {
	case FuelGasoline98:
		return station.PrecioGasolina98E5
	case FuelDiesel:
		return station.PrecioGasoleoA
	case FuelPremiumDiesel:
		return station.PrecioGasoleoPremium
	default:
		return station.PrecioGasolina95E5
	}
}

// parsePrice reads a price in the Ministry's "1,459" format. Missing, invalid
// and non-positive prices aren't prices.
func parsePrice(raw string) (float64, bool) {
	price, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(raw), ",", ".", 1), 64)
	if err != nil || price <= 0 || math.IsInf(price, 0) || math.IsNaN(price) {
		return 0, false
	}
	return price, true
}

// decimal formats v with the language's decimal separator.
func decimal(v float64, places int, t translations.Translations) string {
	s := strconv.FormatFloat(v, 'f', places, 64)
	if t.DecimalSeparator != "" && t.DecimalSeparator != "." {
		s = strings.Replace(s, ".", t.DecimalSeparator, 1)
	}
	return s
}

// priceNumber is a raw price with three decimals and no unit, or "" when the
// station has none.
func priceNumber(raw string, t translations.Translations) string {
	price, ok := parsePrice(raw)
	if !ok {
		return ""
	}
	return decimal(price, 3, t)
}

// formatPrice is a raw price in euros, or notAvailable.
func formatPrice(raw string, t translations.Translations) string {
	if number := priceNumber(raw, t); number != "" {
		return number + " €"
	}
	return t.NotAvailable
}

// formatKM is a distance in meters, in kilometers with one decimal.
func formatKM(meters float64, t translations.Translations) string {
	return decimal(meters/1000, 1, t) + " km"
}

func formatDecimal(value string) string {
	return strings.Replace(value, ",", ".", 1)
}

// cheapestIndex is the position of the first station with a price for fuel,
// which is the cheapest as results come sorted by it; -1 when none has one.
func cheapestIndex(stations []api.StationWithDistance, fuel string) int {
	for i, station := range stations {
		if _, ok := parsePrice(stationFuelPrice(station.Station, fuel)); ok {
			return i
		}
	}
	return -1
}

// SearchQuery is what the results page searched for, to link the same
// search with another fuel or radius.
type SearchQuery struct {
	Location string
	Lat, Lng float64
	RadiusKM float64
	Fuel     string
}

func (q SearchQuery) url(fuel string, t translations.Translations) templ.SafeURL {
	values := url.Values{
		"radius": {strconv.FormatFloat(q.RadiusKM, 'f', -1, 64)},
		"fuel":   {fuel},
		"lang":   {t.Language},
	}
	if q.Location != "" {
		values.Set("location", q.Location)
	} else {
		values.Set("lat", strconv.FormatFloat(q.Lat, 'f', -1, 64))
		values.Set("lng", strconv.FormatFloat(q.Lng, 'f', -1, 64))
	}
	return templ.SafeURL("/search?" + values.Encode())
}

// radiusChoices are the radii the search form offers, plus the current one.
func radiusChoices(current float64) []float64 {
	choices := []float64{5, 10, 25, 50}
	for _, choice := range choices {
		if choice == current {
			return choices
		}
	}
	if current <= 0 {
		return choices
	}
	choices = append(choices, current)
	for i := len(choices) - 1; i > 0 && choices[i] < choices[i-1]; i-- {
		choices[i], choices[i-1] = choices[i-1], choices[i]
	}
	return choices
}

func formatRadius(radius float64) string {
	return strconv.FormatFloat(radius, 'f', -1, 64)
}

// lowercaseWords stay lowercase inside Spanish and Catalan place names.
var lowercaseWords = map[string]bool{
	"de": true, "del": true, "la": true, "las": true, "los": true, "el": true,
	"y": true, "en": true, "i": true, "d'": true,
}

// titleCase turns the Ministry's uppercase text into "Calle de la Paz, 2".
func titleCase(s string) string {
	words := strings.Fields(strings.ToLower(s))
	for i, word := range words {
		switch {
		case word == "sn" || word == "s/n" || word == "sn,":
			words[i] = strings.Replace(word, "sn", "s/n", 1)
		case i > 0 && lowercaseWords[word]:
		default:
			words[i] = capitalize(word)
		}
	}
	return strings.Join(words, " ")
}

// capitalize uppercases the first letter of word and of each part after a
// slash or hyphen, as in "Araba/Álava".
func capitalize(word string) string {
	var b strings.Builder
	upper := true
	for _, r := range word {
		if upper && unicode.IsLetter(r) {
			r = unicode.ToUpper(r)
			upper = false
		}
		if r == '/' || r == '-' || r == '(' {
			upper = true
		}
		b.WriteRune(r)
	}
	return b.String()
}

// provinceName turns "PALMAS (LAS)" into "Las Palmas" and "SORIA" into "Soria".
func provinceName(s string) string {
	s = strings.TrimSpace(s)
	if open := strings.LastIndex(s, " ("); open > 0 && strings.HasSuffix(s, ")") {
		article := s[open+2 : len(s)-1]
		if utf8.RuneCountInString(article) <= 5 {
			s = article + " " + s[:open]
		}
	}
	return titleCase(s)
}
