package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rubiojr/gasdb/_server/translations"
	"github.com/rubiojr/gasdb/internal/gasdb"
	"github.com/rubiojr/gasdb/pkg/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHomePriceSummary(t *testing.T) {
	ctx := context.Background()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	storage, err := gasdb.NewStorage(ctx, filepath.Join(t.TempDir(), "prices.db"), logger)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, storage.Close()) })
	render := func(lang string) string {
		t.Helper()
		response := httptest.NewRecorder()
		renderHome(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/?lang="+lang, http.NoBody), storage, logger, translations.GetTranslations(lang))
		assert.Equal(t, 200, response.Code)
		return response.Body.String()
	}
	assert.Contains(t, render("en"), translations.GetEnglishTranslations().PricesUnavailable)
	data := api.GasStationList{
		Fecha: "01/01/2020 12:00:00",
		ListaEESSPrecio: []api.GasStation{
			{IDEESS: "1", Provincia: "Soria", PrecioGasolina95E5: "1,200"},
			{IDEESS: "2", Provincia: "Barcelona", PrecioGasolina95E5: "1,600"},
		},
	}
	save := func() {
		t.Helper()
		encoded, err := json.Marshal(data)
		require.NoError(t, err)
		require.NoError(t, storage.SavePrices(ctx, time.Now(), encoded))
	}
	save()
	for _, lang := range []string{"es", "en"} {
		page := render(lang)
		tr := translations.GetTranslations(lang)
		price := localPrice(lang)
		assert.Contains(t, page, `<html lang="`+lang+`">`)
		assert.Contains(t, page, `name="lang" value="`+lang+`"`)
		assert.Contains(t, page, tr.LatestPrices)
		assert.NotContains(t, page, tr.TodayPrices)
		assert.Contains(t, page, data.Fecha)
		assert.Contains(t, page, `<b class="num">`+price("1.200")+`</b>`, "lowest station price")
		assert.Contains(t, page, `<b class="num">`+price("1.600")+`</b>`, "highest station price")
		assert.Contains(t, page, `<td class="led">`+price("1.400")+`</td>`, "national average")
		assert.Contains(t, page, `<td class="totem-na">`+tr.NotAvailable+`</td>`)
		assert.Contains(t, page, tr.CheapestProvinces)
		assert.Contains(t, page, tr.MostExpensiveProvinces)
		assert.Contains(t, page, `class="province-name">Soria</span>`)
		assert.Contains(t, page, `class="province-amount">`+price("1.200")+` €</strong>`)
		assert.Contains(t, page, `name="radius"`)
	}
	// Replacing today's snapshot must refresh the displayed summary, too.
	data.ListaEESSPrecio[0].PrecioGasolina95E5 = "1,400"
	save()
	page := render("en")
	assert.Contains(t, page, `<td class="led">1.500</td>`)
	assert.Contains(t, page, `class="province-amount">1.400 €</strong>`)
}

// localPrice returns a function writing a price such as "1.200" with the
// language's decimal separator.
func localPrice(lang string) func(string) string {
	separator := translations.GetTranslations(lang).DecimalSeparator
	return func(price string) string {
		return strings.Replace(price, ".", separator, 1)
	}
}
