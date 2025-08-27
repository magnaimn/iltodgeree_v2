package correction

import (
	"context"
	"fmt"
	"log"

	elastic "gopkg.in/olivere/elastic.v5"
)

func ResourcesCorrection(index string, docType string, key string, value string) {
	ctx := context.Background()
	client, err := elastic.NewClient(
		elastic.SetURL("http://localhost:9200"),
		elastic.SetSniff(false),
	)
	if err != nil {
		log.Fatalf("Error creating the client: %s", err)
	}

	query := elastic.NewTermQuery("metadata.resource.keyword", key)
	scr := `
			for (int i = 0; i < ctx._source.metadata.resource.length; i++) {
				if (ctx._source.metadata.resource[i] == '` + key + `') {
						ctx._source.metadata.resource[i] = '` + value + `';
				}
			}
    `
	script := elastic.NewScript(scr).Lang("painless")

	updateResult, err := client.UpdateByQuery().
		Index(index).
		Type(docType).
		Query(query).
		Script(script).
		Do(ctx)

	if err != nil {
		log.Fatalf("Error performing update: %s", err)
	}

	fmt.Printf("Updated %d documents\n", updateResult.Updated)
}

func ContractTypesCorrection(index string, docType string, k string, v string) {
	ctx := context.Background()
	client, err := elastic.NewClient(
		elastic.SetURL("http://localhost:9200"),
		elastic.SetSniff(false),
	)
	if err != nil {
		log.Fatalf("Error creating the client: %s", err)
	}

	scr := "ctx._source.metadata.contract_type_raw = '" + v + "'"
	query := elastic.NewTermQuery("metadata.contract_type_raw.keyword", k)
	script := elastic.NewScript(scr).Lang("painless")

	updateResult, err := client.UpdateByQuery().
		Index(index).
		Type(docType).
		Query(query).
		Script(script).
		Do(ctx)

	if err != nil {
		log.Fatalf("Error performing update: %s", err)
	}

	fmt.Printf("Updated %d documents\n", updateResult.Updated)
}

func DocumentTypesCorrection(index string, docType string, k string, v string) {
	ctx := context.Background()
	client, err := elastic.NewClient(
		elastic.SetURL("http://localhost:9200"),
		elastic.SetSniff(false),
	)
	if err != nil {
		log.Fatalf("Error creating the client: %s", err)
	}

	scr := "ctx._source.metadata.document_type = '" + v + "'"
	query := elastic.NewTermQuery("metadata.document_type.keyword", k)
	script := elastic.NewScript(scr).Lang("painless")

	updateResult, err := client.UpdateByQuery().
		Index(index).
		Type(docType).
		Query(query).
		Script(script).
		Do(ctx)

	if err != nil {
		log.Fatalf("Error performing update: %s", err)
	}

	fmt.Printf("Updated %d documents\n", updateResult.Updated)
}
