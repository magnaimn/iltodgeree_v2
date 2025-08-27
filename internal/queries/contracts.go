package queries

import (
	"context"
	"encoding/json"
	"fmt"
	appcontext "iltodgeree/api/internal/app_context"
	"iltodgeree/api/internal/structs"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/olivere/elastic.v5"
)

func GetLatestContracts(size int) (*structs.ResultWithHits, error) {
	documentType := "metadata"

	res, err := client.Search(
		client.Search.WithIndex(indexName),
		client.Search.WithDocumentType(documentType),
		client.Search.WithSize(size),
		client.Search.WithBody(strings.NewReader(`{
			"sort": [
					"_score",
					{
							"created_at": {
									"order": "desc",
									"unmapped_type": "date"
							}
					}
			],
			"query": {
					"match_all": {}
			}
		}`)),
	)

	if err != nil {
		return nil, fmt.Errorf("error executing search: %v", err)
	}

	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("error in Elasticsearch response: %s", res.String())
	}

	var result structs.ResultWithHits

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("error decoding response: %v", err)
	}

	return &result, nil
}

func GetContractMaster(id string) (*elastic.GetResult, *error) {
	client, err := appcontext.ElasticInstance.GetV5()
	if err != nil {
		panic(err)
	}
	index := os.Getenv("ELASTICSEARCH_SECONDARY")
	docType := os.Getenv("ELASTICSEARCH_DOC_MASTER")

	result, err := client.Get().
		Index(index).
		Type(docType).
		Id(id).
		Do(context.Background())

	if err != nil {
		log.Fatalf("Error fetching document: %s", err)
	}

	if !result.Found {
		err := fmt.Errorf("error executing search: %v", err)
		return nil, &err
	}

	return result, &err
}

func GetMetadata(id string) (map[string]interface{}, *error) {
	client, err := appcontext.ElasticInstance.GetV5()
	if err != nil {
		panic(err)
	}

	// Define index, type, and document ID
	index := os.Getenv("ELASTICSEARCH_SECONDARY")
	docType := os.Getenv("ELASTICSEARCH_DOC_MASTER")
	// Get the document by ID
	result, err := client.Get().
		Index(index).
		Type(docType).
		Id(id).
		Do(context.Background())

	if err != nil {
		err := fmt.Errorf("error fetching document: %v", err)
		return nil, &err
	}

	if !result.Found {
		err := fmt.Errorf("error executing search: %v", err)
		return nil, &err
	}

	var contract map[string]interface{}
	err = json.Unmarshal(*result.Source, &contract)

	if err != nil {
		log.Fatalf("Error fetching document: %s", err)
	}

	metadata := contract["metadata"].(map[string]interface{})
	title := metadata["contract_name"].(string)
	description := contract["pdf_text_string"].(string)

	re := regexp.MustCompile(`\s+`) // \s matches any whitespace character

	return map[string]interface{}{"title": title, "description": re.ReplaceAllString(description, " ")}, &err
}

func GetContract(id string) (*elastic.GetResult, *error) {
	client, err := appcontext.ElasticInstance.GetV5()
	if err != nil {
		panic(err)
	}

	// Define index, type, and document ID
	index := os.Getenv("ELASTICSEARCH_SECONDARY")
	docType := os.Getenv("ELASTICSEARCH_DOC_METADATA")
	// Get the document by ID
	result, err := client.Get().
		Index(index).
		Type(docType).
		Id(id).
		Do(context.Background())

	if err != nil {
		return nil, &err
	}

	// Print the document
	if !result.Found {
		err := fmt.Errorf("error executing search: %v", err)
		return nil, &err
	}

	return result, &err
}

func GetAnnotationByContract(id string) (*elastic.SearchResult, *error) {
	client, err := appcontext.ElasticInstance.GetV5()
	if err != nil {
		panic(err)
	}

	ID, err := strconv.Atoi(id)
	if err != nil {
		panic(err)
	}
	query := elastic.NewTermQuery("contract_id", ID)

	index := os.Getenv("ELASTICSEARCH_SECONDARY")
	docType := "annotations"
	result, err := client.Search().
		Index(index).
		Type(docType).
		Query(query).
		Size(10000).
		From(0).
		Sort("id.keyword", true).
		Do(context.Background())

	if err != nil {
		log.Fatalf("Error fetching document: %s", err)
	}

	if err != nil {
		if elasticErr, ok := err.(*elastic.Error); ok {
			fmt.Printf("Elastic error details: %v\n", elasticErr.Details)
		}
		log.Fatalf("Error executing search: %s", err)
	}

	return result, &err
}
