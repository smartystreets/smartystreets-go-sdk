package us_enrichment

import (
	"context"
	"encoding/json/v2"
	"errors"
	"net/http"
	"testing"

	"github.com/smarty/assertions/should"
	"github.com/smarty/gunit"
	"github.com/smartystreets/smartystreets-go-sdk/v2"
)

type testContextKey string

func TestClientFixture(t *testing.T) {
	gunit.Run(new(ClientFixture), t)
}

type ClientFixture struct {
	*gunit.Fixture

	sender *FakeSender
	client *Client

	input enrichmentLookup
}

func (f *ClientFixture) Setup() {
	f.sender = &FakeSender{}
	f.client = NewClient(f.sender)
	f.input = new(propertyLookup)
}

func (f *ClientFixture) TestLookupSerializedAndSentWithContext__ResponseSuggestionsIncorporatedIntoLookup() {
	smartyKey := "123"
	f.sender.response = validPrincipalResponse
	f.input = &propertyLookup{Lookup: &Lookup{SmartyKey: smartyKey}, DataSubset: principalDataSubset}

	ctx := context.WithValue(f.T().Context(), testContextKey("key"), "value")
	err := f.client.sendLookupWithContext(ctx, f.input)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.Method, should.Equal, "GET")
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/"+smartyKey+"/"+f.input.getDataSet()+"/"+f.input.getDataSubset())
	f.So(f.sender.request.Context(), should.Resemble, ctx)

	response := f.input.(*propertyLookup).Response

	f.So(response, should.Resemble, []*PropertyResponse{
		{
			SmartyKey:      "123",
			DataSetName:    "property",
			DataSubsetName: "principal",
			Attributes: PropertyAttributes{
				FirstFloorSqft:        "1st_Floor_Sqft",
				LenderName2:           "Lender_Name_2",
				LenderSellerCarryBack: "Lender_Seller_Carry_Back",
				YearBuilt:             "Year_Built",
				Zoning:                "Zoning",
			},
			Etag: "ABCDEFG",
		},
	})
}

func (f *ClientFixture) TestNilLookupNOP() {
	err := f.client.sendLookup(nil)
	f.So(err, should.BeNil)
	f.So(f.sender.request, should.BeNil)
}

func (f *ClientFixture) TestEmptyLookup_NOP() {
	err := f.client.sendLookup(new(propertyLookup))
	f.So(err, should.BeNil)
	f.So(f.sender.request, should.BeNil)
}

func (f *ClientFixture) TestSenderErrorPreventsDeserialization() {
	f.sender.err = errors.New("gophers")
	f.sender.response = validPrincipalResponse // would be deserialized if not for the err (above)
	f.input = &propertyLookup{Lookup: &Lookup{SmartyKey: "12345"}}

	err := f.client.sendLookup(f.input)

	f.So(err, should.NotBeNil)
	f.So(f.input.(*propertyLookup).Response, should.BeNil)
}

func (f *ClientFixture) TestDeserializationErrorPreventsDeserialization() {
	f.sender.response = `I can't haz JSON`
	f.input = &propertyLookup{Lookup: &Lookup{SmartyKey: "12345"}}

	err := f.client.sendLookup(f.input)

	f.So(err, should.NotBeNil)
	f.So(f.input.(*propertyLookup).Response, should.BeEmpty)
}

func (f *ClientFixture) TestUniversalLookupUnmarshallingWithEtag() {
	lookup := universalLookup{
		Response: []byte(validPrincipalResponse),
	}
	httpHeaders := http.Header{"Etag": []string{"ABCDEFG"}}

	_ = lookup.unmarshalResponse(lookup.Response, httpHeaders)

	f.So(lookup.Response, should.Equal, []byte(`[{"eTag": "ABCDEFG","smarty_key":"123","data_set_name":"property","data_subset_name":"principal","attributes":{"1st_floor_sqft":"1st_Floor_Sqft","lender_name_2":"Lender_Name_2","lender_seller_carry_back":"Lender_Seller_Carry_Back","year_built":"Year_Built","zoning":"Zoning"}}]`))
}

func (f *ClientFixture) TestUniversalLookupUnmarshallingWithNoEtag() {
	lookup := universalLookup{
		Response: []byte(validPrincipalResponse),
	}

	httpHeaders := http.Header{"NotAnEtag": []string{"ABC"}}

	_ = lookup.unmarshalResponse(lookup.Response, httpHeaders)

	f.So(lookup.Response, should.Equal, []byte(validPrincipalResponse))
}

