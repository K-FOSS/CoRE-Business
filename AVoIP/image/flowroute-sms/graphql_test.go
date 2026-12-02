package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	graphql "github.com/graph-gophers/graphql-go"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSMSGraphQLSchema(t *testing.T) {
	graphql.MustParseSchema(smsGraphQLSchema, &smsGraphQLResolver{})
}

func TestSMSGraphQLReadsAfterWriterLoss(t *testing.T) {
	dsn := os.Getenv("SMS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires disposable localhost *_test PostgreSQL")
	}
	u, err := url.Parse(dsn)
	if err != nil || !strings.HasSuffix(u.Path, "_test") || (u.Hostname() != "127.0.0.1" && u.Hostname() != "localhost") {
		t.Fatal("only disposable localhost *_test database allowed")
	}
	t.Setenv("SMS_PROVIDERS_JSON", "")
	ctx := context.Background()
	reader, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	writer, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Exec(ctx, createMessagesTable+adminSchema); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Exec(ctx, `TRUNCATE public.flowroute_inbound_media,public.flowroute_inbound_messages,public.sms_providers RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Exec(ctx, `INSERT INTO public.flowroute_inbound_messages(message_id,sender,recipient,body,direction,is_mms,received_at) VALUES('reader-fixture','+12065550102','+12065550100','reader available','inbound',false,$1)`, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	s := &server{pool: writer, readPool: reader}
	closeORM, err := s.initializeORM()
	if err != nil {
		t.Fatal(err)
	}
	defer closeORM()
	handler, err := s.graphqlHandler(false)
	if err != nil {
		t.Fatal(err)
	}
	writer.Close()
	request := httptest.NewRequest(http.MethodPost, "https://sms.example/graphql", bytes.NewBufferString(`{"query":"{messages{id body media{id}}}"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Authentik-Username", "fixture-admin")
	request.Header.Set("X-Auth-Groups", `["AVoIP Admins"]`)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "reader available") {
		t.Fatalf("reader failed after writer loss: status %d, body %s", response.Code, response.Body.String())
	}
}
