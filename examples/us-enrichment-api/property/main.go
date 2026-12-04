package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"log"
	"os"

	us_enrichment "github.com/smartystreets/smartystreets-go-sdk/v2/us-enrichment-api"
	"github.com/smartystreets/smartystreets-go-sdk/v2/wireup"
)

func main() {
	log.SetFlags(log.Ltime | log.Llongfile)

	client := wireup.BuildUSEnrichmentAPIClient(
		//wireup.WebsiteKeyCredential(os.Getenv("SMARTY_AUTH_WEB"), os.Getenv("SMARTY_AUTH_REFERER")),
		wireup.BasicAuthCredential(os.Getenv("SMARTY_AUTH_ID"), os.Getenv("SMARTY_AUTH_TOKEN")),
	)

	// Documentation for input fields can be found at:
	// https://www.smarty.com/docs/cloud/us-address-enrichment-api#http-request-input-fields

	smartyKey := "87844267"

	lookup := us_enrichment.Lookup{
		SmartyKey: smartyKey, //smartyKey,
		Include:   "",        // optional: only include these attributes in the returned data. e.g. "group_structural,sale_date"
		Exclude:   "",        // optional: exclude attributes from the returned data
		ETag:      "",        // optional: check if the record has been updated
		// optional: FeatureFinancial applies to the property dataset only and may require a plan
		Features: []us_enrichment.Feature{us_enrichment.FeatureFinancial},
	}

	results, err := client.SendProperty(&lookup)

	if err != nil {
		log.Fatal("Error sending lookup:", err)
	}

	if len(results) == 0 {
		log.Printf("Record has not been modified since the last request")
		return
	}

	fmt.Printf("Results for input: (%s, %s)\n", smartyKey, "property")
	for s, response := range results {
		jsonResponse, _ := json.Marshal(response, jsontext.WithIndent("     "))
		fmt.Printf("#%d: %s\n", s, string(jsonResponse))
	}

	fmt.Printf("Etag: %s\n", lookup.ResponseETag)

	log.Println("OK")
}