func (f *ClientFixture) TestNilContextReturnsErrorWithoutSending() {
	lookup := &Lookup{SmartyKey: "123"}

	var ctx context.Context
	response, err := f.client.SendUniversalLookupWithContext(ctx, lookup, "property", "principal")

	f.So(err, should.NotBeNil)
	f.So(response, should.BeNil)
	f.So(f.sender.callCount, should.Equal, 0)
	f.So(f.sender.request, should.BeNil)
}

func (f *ClientFixture) TestGeoReference() {
	smartyKey := "123"
	f.sender.response = validGeoReferenceResponse
	f.input = &geoReferenceLookup{Lookup: &Lookup{SmartyKey: smartyKey}}

	ctx := context.WithValue(f.T().Context(), testContextKey("key"), "value")
	err := f.client.sendLookupWithContext(ctx, f.input)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.Method, should.Equal, "GET")
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/"+smartyKey+"/"+f.input.getDataSet())
	f.So(f.sender.request.Context(), should.Resemble, ctx)

	response := f.input.(*geoReferenceLookup).Response
	var geoRefResponse []*GeoReferenceResponse
	err = json.Unmarshal([]byte(validGeoReferenceResponse), &geoRefResponse)
	geoRefResponse[0].Etag = "ABCDEFG"
	f.So(err, should.BeNil)
	f.So(response, should.Resemble, geoRefResponse)
}

func (f *ClientFixture) TestSecondaryLookup() {
	smartyKey := "123"
	f.sender.response = validSecondaryResponse
	f.input = &secondaryLookup{Lookup: &Lookup{SmartyKey: smartyKey}}

	ctx := context.WithValue(f.T().Context(), testContextKey("key"), "value")
	err := f.client.sendLookupWithContext(ctx, f.input)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.Method, should.Equal, "GET")
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/"+smartyKey+"/"+f.input.getDataSet())
	f.So(f.sender.request.Context(), should.Resemble, ctx)

	response := f.input.(*secondaryLookup).Response
	var secondaryResponse []*SecondaryResponse
	err = json.Unmarshal([]byte(validSecondaryResponse), &secondaryResponse)
	secondaryResponse[0].Etag = "ABCDEFG"
	f.So(err, should.BeNil)
	f.So(response, should.Resemble, secondaryResponse)
}

func (f *ClientFixture) TestSecondaryCount() {
	smartyKey := "123"
	f.sender.response = validSecondaryCountResponse
	f.input = &secondaryCountLookup{Lookup: &Lookup{SmartyKey: smartyKey}}

	ctx := context.WithValue(f.T().Context(), testContextKey("key"), "value")
	err := f.client.sendLookupWithContext(ctx, f.input)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.Method, should.Equal, "GET")
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/"+smartyKey+"/"+f.input.getDataSet()+"/"+f.input.getDataSubset())
	f.So(f.sender.request.Context(), should.Resemble, ctx)

	response := f.input.(*secondaryCountLookup).Response
	secondaryCountResponse := []*SecondaryCountResponse{
		{
			SmartyKey: smartyKey,
			MatchedAddress: MatchedAddress{
				Street:  "355 E 100 N",
				City:    "Provo",
				State:   "UT",
				ZIPCode: "84606-3268",
			},
			Count: 3,
			RootAddress: RootAddress{
				SecondaryCount: 3,
				SmartyKey:      smartyKey,
				PrimaryNumber:  "355",
				CityName:       "Provo",
			},
			Etag: "ABCDEFG",
		},
	}
	f.So(response, should.Resemble, secondaryCountResponse)
}

// Tests for public API methods

func (f *ClientFixture) TestSendProperty() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{SmartyKey: "123"}

	response, err := f.client.SendProperty(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/property")
	f.So(response, should.NotBeEmpty)
	f.So(response[0].SmartyKey, should.Equal, "123")
}

func (f *ClientFixture) TestSendPropertyWithContextAndAuth() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{SmartyKey: "123"}
	ctx := context.WithValue(f.T().Context(), testContextKey("key"), "value")

	response, err := f.client.SendPropertyWithContextAndAuth(ctx, lookup, sdk.NewBasicAuthCredential("myAuthID", "myAuthToken"))

	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/property")
	f.So(f.sender.request.Context(), should.Equal, ctx)
	f.So(f.sender.capturedAuthID, should.Equal, "myAuthID")
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestSendPropertyAddressSearch() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{Freeform: "171 W University Pkwy, Orem, UT 84058"}

	_, err := f.client.SendProperty(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/search/property")
}

func (f *ClientFixture) TestSendPropertyPrincipal() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{SmartyKey: "123"}

	response, err := f.client.SendPropertyPrincipal(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/property/principal")
	f.So(response, should.NotBeEmpty)
	f.So(response[0].SmartyKey, should.Equal, "123")
}

