package elasticsearch

import (
	"fmt"

	"github.com/elastic/go-elasticsearch/v8"
	log "github.com/sirupsen/logrus"
	"storee.com/e-commerce/internal/config"
)

func NewElasticsearchClient(cfg *config.ElasticsearchConfig) (*elasticsearch.Client, error) {
	esCfg := elasticsearch.Config{
		Addresses: cfg.Addresses,
	}

	if cfg.Username != "" && cfg.Password != "" {
		esCfg.Username = cfg.Username
		esCfg.Password = cfg.Password
	}

	client, err := elasticsearch.NewClient(esCfg)
	if err != nil {
		log.Errorf("error creating Elasticsearch client: %v", err)
		return nil, fmt.Errorf("error creating Elasticsearch client: %w", err)
	}

	res, err := client.Info()
	if err != nil {
		log.Errorf("error getting Elasticsearch info: %v", err)
		return nil, fmt.Errorf("error getting Elasticsearch info: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		log.Errorf("elasticsearch error response: %s", res.String())
		return nil, fmt.Errorf("elasticsearch error: %s", res.Status())
	}

	log.Info("successfully connected to Elasticsearch")
	return client, nil
}
