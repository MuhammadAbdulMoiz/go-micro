package main

import (
	"log"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/kelseyhightower/envconfig"
)

type AppConfig struct {
	AccountServiceURL string `envconfig:"ACCOUNT_SERVICE_URL"`
	CatalogServiceURL string `envconfig:"CATALOG_SERVICE_URL"`
	OrderServiceURL   string `envconfig:"ORDER_SERVICE_URL"`
}

func main() {
	var cfg AppConfig
	err := envconfig.Process("", &cfg)
	if err != nil {
		log.Fatalf("Failed to process env config: %v", err)
	}

	s, err := NewGraphQLServer(cfg.AccountServiceURL, cfg.CatalogServiceURL, cfg.OrderServiceURL)
	if err != nil {
		log.Fatalf("Failed to create GraphQL server: %v", err)
	}
	http.Handle("/graphql", handler.New(s.ToExecutableSchema()))
	http.Handle("/playground", playground.Handler("akhil", "/graphql"))

	log.Fatal(http.ListenAndServe(":8080", nil))
}