func (f *ClientFixture) TestSendPropertyPrincipalWithContextAndAuth() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{SmartyKey: "123"}
	ctx := context.WithValue(f.T().Context(), testContextKey("key"), "value")

	response, err := f.client.SendPropertyPrincipalWithContextAndAuth(ctx, lookup, sdk.NewBasicAuthCredential("myAuthID", "myAuthToken"))

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.Context(), should.Equal, ctx)
	f.So(f.sender.hasBasicAuth, should.BeTrue)
	f.So(f.sender.capturedAuthID, should.Equal, "myAuthID")
	f.So(f.sender.capturedAuthToken, should.Equal, "myAuthToken")
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestSendGeoReferencePublicMethod() {
	f.sender.response = validGeoReferenceResponse
	lookup := &Lookup{SmartyKey: "123"}

	response, err := f.client.SendGeoReference(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/geo-reference")
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestSendGeoReferenceWithContextAndAuth() {
	f.sender.response = validGeoReferenceResponse
	lookup := &Lookup{SmartyKey: "123"}
	ctx := context.WithValue(f.T().Context(), testContextKey("key"), "value")

	response, err := f.client.SendGeoReferenceWithContextAndAuth(ctx, lookup, sdk.NewBasicAuthCredential("authID", "authToken"))

	f.So(err, should.BeNil)
	f.So(f.sender.request.Context(), should.Equal, ctx)
	f.So(f.sender.hasBasicAuth, should.BeTrue)
	f.So(f.sender.capturedAuthID, should.Equal, "authID")
	f.So(f.sender.capturedAuthToken, should.Equal, "authToken")
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestSendGeoReferenceWithVersion() {
	f.sender.response = validGeoReferenceResponse
	lookup := &Lookup{SmartyKey: "123"}

	response, err := f.client.SendGeoReferenceWithVersion(lookup, "census-2020")

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/geo-reference/census-2020")
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestSendGeoReferenceWithVersionContextAndAuth() {
	f.sender.response = validGeoReferenceResponse
	lookup := &Lookup{SmartyKey: "123"}
	ctx := context.WithValue(f.T().Context(), testContextKey("key"), "value")

	response, err := f.client.SendGeoReferenceWithVersionContextAndAuth(ctx, lookup, "census-2010", sdk.NewBasicAuthCredential("authID", "authToken"))

	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/geo-reference/census-2010")
	f.So(f.sender.request.Context(), should.Equal, ctx)
	f.So(f.sender.hasBasicAuth, should.BeTrue)
	f.So(f.sender.capturedAuthID, should.Equal, "authID")
	f.So(f.sender.capturedAuthToken, should.Equal, "authToken")
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestSendSecondaryPublicMethod() {
	f.sender.response = validSecondaryResponse
	lookup := &Lookup{SmartyKey: "123"}

	response, err := f.client.SendSecondary(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/secondary")
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestSendSecondaryWithContextAndAuth() {
	f.sender.response = validSecondaryResponse
	lookup := &Lookup{SmartyKey: "123"}
	ctx := context.WithValue(f.T().Context(), testContextKey("key"), "value")

	response, err := f.client.SendSecondaryWithContextAndAuth(ctx, lookup, sdk.NewBasicAuthCredential("authID", "authToken"))

	f.So(err, should.BeNil)
	f.So(f.sender.request.Context(), should.Equal, ctx)
	f.So(f.sender.hasBasicAuth, should.BeTrue)
	f.So(f.sender.capturedAuthID, should.Equal, "authID")
	f.So(f.sender.capturedAuthToken, should.Equal, "authToken")
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestSendSecondaryCountPublicMethod() {
	f.sender.response = validSecondaryCountResponse
	lookup := &Lookup{SmartyKey: "123"}

	response, err := f.client.SendSecondaryCount(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/secondary/count")
	f.So(response, should.NotBeEmpty)
	f.So(response[0].Count, should.Equal, 3)
}

func (f *ClientFixture) TestSendSecondaryCountWithContextAndAuth() {
	f.sender.response = validSecondaryCountResponse
	lookup := &Lookup{SmartyKey: "123"}
	ctx := context.WithValue(f.T().Context(), testContextKey("key"), "value")

	response, err := f.client.SendSecondaryCountWithContextAndAuth(ctx, lookup, sdk.NewBasicAuthCredential("authID", "authToken"))

	f.So(err, should.BeNil)
	f.So(f.sender.request.Context(), should.Equal, ctx)
	f.So(f.sender.hasBasicAuth, should.BeTrue)
	f.So(f.sender.capturedAuthID, should.Equal, "authID")
	f.So(f.sender.capturedAuthToken, should.Equal, "authToken")
	f.So(response, should.NotBeEmpty)
}

// Tests for Universal Lookup methods

func (f *ClientFixture) TestSendUniversalLookup() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{SmartyKey: "123"}

	response, err := f.client.SendUniversalLookup(lookup, "property", "principal")

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/property/principal")
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestSendUniversalLookupWithContext() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{SmartyKey: "123"}
	ctx := context.WithValue(f.T().Context(), testContextKey("key"), "value")

	response, err := f.client.SendUniversalLookupWithContext(ctx, lookup, "property", "principal")

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/property/principal")
	f.So(f.sender.request.Context(), should.Equal, ctx)
	f.So(f.sender.hasBasicAuth, should.BeFalse)
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestSendUniversalLookupWithContextAndAuth() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{SmartyKey: "123"}
	ctx := context.WithValue(f.T().Context(), testContextKey("key"), "value")

	response, err := f.client.SendUniversalLookupWithContextAndAuth(ctx, lookup, "property", "principal", sdk.NewBasicAuthCredential("authID", "authToken"))

	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/property/principal")
	f.So(f.sender.request.Context(), should.Equal, ctx)
	f.So(f.sender.hasBasicAuth, should.BeTrue)
	f.So(f.sender.capturedAuthID, should.Equal, "authID")
	f.So(f.sender.capturedAuthToken, should.Equal, "authToken")
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestSendUniversalLookupWithoutDataSubset() {
	f.sender.response = validGeoReferenceResponse
	lookup := &Lookup{SmartyKey: "123"}

	response, err := f.client.SendUniversalLookup(lookup, "geo-reference", "")

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/geo-reference")
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestSendUniversalLookupWithBusinessID() {
	f.sender.response = validBusinessDetailResponse
	lookup := &Lookup{BusinessID: "GEYTCMZSGU2TCMBZHE3DIOI"}

	response, err := f.client.SendUniversalLookup(lookup, "business", "")

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/business/GEYTCMZSGU2TCMBZHE3DIOI")
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestSendUniversalLookupBusinessIDIgnoredForNonBusinessDataset() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{SmartyKey: "123", BusinessID: "GEYTCMZSGU2TCMBZHE3DIOI"}

	response, err := f.client.SendUniversalLookup(lookup, "property", "principal")

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/property/principal")
	f.So(response, should.NotBeEmpty)
}

// Tests for address search (freeform lookup without SmartyKey)

func (f *ClientFixture) TestAddressSearchWithFreeform() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{Freeform: "123 Main St, Denver CO"}

	_, err := f.client.SendPropertyPrincipal(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/search/property/principal")
	f.So(f.sender.request.URL.Query().Get("freeform"), should.Equal, "123 Main St, Denver CO")
}

func (f *ClientFixture) TestAddressSearchWithComponents() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{
		Street:  "123 Main St",
		City:    "Denver",
		State:   "CO",
		ZIPCode: "80202",
	}

	_, err := f.client.SendPropertyPrincipal(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/search/property/principal")
	f.So(f.sender.request.URL.Query().Get("street"), should.Equal, "123 Main St")
	f.So(f.sender.request.URL.Query().Get("city"), should.Equal, "Denver")
	f.So(f.sender.request.URL.Query().Get("state"), should.Equal, "CO")
	f.So(f.sender.request.URL.Query().Get("zipcode"), should.Equal, "80202")
}

// Tests for query parameters (include, exclude, features)

func (f *ClientFixture) TestLookupWithIncludeExcludeFeatures() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{
		SmartyKey: "123",
		Include:   "field1,field2",
		Exclude:   "field3",
		Features:  []Feature{FeatureFinancial},
	}

	_, err := f.client.SendPropertyPrincipal(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Query().Get("include"), should.Equal, "field1,field2")
	f.So(f.sender.request.URL.Query().Get("exclude"), should.Equal, "field3")
	f.So(f.sender.request.URL.Query().Get("features"), should.Equal, "financial")
}

func (f *ClientFixture) TestLookupWithMultipleFeatures() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{
		SmartyKey: "123",
		Features:  []Feature{FeatureFinancial, "other"},
	}

	_, err := f.client.SendPropertyPrincipal(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Query().Get("features"), should.Equal, "financial,other")
}

func (f *ClientFixture) TestLookupFeaturesSkipEmptyEntries() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{
		SmartyKey: "123",
		Features:  []Feature{"", FeatureFinancial, ""},
	}

	_, err := f.client.SendPropertyPrincipal(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Query().Get("features"), should.Equal, "financial")
}

func (f *ClientFixture) TestLookupFeaturesOmittedWhenEmpty() {
	f.sender.response = validPrincipalResponse

	_, err := f.client.SendPropertyPrincipal(&Lookup{SmartyKey: "123"})
	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Query().Has("features"), should.BeFalse)

	_, err = f.client.SendPropertyPrincipal(&Lookup{SmartyKey: "123", Features: []Feature{"", "  "}})
	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Query().Has("features"), should.BeFalse)
}

func (f *ClientFixture) TestLookupFeaturesTrimWhitespace() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{
		SmartyKey: "123",
		Features:  []Feature{" financial ", "\tother"},
	}

	_, err := f.client.SendPropertyPrincipal(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Query().Get("features"), should.Equal, "financial,other")
}

func (f *ClientFixture) TestLookupWithBusinessName() {
	f.sender.response = validBusinessSummaryResponse
	lookup := &Lookup{
		SmartyKey:    "123",
		BusinessName: "Style Studio",
	}

	_, err := f.client.SendBusinessSummary(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Query().Get("business_name"), should.Equal, "Style Studio")
}

func (f *ClientFixture) TestLookupWithETag() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{
		SmartyKey: "123",
		ETag:      "my-etag-value",
	}

	_, err := f.client.SendPropertyPrincipal(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request.Header.Get("Etag"), should.Equal, "my-etag-value")
}

// Tests for IsHTTPErrorCode

func (f *ClientFixture) TestIsHTTPErrorCode_MatchingCode() {
	err := sdk.NewHTTPStatusError(404, []byte("not found"))

	result := f.client.IsHTTPErrorCode(err, 404)

	f.So(result, should.BeTrue)
}

func (f *ClientFixture) TestIsHTTPErrorCode_NonMatchingCode() {
	err := sdk.NewHTTPStatusError(500, []byte("internal error"))

	result := f.client.IsHTTPErrorCode(err, 404)

	f.So(result, should.BeFalse)
}

func (f *ClientFixture) TestIsHTTPErrorCode_NonHTTPError() {
	err := errors.New("some other error")

	result := f.client.IsHTTPErrorCode(err, 404)

	f.So(result, should.BeFalse)
}

func (f *ClientFixture) TestIsHTTPErrorCode_NilError() {
	result := f.client.IsHTTPErrorCode(nil, 404)

	f.So(result, should.BeFalse)
}

// Tests for per-request auth with empty credentials (should not set auth)

func (f *ClientFixture) TestPerRequestAuthNilCredentialNotSet() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{SmartyKey: "123"}
	ctx := f.T().Context()

	f.client.SendPropertyPrincipalWithContextAndAuth(ctx, lookup, nil)

	f.So(f.sender.hasBasicAuth, should.BeFalse)
}

func (f *ClientFixture) TestPerRequestAuthWithSecretKeyCredential() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{SmartyKey: "123"}
	ctx := f.T().Context()

	f.client.SendPropertyPrincipalWithContextAndAuth(ctx, lookup, sdk.NewSecretKeyCredential("myAuthID", "myAuthToken"))

	f.So(f.sender.hasBasicAuth, should.BeFalse)
	f.So(f.sender.request.URL.Query().Get("auth-id"), should.Equal, "myAuthID")
	f.So(f.sender.request.URL.Query().Get("auth-token"), should.Equal, "myAuthToken")
}

// Tests for deprecated methods

func (f *ClientFixture) TestDeprecatedSendPropertyPrincipalLookup() {
	f.sender.response = validPrincipalResponse

	response, err := f.client.SendPropertyPrincipalLookup("123")

	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/property/principal")
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestDeprecatedSendSecondaryLookup() {
	f.sender.response = validSecondaryResponse
	lookup := &Lookup{SmartyKey: "123"}

	response, err := f.client.SendSecondaryLookup(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/secondary")
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestDeprecatedSendSecondaryCountLookup() {
	f.sender.response = validSecondaryCountResponse
	lookup := &Lookup{SmartyKey: "123"}

	response, err := f.client.SendSecondaryCountLookup(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/secondary/count")
	f.So(response, should.NotBeEmpty)
}

// Tests for Business Summary

func (f *ClientFixture) TestBusinessSummaryLookup() {
	smartyKey := "123"
	f.sender.response = validBusinessSummaryResponse
	f.input = &businessSummaryLookup{Lookup: &Lookup{SmartyKey: smartyKey}}

	ctx := context.WithValue(f.T().Context(), testContextKey("key"), "value")
	err := f.client.sendLookupWithContext(ctx, f.input)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.Method, should.Equal, "GET")
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/"+smartyKey+"/business")
	f.So(f.sender.request.Context(), should.Resemble, ctx)

	response := f.input.(*businessSummaryLookup).Response
	var summaryResponse []*BusinessSummaryResponse
	err = json.Unmarshal([]byte(validBusinessSummaryResponse), &summaryResponse)
	summaryResponse[0].Etag = "ABCDEFG"
	f.So(err, should.BeNil)
	f.So(response, should.Resemble, summaryResponse)
}

func (f *ClientFixture) TestSendBusinessSummaryPublicMethod() {
	f.sender.response = validBusinessSummaryResponse
	lookup := &Lookup{SmartyKey: "123"}

	response, err := f.client.SendBusinessSummary(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/123/business")
	f.So(response, should.NotBeEmpty)
	f.So(response[0].SmartyKey, should.Equal, "1962995076")
	f.So(len(response[0].Businesses), should.Equal, 3)
	f.So(response[0].Businesses[0].BusinessID, should.Equal, "GEYTCMZSGU2TCMBZHE3DIOI")
}

func (f *ClientFixture) TestSendBusinessSummaryWithContextAndAuth() {
	f.sender.response = validBusinessSummaryResponse
	lookup := &Lookup{SmartyKey: "123"}
	ctx := context.WithValue(f.T().Context(), testContextKey("key"), "value")

	response, err := f.client.SendBusinessSummaryWithContextAndAuth(ctx, lookup, sdk.NewBasicAuthCredential("authID", "authToken"))

	f.So(err, should.BeNil)
	f.So(f.sender.request.Context(), should.Equal, ctx)
	f.So(f.sender.hasBasicAuth, should.BeTrue)
	f.So(f.sender.capturedAuthID, should.Equal, "authID")
	f.So(f.sender.capturedAuthToken, should.Equal, "authToken")
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestBusinessSummaryAddressSearch() {
	f.sender.response = validBusinessSummaryResponse
	lookup := &Lookup{Freeform: "123 Main St, Denver CO"}

	_, err := f.client.SendBusinessSummary(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/search/business")
	f.So(f.sender.request.URL.Query().Get("freeform"), should.Equal, "123 Main St, Denver CO")
}

func (f *ClientFixture) TestBusinessSummaryWithBusinessID() {
	f.sender.response = validBusinessSummaryResponse
	lookup := &Lookup{BusinessID: "GEYTCMZSGU2TCMBZHE3DIOI"}

	response, err := f.client.SendBusinessSummary(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/business/GEYTCMZSGU2TCMBZHE3DIOI")
	f.So(response, should.NotBeEmpty)
}

// Tests for Business Detail

func (f *ClientFixture) TestBusinessDetailLookup() {
	businessID := "GEYTCMZSGU2TCMBZHE3DIOI"
	f.sender.response = validBusinessDetailResponse
	f.input = &businessDetailLookup{Lookup: &Lookup{SmartyKey: "123", BusinessID: businessID}}

	ctx := context.WithValue(f.T().Context(), testContextKey("key"), "value")
	err := f.client.sendLookupWithContext(ctx, f.input)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.Method, should.Equal, "GET")
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/business/"+businessID)
	f.So(f.sender.request.Context(), should.Resemble, ctx)

	response := f.input.(*businessDetailLookup).Response
	var detailResponse []*BusinessDetailResponse
	err = json.Unmarshal([]byte(validBusinessDetailResponse), &detailResponse)
	detailResponse[0].Etag = "ABCDEFG"
	f.So(err, should.BeNil)
	f.So(response, should.Resemble, detailResponse)
}

func (f *ClientFixture) TestSendBusinessDetailPublicMethod() {
	f.sender.response = validBusinessDetailResponse
	lookup := &Lookup{SmartyKey: "123", BusinessID: "GEYTCMZSGU2TCMBZHE3DIOI"}

	response, err := f.client.SendBusinessDetail(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/business/GEYTCMZSGU2TCMBZHE3DIOI")
	f.So(response, should.NotBeEmpty)
	f.So(response[0].SmartyKey, should.Equal, "7")
	f.So(response[0].BusinessID, should.Equal, "7")
	f.So(response[0].Attributes.CompanyName, should.Equal, "data")
}

func (f *ClientFixture) TestSendBusinessDetailWithContextAndAuth() {
	f.sender.response = validBusinessDetailResponse
	lookup := &Lookup{SmartyKey: "123", BusinessID: "GEYTCMZSGU2TCMBZHE3DIOI"}
	ctx := context.WithValue(f.T().Context(), testContextKey("key"), "value")

	response, err := f.client.SendBusinessDetailWithContextAndAuth(ctx, lookup, sdk.NewBasicAuthCredential("authID", "authToken"))

	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/business/GEYTCMZSGU2TCMBZHE3DIOI")
	f.So(f.sender.request.Context(), should.Equal, ctx)
	f.So(f.sender.hasBasicAuth, should.BeTrue)
	f.So(f.sender.capturedAuthID, should.Equal, "authID")
	f.So(f.sender.capturedAuthToken, should.Equal, "authToken")
	f.So(response, should.NotBeEmpty)
}

func (f *ClientFixture) TestBusinessDetailAddressSearch() {
	f.sender.response = validBusinessDetailResponse
	lookup := &Lookup{Freeform: "123 Main St, Denver CO", BusinessID: "GEYTCMZSGU2TCMBZHE3DIOI"}

	_, err := f.client.SendBusinessDetail(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request, should.NotBeNil)
	f.So(f.sender.request.URL.Path, should.Equal, "/lookup/business/GEYTCMZSGU2TCMBZHE3DIOI")
	f.So(f.sender.request.URL.Query().Get("freeform"), should.Equal, "123 Main St, Denver CO")
}

func (f *ClientFixture) TestBusinessSummaryWithIncludeExclude() {
	f.sender.response = validBusinessSummaryResponse
	lookup := &Lookup{
		SmartyKey: "123",
		Include:   "field1,field2",
		Exclude:   "field3",
	}

	_, err := f.client.SendBusinessSummary(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Query().Get("include"), should.Equal, "field1,field2")
	f.So(f.sender.request.URL.Query().Get("exclude"), should.Equal, "field3")
}

func (f *ClientFixture) TestBusinessDetailWithIncludeExclude() {
	f.sender.response = validBusinessDetailResponse
	lookup := &Lookup{
		BusinessID: "GEYTCMZSGU2TCMBZHE3DIOI",
		Include:    "field1,field2",
		Exclude:    "field3",
	}

	_, err := f.client.SendBusinessDetail(lookup)

	f.So(err, should.BeNil)
	f.So(f.sender.request.URL.Query().Get("include"), should.Equal, "field1,field2")
	f.So(f.sender.request.URL.Query().Get("exclude"), should.Equal, "field3")
}

var validPrincipalResponse = `[{"smarty_key":"123","data_set_name":"property","data_subset_name":"principal","attributes":{"1st_floor_sqft":"1st_Floor_Sqft","lender_name_2":"Lender_Name_2","lender_seller_carry_back":"Lender_Seller_Carry_Back","year_built":"Year_Built","zoning":"Zoning"}}]`
var validGeoReferenceResponse = `[{"smarty_key":"123","data_set_name":"geo-reference","data_set_version":"census-2020","attributes":{"census_block":{"accuracy":"block","geoid":"180759630002012"},"census_county_division":{"accuracy":"exact","code":"1807581764","name":"Wayne"},"census_tract":{"code":"9630.00"},"place":{"accuracy":"exact","code":"1861236","name":"Portland","type":"incorporated"}}}]`
var validSecondaryResponse = `[{"smarty_key":"123","root_address":{"secondary_count":10,"smarty_key":"123","primary_number":"3105","street_name":"National Park Service","street_suffix":"Rd","city_name":"Juneau","state_abbreviation":"AK","zipcode":"99801","plus4_code":"8437"},"aliases":[{"smarty_key":"1882749021","primary_number":"3105","street_name":"National Park","street_suffix":"Rd","city_name":"Juneau","state_abbreviation":"AK","zipcode":"99801","plus4_code":"8437"}],"secondaries":[{"smarty_key":"1785903890","secondary_designator":"Apt","secondary_number":"A5","plus4_code":"8437"},{"smarty_key":"696702050","secondary_designator":"Apt","secondary_number":"B1","plus4_code":"8441"}]}]`
var validSecondaryCountResponse = `[{"smarty_key":"123","matched_address":{"street":"355 E 100 N","city":"Provo","state":"UT","zipcode":"84606-3268"},"count":3,"root_address":{"secondary_count":3,"smarty_key":"123","primary_number":"355","city_name":"Provo"}}]`
var validBusinessSummaryResponse = `[{"smarty_key":"1962995076","data_set_name":"business","businesses":[{"company_name":"Style Studio","business_id":"GEYTCMZSGU2TCMBZHE3DIOI"},{"company_name":"EstheticallyBree","business_id":"GEYTCNBQGAZTQMRYGMYDMMQ"},{"company_name":"Kat Slack Beauty Llc","business_id":"GEYTCNBQGA2DKMJVG43DOOA"}]}]`
var validBusinessDetailResponse = `[{"smarty_key":"7","data_set_name":"business","business_id":"7","attributes":{"company_name":"data","business_status":"data","year_established":"data"}}]`

func (f *ClientFixture) TestSendPropertyPrincipalWithContextAndAuth_SignErrorPropagated() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{SmartyKey: "123"}

	_, err := f.client.SendPropertyPrincipalWithContextAndAuth(f.T().Context(), lookup, &sdk.FakeCredential{Err: errors.New("sign failed")})

	f.So(err, should.NotBeNil)
	f.So(err.Error(), should.Equal, "sign failed")
	f.So(f.sender.request, should.BeNil)
}

/**************************************************************************/

func (f *ClientFixture) TestLookup304RefreshesResponseEtagWithUntouchedResults() {
	f.sender.statusCode = 304
	priorResponse := []*PropertyResponse{{SmartyKey: "prior"}}
	f.input = &propertyLookup{Lookup: &Lookup{SmartyKey: "123", ETag: "old-tag"}, Response: priorResponse}

	err := f.client.sendLookupWithContext(f.T().Context(), f.input)

	f.So(err, should.BeNil)
	f.So(f.input.getLookup().ETag, should.Equal, "old-tag")
	f.So(f.input.getLookup().ResponseETag, should.Equal, "ABCDEFG")
	f.So(f.input.(*propertyLookup).Response, should.Resemble, priorResponse)
}

func (f *ClientFixture) TestNon304StatusErrorStillPropagates() {
	f.sender.err = sdk.NewHTTPStatusError(401, nil)
	f.input = &propertyLookup{Lookup: &Lookup{SmartyKey: "123"}}

	err := f.client.sendLookupWithContext(f.T().Context(), f.input)

	f.So(err, should.Equal, f.sender.err)
}

func (f *ClientFixture) TestSuccessSetsResponseEtagNotInputEtag() {
	f.sender.response = validPrincipalResponse
	lookup := &Lookup{SmartyKey: "123", ETag: "old-tag"}
	f.input = &propertyLookup{Lookup: lookup}

	err := f.client.sendLookupWithContext(f.T().Context(), f.input)

	f.So(err, should.BeNil)
	f.So(lookup.ETag, should.Equal, "old-tag")
	f.So(lookup.ResponseETag, should.Equal, "ABCDEFG")
	f.So(f.input.(*propertyLookup).Response[0].Etag, should.Equal, "ABCDEFG")
}

type FakeSender struct {
	callCount int
	request   *http.Request

	response   string
	statusCode int
	err        error

	capturedAuthID    string
	capturedAuthToken string
	hasBasicAuth      bool
}

func (f *FakeSender) Send(request *http.Request) ([]byte, error) {
	f.callCount++
	f.request = request
	f.request.Response = &http.Response{StatusCode: f.statusCode, Header: http.Header{"Etag": []string{"ABCDEFG"}}}
	f.capturedAuthID, f.capturedAuthToken, f.hasBasicAuth = request.BasicAuth()
	return []byte(f.response), f.err
}

func (f *FakeSender) Reset() {
	f.callCount = 0
	f.request = nil
	f.response = ""
	f.err = nil
	f.capturedAuthID = ""
	f.capturedAuthToken = ""
	f.hasBasicAuth = false
}

func (f *ClientFixture) TestResponseFieldsMapToAPINames() {
	matched := `"matched_address":{"street":"171 W University Pkwy","city":"Orem","state":"UT","zipcode":"84058-7316"}`
	expectedMatched := MatchedAddress{Street: "171 W University Pkwy", City: "Orem", State: "UT", ZIPCode: "84058-7316"}

	var summary []BusinessSummaryResponse
	f.So(json.Unmarshal([]byte(`[{`+matched+`}]`), &summary), should.BeNil)
	f.So(summary[0].MatchedAddress, should.Equal, expectedMatched)

	var secondary []SecondaryResponse
	f.So(json.Unmarshal([]byte(`[{`+matched+`}]`), &secondary), should.BeNil)
	f.So(secondary[0].MatchedAddress, should.Equal, expectedMatched)

	var detail []BusinessDetailResponse
	f.So(json.Unmarshal([]byte(`[{"attributes":{"number_of_pcs_range":"10 to 24","number_of_pcs_total":"11"}}]`), &detail), should.BeNil)
	f.So(detail[0].Attributes.NumOfPcsRange, should.Equal, "10 to 24")
	f.So(detail[0].Attributes.NumOfPcsTotal, should.Equal, "11")
}
