package us_enrichment

import (
	bytesPackage "bytes"
	"encoding/json/v2"
	"net/http"
	"net/url"
	"strings"
)

// Feature is a value for the Lookup.Features input field, documented here:
// https://www.smarty.com/docs/cloud/us-address-enrichment-api#http-request-input-fields
// Features may require a special plan that allows them to be used.
type Feature string

const (
	FeatureFinancial = Feature("financial") // Returns the financial_history attribute; property dataset only.
)

type Lookup struct {
	SmartyKey    string
	BusinessID   string
	BusinessName string
	Include      string
	Exclude      string
	Freeform     string
	Street       string
	City         string
	State        string
	ZIPCode      string
	ETag         string
	ResponseETag string
	Features     []Feature // Features lists the Feature values to request; see the Feature constants.
}

type enrichmentLookup interface {
	getSmartyKey() string
	getDataSet() string
	getDataSubset() string
	getLookup() *Lookup
	getResponse() any
	unmarshalResponse([]byte, http.Header) error
	populate(query url.Values)
}

type universalLookup struct {
	Lookup     *Lookup
	DataSet    string
	DataSubset string
	Response   []byte
}

func (g *universalLookup) getSmartyKey() string  { return g.Lookup.SmartyKey }
func (g *universalLookup) getBusinessID() string { return g.Lookup.BusinessID }
func (g *universalLookup) getDataSet() string    { return g.DataSet }
func (g *universalLookup) getDataSubset() string { return g.DataSubset }
func (g *universalLookup) getLookup() *Lookup    { return g.Lookup }
func (g *universalLookup) getResponse() any      { return g.Response }
func (g *universalLookup) unmarshalResponse(bytes []byte, headers http.Header) error {
	g.Response = bytes
	if headers != nil {
		if etag, found := headers[lookupETagHeader]; found && len(etag) > 0 {

			eTagAttribute := []byte(`"eTag": "` + etag[0] + `",`)
			insertLocation := bytesPackage.IndexByte(bytes, '{') + 1

			if insertLocation > 0 && insertLocation < len(bytes) {
				var modifiedResponse bytesPackage.Buffer
				modifiedResponse.Write(bytes[:insertLocation])
				modifiedResponse.Write(eTagAttribute)
				modifiedResponse.Write(bytes[insertLocation:])
				g.Response = modifiedResponse.Bytes()
			}

		}
	}

	return nil

}
func (g *universalLookup) populate(query url.Values) {
	g.Lookup.populateInclude(query)
	g.Lookup.populateExclude(query)
	g.Lookup.populateFreeform(query)
	g.Lookup.populateStreet(query)
	g.Lookup.populateCity(query)
	g.Lookup.populateState(query)
	g.Lookup.populateZIPCode(query)
	g.Lookup.populateFeatures(query)
	g.Lookup.populateBusinessName(query)
}

////////////////////////////////////////////////////////////////////////////////////////

// propertyLookup serves both the current /property path and the legacy
// /property/principal path; DataSubset selects between them.
type propertyLookup struct {
	Lookup     *Lookup
	DataSubset string
	Response   []*PropertyResponse
}

func (p *propertyLookup) getSmartyKey() string {
	return p.Lookup.SmartyKey
}

func (p *propertyLookup) getDataSet() string {
	return propertyDataSet
}

func (p *propertyLookup) getDataSubset() string {
	return p.DataSubset
}

func (p *propertyLookup) getLookup() *Lookup {
	return p.Lookup
}

func (f *propertyLookup) getResponse() any {
	return f.Response
}

func (p *propertyLookup) unmarshalResponse(bytes []byte, headers http.Header) error {
	var response []*PropertyResponse
	if err := json.Unmarshal(bytes, &response); err != nil {
		return err
	}
	p.Response = response

	if headers != nil {
		if etag, found := headers[lookupETagHeader]; found {
			if len(etag) > 0 && len(p.Response) > 0 {
				p.Response[0].Etag = etag[0]
			}
		}
	}

	return nil
}

func (e *propertyLookup) populate(query url.Values) {
	e.Lookup.populateInclude(query)
	e.Lookup.populateExclude(query)
	e.Lookup.populateFreeform(query)
	e.Lookup.populateStreet(query)
	e.Lookup.populateCity(query)
	e.Lookup.populateState(query)
	e.Lookup.populateZIPCode(query)
	e.Lookup.populateFeatures(query)
	e.Lookup.populateBusinessName(query)
}

////////////////////////////////////////////////////////////////////////////////////////

type geoReferenceLookup struct {
	Lookup        *Lookup
	CensusVersion string
	Response      []*GeoReferenceResponse
}

func (g *geoReferenceLookup) getDataSubset() string {
	return g.CensusVersion
}

