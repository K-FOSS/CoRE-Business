package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestMutateCatalogRecordValidatesReferences(t *testing.T) {
	catalog := fixtureCatalog()
	provider := catalog.Providers[0]
	provider.Name = "Updated carrier"
	raw, err := json.Marshal(provider)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	updated, err := mutateCatalogRecord(catalog, "providers", provider.ID, &text)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Providers[0].Name != "Updated carrier" || catalog.Providers[0].Name == updated.Providers[0].Name {
		t.Fatal("record update did not preserve the original catalog")
	}
	if _, err := mutateCatalogRecord(catalog, "providers", provider.ID, nil); err == nil {
		t.Fatal("deleting a referenced provider should fail validation")
	}
	if _, err := mutateCatalogRecord(catalog, "unknown", provider.ID, &text); err == nil {
		t.Fatal("unknown catalog record kind accepted")
	}
	invalid := "not-json"
	if _, err := mutateCatalogRecord(catalog, "providers", provider.ID, &invalid); err == nil || !strings.Contains(err.Error(), "invalid") {
		t.Fatal("invalid record accepted")
	}
}

func TestGraphQLCatalogDatabase(t *testing.T) {
	dsn := os.Getenv("SMS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires disposable localhost *_test PostgreSQL")
	}
	u, err := url.Parse(dsn)
	if err != nil || !strings.HasSuffix(u.Path, "_test") || (u.Hostname() != "127.0.0.1" && u.Hostname() != "localhost") {
		t.Fatal("only disposable localhost *_test database allowed")
	}
	t.Setenv("AVOIP_SIP_JSON", "")
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, createMessagesTable+adminSchema); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE public.avoip_catalog,public.avoip_admin_audit RESTART IDENTITY`); err != nil {
		t.Fatal(err)
	}
	catalog := fixtureCatalog()
	raw, err := json.Marshal(catalog)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO public.avoip_catalog(id,configuration,updated_by) VALUES(true,$1,'fixture')`, raw); err != nil {
		t.Fatal(err)
	}
	s := &server{pool: pool}
	closeORM, err := s.initializeORM()
	if err != nil {
		t.Fatal(err)
	}
	defer closeORM()
	handler, err := s.graphqlHandler(true)
	if err != nil {
		t.Fatal(err)
	}
	provider := catalog.Providers[0]
	provider.Name = "Updated carrier"
	record, _ := json.Marshal(provider)
	query := `mutation Update($kind:String!,$id:String!,$record:String,$expectedVersion:String!){updateCatalogRecord(kind:$kind,id:$id,record:$record,expectedVersion:$expectedVersion){version}}`
	requestBody, _ := json.Marshal(map[string]any{"query": query, "variables": map[string]any{"kind": "providers", "id": provider.ID, "record": string(record), "expectedVersion": "1"}})
	request := httptest.NewRequest(http.MethodPost, "https://sms.example/graphql", bytes.NewReader(requestBody))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "https://sms.example")
	request.Header.Set("X-Authentik-Username", "fixture-admin")
	request.Header.Set("X-Auth-Groups", `["AVoIP Admins"]`)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"version":"2"`) {
		t.Fatalf("GraphQL catalog update failed: status %d, body %s", response.Code, response.Body.String())
	}
	var stored []byte
	if err := pool.QueryRow(ctx, `SELECT configuration FROM public.avoip_catalog WHERE id=true`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(stored, &catalog); err != nil || catalog.Providers[0].Name != "Updated carrier" {
		t.Fatal("catalog update was not stored")
	}
}
