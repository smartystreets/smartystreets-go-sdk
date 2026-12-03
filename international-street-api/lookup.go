package street

import (
	"net/url"
	"strconv"
	"strings"
)

// Lookup contains all input fields defined here:
// https://smartystreets.com/docs/cloud/international-street-api#http-input-fields
type Lookup struct {
	InputID            string
	Country            string
	Geocode            bool
	Language           Language
	Features           []Feature
	Freeform           string
	Address1           string
	Address2           string
	Address3           string
	Address4           string
	Organization       string
	Locality           string
	AdministrativeArea string
	PostalCode         string
	MaxResults         int

	Results []*Candidate
}

/**************************************************************************/

type Language string

const (
	Native = Language("native")
	Latin  = Language("latin")
)

// normalized lets callers supply any letter case (eg. "Latin"); the API accepts
// either, so this is about sending one canonical form.
func (l Language) normalized() Language {
	return Language(strings.ToLower(string(l)))
}

// Feature is a value for the Lookup.Features input field, documented here:
// https://smartystreets.com/docs/cloud/international-street-api#http-input-fields
// Features may require a special plan that allows them to be used.
type Feature string

const (
	FeatureOccupantUse              = Feature("occupant-use")               // Returns the occupant_use metadata field.
	FeatureGeocodeClassification    = Feature("geocode-classification")     // Returns the geocode_classification metadata field; requires Geocode to be true.
	FeatureGeocodePrecisionEnhanced = Feature("geocode-precision-enhanced") // Enables the PostalCode value in geocode_precision (CAN and GBR only).
	FeatureSmartyKey                = Feature("smartykey")                  // Returns the smarty_key metadata field; requires Geocode to be true.
)

// featuresValue renders the requested features as the comma-separated list
// the API expects. Surrounding whitespace is trimmed from each entry and empty
// entries are skipped; no entries yields "" so populate omits the parameter.
func (l *Lookup) featuresValue() string {
	s := make([]string, 0, len(l.Features))
	for _, f := range l.Features {
		if trimmed := strings.TrimSpace(string(f)); trimmed != "" {
			s = append(s, trimmed)
		}
	}
	return strings.Join(s, ",")
}

/**************************************************************************/

func (l *Lookup) populate(query url.Values) {
	populate(query, "input_id", l.InputID)
	populate(query, "country", l.Country)
	populate(query, "geocode", boolString(l.Geocode))
	populate(query, "language", string(l.Language.normalized()))
	populate(query, "features", l.featuresValue())
	populate(query, "freeform", l.Freeform)
	populate(query, "address1", l.Address1)
	populate(query, "address2", l.Address2)
	populate(query, "address3", l.Address3)
	populate(query, "address4", l.Address4)
	populate(query, "organization", l.Organization)
	populate(query, "locality", l.Locality)
	populate(query, "administrative_area", l.AdministrativeArea)
	populate(query, "postal_code", l.PostalCode)
	l.populateMaxResults(query)
}

func (l *Lookup) populateMaxResults(query url.Values) {
	if l.MaxResults > 0 {
		query.Set("max_results", strconv.Itoa(l.MaxResults))
	}
}

func boolString(value bool) string {
	if value {
		return "true"
	}
	return ""
}

func populate(query url.Values, key, value string) {
	if len(value) > 0 {
		query.Set(key, value)
	}
}
