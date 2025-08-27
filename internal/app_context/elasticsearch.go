package appcontext

import (
	"encoding/json"
	"fmt"
	"os"

	elasticsearch "github.com/elastic/go-elasticsearch/v5"
	"gopkg.in/olivere/elastic.v5"
)

type Elastic struct {
	client   *elasticsearch.Client
	clientV5 *elastic.Client
}

var config = elasticsearch.Config{
	Username: os.Getenv("ELASTICSEARCH_USERNAME"),
	Password: os.Getenv("ELASTICSEARCH_PASSWORD"),
}

func (e Elastic) GetV5() (clientV5 *elastic.Client, err error) {
	if e.clientV5 == nil {
		e.clientV5, err = elastic.NewClient(
			elastic.SetURL(os.Getenv("ELASTICSEARCH_HOST")),
			elastic.SetSniff(false),
		)
	}

	return e.clientV5, err
}

func (e Elastic) Get() (client *elasticsearch.Client, err error) {
	if e.client == nil {
		e.client, err = elasticsearch.NewClient(config)
	}

	return e.client, err
}

func (e Elastic) BuildQueryBoolMust(arguments interface{}) (query string, err error) {
	jsonBytes, err := json.Marshal(arguments)
	if err != nil {
		fmt.Println("Error marshaling to JSON:", err)
		return "", err
	}

	query = `{
		"query": {
			"bool": {
				"must": {
					"term": ` + string(jsonBytes) + `
				}
			}
		}
	}`

	return query, err
}

var ElasticInstance Elastic
