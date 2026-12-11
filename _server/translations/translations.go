package translations

// Translations contains all text strings for the application
type Translations struct {
	Language string
	// DecimalSeparator separates the decimals of prices and distances.
	DecimalSeparator string

	// Page titles
	HomeTitle    string
	ResultsTitle string

	// Home page
	HomeHeading             string
	BrandEyebrow            string
	LocationLabel           string
	RadiusLabel             string
	LocationPlaceholder     string
	LocationExample         string
	SearchButton            string
	UseLocationButton       string
	GeolocationNotSupported string

	// Daily nationwide price summary
	TodayPrices               string
	LatestPrices              string
	PricesUnavailable         string
	PriceSummaryDescription   string
	PriceSummaryMethod        string
	PriceDataDate             string
	FuelLabel                 string
	LowPrice                  string
	AveragePrice              string
	HighPrice                 string
	LowShort                  string
	HighShort                 string
	ProvincesTitle            string
	ProvincePricesDescription string
	ProvincePricesUnavailable string
	CheapestProvinces         string
	MostExpensiveProvinces    string

	// Geolocation messages
	RequestingLocation  string
	LocationFound       string
	PermissionDenied    string
	LocationUnavailable string
	LocationTimeout     string
	UnknownError        string

	// Results page
	NearbyStations            string
	ResultsFor                string
	ResolvedLocation          string
	ResultsForCoords          string
	SearchRadius              string
	NewSearchButton           string
	NoStationsFound           string
	LocationNotFound          string
	LocationSearchUnavailable string
	StationsFound             string
	StationsWithin            string
	OfYourLocation            string
	ExpandRadiusTitle         string
	SearchWithinRadius        string
	OneStation                string
	StationCount              string
	SortedByPrice             string
	CheapestBadge             string

	// Results map
	ShowMapButton  string
	HideMapButton  string
	MapLabel       string
	MapLoading     string
	MapUnavailable string
	SearchCenter   string
	// MapLocale overrides MapLibre's built-in English UI strings.
	MapLocale map[string]string

	// Station card
	MapButton         string
	GoogleMapsButton  string
	MapAltOSM         string
	MapAltGoogle      string
	StationPageButton string
	StationPageAlt    string
	ShareButton       string
	ShareAlt          string
	LinkCopied        string
	KmAway            string
	Gasoline95        string
	Gasoline98        string
	Diesel            string
	PremiumDiesel     string
	NotAvailable      string
	// Short fuel names for buttons and price lists
	Gasoline95Short    string
	Gasoline98Short    string
	DieselShort        string
	PremiumDieselShort string

	// Station page
	StationNotFoundTitle string
	StationNotFound      string
	StationMapLabel      string
	StationPrices        string
	OpeningHours         string

	// Fuels only listed on the station page, when sold
	Gasoline95E10     string
	Gasoline95Premium string
	Gasoline98E10     string
	DieselB           string
	Biodiesel         string
	Bioethanol        string
	LPG               string
	CNG               string
	LNG               string
	Hydrogen          string

	// Footer
	FooterCopyright string
}

// GetTranslations returns translations for the specified language
func GetTranslations(lang string) Translations {
	switch lang {
	case "en", "english":
		return GetEnglishTranslations()
	default:
		return GetSpanishTranslations()
	}
}

// GetLanguageFromQuery extracts language from query parameter, defaults to Spanish
func GetLanguageFromQuery(langParam string) string {
	switch langParam {
	case "en", "english":
		return "en"
	default:
		return "es"
	}
}
