package translations

// GetSpanishTranslations returns all Spanish text strings
func GetSpanishTranslations() Translations {
	return Translations{
		Language:         "es",
		DecimalSeparator: ",",
		// Page titles
		HomeTitle:    "GasDB — Precios de carburantes en España",
		ResultsTitle: "GasDB — Resultados",

		// Home page
		HomeHeading:             "GasDB",
		BrandEyebrow:            "Carburantes en España",
		LocationLabel:           "¿Dónde repostas?",
		RadiusLabel:             "Radio",
		LocationPlaceholder:     "Ciudad o dirección",
		LocationExample:         "Ejemplo: Tibidabo, Barcelona",
		SearchButton:            "Buscar",
		UseLocationButton:       "Mi ubicación",
		GeolocationNotSupported: "Geolocalización no soportada",

		TodayPrices:               "Precios de hoy en España",
		LatestPrices:              "Últimos precios en España",
		PricesUnavailable:         "Los precios de los carburantes todavía no están disponibles.",
		PriceSummaryDescription:   "El mínimo y el máximo son precios de gasolineras individuales de toda España. La media nacional usa todas las gasolineras que publican un precio válido para cada carburante. La comparación provincial de abajo usa medias, no precios individuales.",
		PriceDataDate:             "Datos publicados:",
		PriceSummaryMethod:        "¿Cómo se calculan los precios?",
		FuelLabel:                 "Carburante",
		LowPrice:                  "Mínimo por estación",
		AveragePrice:              "Media nacional",
		HighPrice:                 "Máximo por estación",
		LowShort:                  "mín",
		HighShort:                 "máx",
		ProvincesTitle:            "Provincias",
		ProvincePricesDescription: "Medias provinciales del carburante seleccionado · €/L",
		ProvincePricesUnavailable: "Sin datos provinciales para este carburante.",
		CheapestProvinces:         "Más baratas",
		MostExpensiveProvinces:    "Más caras",

		// Geolocation messages
		RequestingLocation:  "Obteniendo tu ubicación...",
		LocationFound:       "¡Ubicación encontrada! Buscando gasolineras cercanas...",
		PermissionDenied:    "Permiso de ubicación denegado.",
		LocationUnavailable: "Información de ubicación no disponible.",
		LocationTimeout:     "Tiempo de espera de ubicación agotado.",
		UnknownError:        "Ocurrió un error desconocido.",

		// Results page
		NearbyStations:            "Gasolineras Cercanas",
		ResultsFor:                "Resultados para:",
		ResolvedLocation:          "Ubicación encontrada:",
		ResultsForCoords:          "Resultados para coordenadas:",
		SearchRadius:              "Radio de búsqueda:",
		NewSearchButton:           "Nueva Búsqueda",
		NoStationsFound:           "No se encontraron gasolineras en un radio de",
		LocationNotFound:          "Ubicación no encontrada.",
		LocationSearchUnavailable: "El servicio de búsqueda de ubicaciones no está disponible temporalmente. Inténtalo de nuevo en unos momentos.",
		StationsFound:             "Se encontraron",
		StationsWithin:            "estaciones en un radio de",
		OfYourLocation:            "de tu ubicación.",
		ExpandRadiusTitle:         "Ampliar el radio de búsqueda",
		SearchWithinRadius:        "Buscar en %d km",
		OneStation:                "1 gasolinera",
		StationCount:              "%d gasolineras",
		SortedByPrice:             "por precio",
		CheapestBadge:             "Más barata",

		// Results map
		ShowMapButton:  "🗺️ Ver mapa",
		HideMapButton:  "🗺️ Ocultar mapa",
		MapLabel:       "Mapa de gasolineras cercanas",
		MapLoading:     "Cargando mapa...",
		MapUnavailable: "No se pudo cargar el mapa. Inténtalo de nuevo más tarde.",
		SearchCenter:   "Ubicación de búsqueda",
		MapLocale: map[string]string{
			"AttributionControl.MapFeedback":             "Comentarios sobre el mapa",
			"AttributionControl.ToggleAttribution":       "Mostrar u ocultar la atribución",
			"CooperativeGesturesHandler.MacHelpText":     "Usa ⌘ + desplazamiento para hacer zoom en el mapa",
			"CooperativeGesturesHandler.MobileHelpText":  "Usa dos dedos para mover el mapa",
			"CooperativeGesturesHandler.WindowsHelpText": "Usa Ctrl + rueda del ratón para hacer zoom en el mapa",
			"Map.Title":                 "Mapa",
			"NavigationControl.ZoomIn":  "Acercar",
			"NavigationControl.ZoomOut": "Alejar",
			"Popup.Close":               "Cerrar",
		},

		// Station card
		MapButton:         "🗺️ OSM",
		GoogleMapsButton:  "📍 Google Maps",
		MapAltOSM:         "Ver en OpenStreetMap",
		MapAltGoogle:      "Ver en Google Maps",
		StationPageButton: "Ver mapa",
		StationPageAlt:    "Ver la página de esta gasolinera con su mapa",
		ShareButton:       "🔗 Compartir",
		ShareAlt:          "Compartir un enlace a esta gasolinera",
		LinkCopied:        "Enlace copiado al portapapeles",
		KmAway:            "km de distancia",
		Gasoline95:        "Gasolina 95:",
		Gasoline98:        "Gasolina 98:",
		Diesel:            "Diésel:",
		PremiumDiesel:     "Diésel Premium:",
		NotAvailable:      "N/D",

		Gasoline95Short:    "95",
		Gasoline98Short:    "98",
		DieselShort:        "Diésel",
		PremiumDieselShort: "Diésel+",

		// Station page
		StationNotFoundTitle: "GasDB — Gasolinera no encontrada",
		StationNotFound:      "No se encontró esta gasolinera. Puede que haya cerrado o que ya no publique precios.",
		StationMapLabel:      "Ubicación de la gasolinera",
		StationPrices:        "Precios",
		OpeningHours:         "Horario",

		// Fuels only listed on the station page, when sold
		Gasoline95E10:     "Gasolina 95 E10",
		Gasoline95Premium: "Gasolina 95 Premium",
		Gasoline98E10:     "Gasolina 98 E10",
		DieselB:           "Gasóleo B",
		Biodiesel:         "Biodiésel",
		Bioethanol:        "Bioetanol",
		LPG:               "GLP",
		CNG:               "GNC",
		LNG:               "GNL",
		Hydrogen:          "Hidrógeno",

		// Footer
		FooterCopyright: "Buscador de Gasolineras España",
	}
}