func (g *geoReferenceLookup) populate(query url.Values) {
	g.Lookup.populateInclude(query)
	g.Lookup.populateExclude(query)
	g.Lookup.populateFreeform(query)
	g.Lookup.populateStreet(query)
	g.Lookup.populateCity(query)
	g.Lookup.populateState(query)
	g.Lookup.populateZIPCode(query)
	g.Lookup.populateFeatures(query)
	g.Lookup.populateBusinessName(query)
}

func (g *geoReferenceLookup) getSmartyKey() string {
	return g.Lookup.SmartyKey
}

func (g *geoReferenceLookup) getDataSet() string {
	return geoReferenceDataSet
}

func (g *geoReferenceLookup) getLookup() *Lookup {
	return g.Lookup
}

func (g *geoReferenceLookup) getResponse() any {
	return g.Response
}

func (g *geoReferenceLookup) unmarshalResponse(bytes []byte, headers http.Header) error {
	var response []*GeoReferenceResponse
	if err := json.Unmarshal(bytes, &response); err != nil {
		return err
	}
	g.Response = response

	if headers != nil {
		if etag, found := headers[lookupETagHeader]; found {
			if len(etag) > 0 && len(g.Response) > 0 {
				g.Response[0].Etag = etag[0]
			}
		}
	}

	return nil
}

////////////////////////////////////////////////////////////////////////////////////////

type secondaryLookup struct {
	*Lookup
	Response []*SecondaryResponse
}

func (s *secondaryLookup) getSmartyKey() string {
	return s.SmartyKey
}

func (s *secondaryLookup) getDataSet() string {
	return secondaryData
}

func (s *secondaryLookup) getDataSubset() string {
	return emptyDataSubset
}

func (s *secondaryLookup) getLookup() *Lookup {
	return s.Lookup
}

func (s *secondaryLookup) getResponse() any {
	return s.Response
}

func (s *secondaryLookup) unmarshalResponse(bytes []byte, header http.Header) error {
	var response []*SecondaryResponse
	if err := json.Unmarshal(bytes, &response); err != nil {
		return err
	}
	s.Response = response

	if header != nil {
		if etag, found := header[lookupETagHeader]; found {
			if len(etag) > 0 && len(s.Response) > 0 {
				s.Response[0].Etag = etag[0]
			}
		}
	}

	return nil
}

func (s *secondaryLookup) populate(query url.Values) {
	s.Lookup.populateInclude(query)
	s.Lookup.populateExclude(query)
	s.Lookup.populateFreeform(query)
	s.Lookup.populateStreet(query)
	s.Lookup.populateCity(query)
	s.Lookup.populateState(query)
	s.Lookup.populateZIPCode(query)
	s.Lookup.populateFeatures(query)
	s.Lookup.populateBusinessName(query)
}

////////////////////////////////////////////////////////////////////////////////////////

type secondaryCountLookup struct {
	*Lookup
	Response []*SecondaryCountResponse
}

func (s *secondaryCountLookup) getSmartyKey() string {
	return s.SmartyKey
}

func (s *secondaryCountLookup) getDataSet() string {
	return secondaryData
}

func (s *secondaryCountLookup) getDataSubset() string {
	return secondaryDataCount
}

func (s *secondaryCountLookup) getLookup() *Lookup {
	return s.Lookup
}

func (s *secondaryCountLookup) getResponse() any {
	return s.Response
}

func (s *secondaryCountLookup) unmarshalResponse(bytes []byte, header http.Header) error {
	var response []*SecondaryCountResponse
	if err := json.Unmarshal(bytes, &response); err != nil {
		return err
	}
	s.Response = response

	if header != nil {
		if etag, found := header[lookupETagHeader]; found {
			if len(etag) > 0 && len(s.Response) > 0 {
				s.Response[0].Etag = etag[0]
			}
		}
	}

	return nil
}

func (s *secondaryCountLookup) populate(query url.Values) {
	s.Lookup.populateInclude(query)
	s.Lookup.populateExclude(query)
	s.Lookup.populateFreeform(query)
	s.Lookup.populateStreet(query)
	s.Lookup.populateCity(query)
	s.Lookup.populateState(query)
	s.Lookup.populateZIPCode(query)
	s.Lookup.populateFeatures(query)
	s.Lookup.populateBusinessName(query)
}

////////////////////////////////////////////////////////////////////////////////////////

type businessSummaryLookup struct {
	*Lookup
	Response []*BusinessSummaryResponse
}

func (b *businessSummaryLookup) getSmartyKey() string {
	return b.SmartyKey
}

func (b *businessSummaryLookup) getDataSet() string {
	return businessDataSet
}

func (b *businessSummaryLookup) getDataSubset() string {
	return emptyDataSubset
}

func (b *businessSummaryLookup) getBusinessID() string {
	return b.Lookup.BusinessID
}

