---
name: gasdb
description: Look up current fuel prices at gas stations in Spain using the GasDB JSON API at https://fuel.rbel.co. Use when the user asks for cheap or nearby petrol/diesel stations in Spain, fuel prices in a Spanish town, city, address or coordinates, or national/provincial fuel price averages (gasolina 95, gasolina 98, gasóleo A, gasóleo premium).
---

# GasDB fuel prices API

Read-only JSON API over the Spanish government's fuel station price data.

- Base URL: `https://fuel.rbel.co`
- Endpoints: `GET /api/search`, `GET /api/stats`
- No API key. **Rate limit: 20 requests/minute/IP**, shared with the website.
  Make one request per question where possible; don't loop over many towns.

## Search nearby stations

```bash
curl --silent --show-error --get 'https://fuel.rbel.co/api/search' \
  --data-urlencode 'location=el Masnou, Barcelona' \
  --data-urlencode 'fuel=gasoleo' \
  --data-urlencode 'radius=5' \
  --data-urlencode 'limit=5'
```

| Parameter | Values | Default |
|---|---|---|
| `location` | Town, city, landmark or address in Spain (≤512 bytes). Takes precedence over `lat`/`lng`. | — |
| `lat`, `lng` | Decimal coordinates; both required when `location` is absent | — |
| `radius` | Kilometres, `> 0` and `≤ 50` | `5` |
| `fuel` | `gasolina95`, `gasolina98`, `gasoleo`, `gasoleoPremium` (case-insensitive) | `gasolina95` |
| `limit` | Integer 1–100 | `20` |
| `lang` | `es` or `en` — only affects linked web pages, not JSON field names | `es` |

Rules:

- Always URL-encode `location` (use `--get --data-urlencode`).
- Unknown, repeated or out-of-range parameters return **HTTP 400** — the API
  never silently adjusts them. Don't send extra params.
- Map user wording to fuel codes: "petrol"/"gasolina"/"unleaded"/"95" →
  `gasolina95`; "98"/"super" → `gasolina98`; "diesel"/"gasóleo"/"gasoil" →
  `gasoleo`; "premium diesel" → `gasoleoPremium`.
- If a location returns 404, retry once with the province appended
  (e.g. `Masnou` → `el Masnou, Barcelona`).

### Response

```json
{
  "state": "ok",
  "meta": { "api_version": 1, "published_at": "17/10/2026 21:07:18",
            "publication_timezone": "Europe/Madrid", "storage_date": "2026-10-17", "...": "..." },
  "query": { "location": "soria", "resolved_location": "Soria", "lat": 41.76, "lng": -2.46,
             "radius_km": 5, "fuel": "gasoleo", "limit": 1, "lang": "es" },
  "total_stations": 13,
  "returned_stations": 1,
  "truncated": true,
  "stations": [{
    "id": "15272", "name": "DPM", "address": "POLIGONO LAS CASAS CALLE D, 44",
    "locality": "SORIA", "municipality": "Soria", "province": "SORIA", "postal_code": "42005",
    "hours": "L: 24H", "lat": 41.7815, "lng": -2.483722, "distance_km": 2.584,
    "prices_eur_per_l": { "gasolina95": 1.692, "gasolina98": null, "gasoleo": 1.751, "gasoleoPremium": null },
    "maps": { "osm": "https://www.openstreetmap.org/?mlat=...", "google_maps": "https://www.google.com/maps?q=..." }
  }],
  "radius_suggestions": [],
  "web_url": "/search?fuel=gasoleo&lang=es&location=soria&radius=5"
}
```

- `stations` are sorted by the selected fuel's price (cheapest first), then
  distance. Stations without that fuel sort last. Sorting happens before
  `limit`, so `stations[0]` is the cheapest in the whole radius.
- `total_stations` counts all matches; `truncated` is true when `limit` cut some.
- `prices_eur_per_l` always has all four fuels. `null` = not sold / no valid
  price — never free fuel.
- `distance_km` is straight-line, not driving distance. Say so if it matters.
- `hours` is the raw source schedule text (e.g. `L-D: 06:00-22:00`, `L: 24H`),
  in Spanish day abbreviations (L=lunes … D=domingo).
- Check `query.resolved_location` to confirm the geocoder picked the intended
  place; mention it if it differs from what the user said.

### Empty results

An empty search is **HTTP 200** with `state: "no_stations"` and
`stations: []`. `radius_suggestions` then lists wider radii that do have
stations, each with `radius_km`, `station_count` and a relative `url`
(prefix with `https://fuel.rbel.co`). Offer or follow the smallest suggestion.

## National statistics

```bash
curl --silent --show-error 'https://fuel.rbel.co/api/stats'
```

Takes no filters (only optional `lang`). Returns:

- `state`: `ok` or `no_prices`.
- `data_is_today`: whether the snapshot was published today (Madrid time).
- `national_prices.<fuel>`: `station_min`, `national_average`, `station_max`,
  `station_count` (nulls and 0 when no data).
- `province_averages.<fuel>.lowest` / `.highest`: up to two provinces each,
  with `province`, `average_eur_per_l`, `station_count`. This is only the two
  ends of the ranking — you cannot get a specific province's average from it.

## Freshness

Prices are a stored government snapshot refreshed roughly every 6 hours, not
live pump data. Use `meta.published_at` (`DD/MM/YYYY H:MM:SS`, Europe/Madrid)
for freshness — not `generated_at` or `storage_date`. When `data_is_today` is
false or the publication is old, tell the user the prices are "latest
available" rather than "today's".

## Errors

Errors are JSON: `{"api_version":1,"state":"<state>","error":"<message>"}`.

| HTTP | `state` | What to do |
|---|---|---|
| 400 | `invalid_request` | Fix parameters per `error` message |
| 404 | `location_not_found` | Add province / be more specific, retry once |
| 429 | `rate_limited` | Wait for `Retry-After` seconds; don't hammer |
| 500 | `search_failed` | Retry once later |
| 503 | `geocoding_unavailable` | Retry, or fall back to `lat`/`lng` if known |
| 503 | `prices_unavailable` | Report data is unavailable |

Check status code and `Content-Type` before parsing — proxies or unknown
routes may return non-JSON.

## Presenting results

- Format prices to 3 decimals with €/L (e.g. `1.751 €/L`), distances to 1
  decimal km.
- Show name, address + locality, price for the requested fuel, distance, and
  hours. Add other fuels only if asked.
- Link stations with `maps.google_maps` / `maps.osm`, or the station page
  `https://fuel.rbel.co/station/<id>` (add `?lang=en` for English).
- Link the full browser search with `https://fuel.rbel.co` + `web_url`.
- Mention the snapshot time from `meta.published_at`.