func (b *businessSummaryLookup) getLookup() *Lookup {
	return b.Lookup
}

func (b *businessSummaryLookup) getResponse() any {
	return b.Response
}

func (b *businessSummaryLookup) unmarshalResponse(bytes []byte, header http.Header) error {
	var response []*BusinessSummaryResponse
	if err := json.Unmarshal(bytes, &response); err != nil {
		return err
	}
	b.Response = response

	if header != nil {
		if etag, found := header[lookupETagHeader]; found {
			if len(etag) > 0 && len(b.Response) > 0 {
				b.Response[0].Etag = etag[0]
			}
		}
	}

	return nil
}

func (b *businessSummaryLookup) populate(query url.Values) {
	b.Lookup.populateInclude(query)
	b.Lookup.populateExclude(query)
	b.Lookup.populateFreeform(query)
	b.Lookup.populateStreet(query)
	b.Lookup.populateCity(query)
	b.Lookup.populateState(query)
	b.Lookup.populateZIPCode(query)
	b.Lookup.populateFeatures(query)
	b.Lookup.populateBusinessName(query)
}

////////////////////////////////////////////////////////////////////////////////////////

type businessDetailLookup struct {
	Lookup   *Lookup
	Response []*BusinessDetailResponse
}

func (b *businessDetailLookup) getSmartyKey() string {
	return b.Lookup.SmartyKey
}

func (b *businessDetailLookup) getDataSet() string {
	return businessDataSet
}

func (b *businessDetailLookup) getDataSubset() string {
	return emptyDataSubset
}

func (b *businessDetailLookup) getBusinessID() string {
	return b.Lookup.BusinessID
}

func (b *businessDetailLookup) getLookup() *Lookup {
	return b.Lookup
}

func (b *businessDetailLookup) getResponse() any {
	return b.Response
}

func (b *businessDetailLookup) unmarshalResponse(bytes []byte, header http.Header) error {
	var response []*BusinessDetailResponse
	if err := json.Unmarshal(bytes, &response); err != nil {
		return err
	}
	b.Response = response

	if header != nil {
		if etag, found := header[lookupETagHeader]; found {
			if len(etag) > 0 && len(b.Response) > 0 {
				b.Response[0].Etag = etag[0]
			}
		}
	}

	return nil
}

func (b *businessDetailLookup) populate(query url.Values) {
	b.Lookup.populateInclude(query)
	b.Lookup.populateExclude(query)
	b.Lookup.populateFreeform(query)
	b.Lookup.populateStreet(query)
	b.Lookup.populateCity(query)
	b.Lookup.populateState(query)
	b.Lookup.populateZIPCode(query)
	b.Lookup.populateFeatures(query)
	b.Lookup.populateBusinessName(query)
}

const (
	principalDataSubset = "principal"
	propertyDataSet     = "property"
	geoReferenceDataSet = "geo-reference"
	secondaryData       = "secondary"
	secondaryDataCount  = "count"
	businessDataSet     = "business"
	emptyDataSubset     = ""
)

func (l Lookup) populateInclude(query url.Values) {
	if len(l.Include) > 0 {
		query.Set("include", l.Include)
	}
}

func (l Lookup) populateExclude(query url.Values) {
	if len(l.Exclude) > 0 {
		query.Set("exclude", l.Exclude)
	}
}

func (l Lookup) populateFreeform(query url.Values) {
	if len(l.Freeform) > 0 {
		query.Set("freeform", l.Freeform)
	}
}

func (l Lookup) populateStreet(query url.Values) {
	if len(l.Street) > 0 {
		query.Set("street", l.Street)
	}
}

func (l Lookup) populateCity(query url.Values) {
	if len(l.City) > 0 {
		query.Set("city", l.City)
	}
}

func (l Lookup) populateState(query url.Values) {
	if len(l.State) > 0 {
		query.Set("state", l.State)
	}
}

func (l Lookup) populateZIPCode(query url.Values) {
	if len(l.ZIPCode) > 0 {
		query.Set("zipcode", l.ZIPCode)
	}
}

// featuresValue renders the requested features as the comma-separated list
// the API expects. Surrounding whitespace is trimmed from each entry and empty
// entries are skipped; no entries yields "" so populateFeatures omits the
// parameter.
func (l Lookup) featuresValue() string {
	s := make([]string, 0, len(l.Features))
	for _, f := range l.Features {
		if trimmed := strings.TrimSpace(string(f)); trimmed != "" {
			s = append(s, trimmed)
		}
	}
	return strings.Join(s, ",")
}

func (l Lookup) populateFeatures(query url.Values) {
	if value := l.featuresValue(); len(value) > 0 {
		query.Set("features", value)
	}
}

func (l Lookup) populateBusinessName(query url.Values) {
	if len(l.BusinessName) > 0 {
		query.Set("business_name", l.BusinessName)
	}
}
