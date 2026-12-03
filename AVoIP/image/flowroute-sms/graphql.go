package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	graphql "github.com/graph-gophers/graphql-go"
	"github.com/graph-gophers/graphql-go/relay"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const smsGraphQLSchema = `
schema { query: Query, mutation: Mutation }
type Query {
  messages(before: String, beforeId: String, after: String, afterId: String): [Message!]!
  access: InboxAccess!
}
type Mutation {
  updateCatalogRecord(kind: String!, id: String!, record: String, expectedVersion: String!): CatalogUpdate!
}
type CatalogUpdate { version: String! }
type InboxAccess {
  numbers: [String!]!
  isAdmin: Boolean!
  canDelete: Boolean!
  canSend: Boolean!
  receiveOnly: Boolean!
  adminUrl: String!
  senders: [Sender!]!
}
type Sender { number: String!, providerId: String!, providerType: String! }
type Message {
  id: String!
  sender: String!
  recipient: String!
  body: String
  receivedAt: String!
  isMms: Boolean!
  direction: String!
  media: [MessageMedia!]!
  reactions: [MessageReaction!]!
}
type MessageMedia {
  id: String!
  fileName: String!
  mimeType: String!
}
type MessageReaction {
  id: String!
  emoji: String!
  receivedAt: String!
}
`

type graphqlRequestKey struct{}

type smsRecord struct {
	ID         string    `gorm:"column:message_id;primaryKey"`
	Sender     string    `gorm:"column:sender"`
	Recipient  string    `gorm:"column:recipient"`
	Body       *string   `gorm:"column:body"`
	BodyHash   string    `gorm:"column:body_hash"`
	ReceivedAt time.Time `gorm:"column:received_at"`
	IsMMS      bool      `gorm:"column:is_mms"`
	Direction  string    `gorm:"column:direction"`
	ProviderID string    `gorm:"column:provider_id"`
}

func (smsRecord) TableName() string { return "public.flowroute_inbound_messages" }

type inboundMediaRecord struct {
	ID        string  `gorm:"column:media_id;primaryKey"`
	MessageID string  `gorm:"column:message_id"`
	FileName  string  `gorm:"column:file_name"`
	MIMEType  string  `gorm:"column:mime_type"`
	ObjectKey *string `gorm:"column:object_key"`
}

func (inboundMediaRecord) TableName() string { return "public.flowroute_inbound_media" }

type smsReactionRecord struct {
	ID         string    `gorm:"column:reaction_id;primaryKey"`
	MessageID  *string   `gorm:"column:message_id"`
	Sender     string    `gorm:"column:sender"`
	Recipient  string    `gorm:"column:recipient"`
	Emoji      string    `gorm:"column:emoji"`
	QuoteHash  string    `gorm:"column:quote_hash"`
	ReceivedAt time.Time `gorm:"column:received_at"`
}

func (smsReactionRecord) TableName() string { return "public.sms_message_reactions" }

type outboundMediaRecord struct {
	ID        string `gorm:"column:id;primaryKey"`
	MessageID string `gorm:"column:message_id"`
	FileName  string `gorm:"column:file_name"`
	MIMEType  string `gorm:"column:mime_type"`
}

func (outboundMediaRecord) TableName() string { return "public.sms_outbound_media" }

type providerRecord struct {
	ID            string `gorm:"column:id;primaryKey"`
	Configuration []byte `gorm:"column:configuration;type:jsonb"`
	Version       int64  `gorm:"column:version"`
	UpdatedBy     string `gorm:"column:updated_by"`
}

func (providerRecord) TableName() string { return "public.sms_providers" }

type messageMediaResolver struct{ id, fileName, mimeType string }

func (m messageMediaResolver) ID() string       { return m.id }
func (m messageMediaResolver) FileName() string { return m.fileName }
func (m messageMediaResolver) MIMEType() string { return m.mimeType }

type messageReactionResolver struct {
	id, emoji  string
	receivedAt time.Time
}

func (r messageReactionResolver) ID() string    { return r.id }
func (r messageReactionResolver) Emoji() string { return r.emoji }
func (r messageReactionResolver) ReceivedAt() string {
	return r.receivedAt.UTC().Format(time.RFC3339Nano)
}

type messageResolver struct {
	record    smsRecord
	media     []messageMediaResolver
	reactions []messageReactionResolver
}

func (m messageResolver) ID() string        { return m.record.ID }
func (m messageResolver) Sender() string    { return m.record.Sender }
func (m messageResolver) Recipient() string { return m.record.Recipient }
func (m messageResolver) Body() *string     { return m.record.Body }
func (m messageResolver) ReceivedAt() string {
	return m.record.ReceivedAt.UTC().Format(time.RFC3339Nano)
}
func (m messageResolver) IsMms() bool                          { return m.record.IsMMS }
func (m messageResolver) Direction() string                    { return m.record.Direction }
func (m messageResolver) Media() []messageMediaResolver        { return m.media }
func (m messageResolver) Reactions() []messageReactionResolver { return m.reactions }

type smsGraphQLResolver struct{ app *server }

func (root *smsGraphQLResolver) Mutation() *smsGraphQLResolver { return root }

type senderResolver struct{ number, providerID, providerType string }

func (s senderResolver) Number() string       { return s.number }
func (s senderResolver) ProviderID() string   { return s.providerID }
func (s senderResolver) ProviderType() string { return s.providerType }

type accessResolver struct {
	numbers                       []string
	isAdmin, canSend, receiveOnly bool
	adminURL                      string
	senders                       []senderResolver
}

func (a accessResolver) Numbers() []string         { return a.numbers }
func (a accessResolver) IsAdmin() bool             { return a.isAdmin }
func (a accessResolver) CanDelete() bool           { return a.isAdmin }
func (a accessResolver) CanSend() bool             { return a.canSend }
func (a accessResolver) ReceiveOnly() bool         { return a.receiveOnly }
func (a accessResolver) AdminURL() string          { return a.adminURL }
func (a accessResolver) Senders() []senderResolver { return a.senders }

func (root *smsGraphQLResolver) Access(ctx context.Context) (accessResolver, error) {
	r, ok := ctx.Value(graphqlRequestKey{}).(*http.Request)
	if !ok {
		return accessResolver{}, errors.New("request unavailable")
	}
	app := root.app
	numbers, err := app.visibleNumbers(r)
	if err != nil {
		return accessResolver{}, errors.New("access unavailable")
	}
	providers, err := app.providers(ctx)
	if err != nil {
		return accessResolver{}, errors.New("providers unavailable")
	}
	result := accessResolver{numbers: sortedCanonical(numbers), isAdmin: app.isAdmin(r), adminURL: app.adminURL(r), senders: []senderResolver{}}
	for _, number := range result.numbers {
		specific := false
		for _, provider := range providers {
			if provider.ID != "flowroute" && authorizedNumber(number, provider.Numbers) {
				specific = true
			}
		}
		for _, provider := range providers {
			if provider.CanSend && (authorizedNumber(number, provider.Numbers) || provider.ID == "flowroute" && !specific) {
				result.senders = append(result.senders, senderResolver{number, provider.ID, provider.Type})
				result.canSend = true
			}
		}
	}
	for _, provider := range providers {
		if provider.Enabled && !provider.CanSend && (provider.CanReceive || provider.ID == "flowroute") {
			result.receiveOnly = true
			break
		}
	}
	return result, nil
}

func (s *server) graphqlHandler(adminOnly bool) (http.Handler, error) {
	schema := graphql.MustParseSchema(smsGraphQLSchema, &smsGraphQLResolver{app: s}, graphql.MaxDepth(4), graphql.MaxParallelism(4))
	handler := &relay.Handler{Schema: schema}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Authentik-Username") == "" || adminOnly && !s.isAdmin(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
		handler.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), graphqlRequestKey{}, r)))
	}), nil
}

func (s *server) initializeORM() (func(), error) {
	readDB := stdlib.OpenDBFromPool(s.reader())
	config := &gorm.Config{DisableAutomaticPing: true, Logger: gormlogger.Default.LogMode(gormlogger.Silent)}
	readORM, err := gorm.Open(postgres.New(postgres.Config{Conn: readDB}), config)
	if err != nil {
		readDB.Close()
		return nil, err
	}
	s.readORM = readORM
	if s.reader() == s.pool {
		s.writeORM = readORM
		return func() { readDB.Close() }, nil
	}
	writeDB := stdlib.OpenDBFromPool(s.pool)
	writeORM, err := gorm.Open(postgres.New(postgres.Config{Conn: writeDB}), config)
	if err != nil {
		writeDB.Close()
		readDB.Close()
		return nil, err
	}
	s.writeORM = writeORM
	return func() { writeDB.Close(); readDB.Close() }, nil
}

type messageQueryArgs struct{ Before, BeforeID, After, AfterID *string }

func (root *smsGraphQLResolver) Messages(ctx context.Context, args messageQueryArgs) ([]messageResolver, error) {
	r, ok := ctx.Value(graphqlRequestKey{}).(*http.Request)
	if !ok {
		return nil, errors.New("request unavailable")
	}
	numbers, err := root.app.visibleNumbers(r)
	if err != nil {
		return nil, errors.New("access unavailable")
	}
	if len(numbers) == 0 {
		return []messageResolver{}, nil
	}
	return root.app.loadMessages(ctx, numbers, args)
}

func (s *server) loadMessages(ctx context.Context, numbers []string, args messageQueryArgs) ([]messageResolver, error) {
	query := s.readORM.WithContext(ctx).Model(&smsRecord{}).
		Where("(direction = ? AND recipient IN ?) OR (direction = ? AND sender IN ?)", "inbound", numbers, "outbound", numbers)
	if args.Before != nil || args.BeforeID != nil {
		if args.Before == nil || args.BeforeID == nil {
			return nil, errors.New("invalid cursor")
		}
		at, parseErr := time.Parse(time.RFC3339Nano, *args.Before)
		if parseErr != nil {
			return nil, errors.New("invalid cursor")
		}
		query = query.Where("(received_at, message_id) < (?, ?)", at, *args.BeforeID)
	}
	if args.After != nil || args.AfterID != nil {
		if args.After == nil || args.AfterID == nil {
			return nil, errors.New("invalid cursor")
		}
		at, parseErr := time.Parse(time.RFC3339Nano, *args.After)
		if parseErr != nil {
			return nil, errors.New("invalid cursor")
		}
		query = query.Where("(received_at, message_id) > (?, ?)", at, *args.AfterID)
	}
	var records []smsRecord
	order := "received_at DESC, message_id DESC"
	if args.After != nil {
		order = "received_at ASC, message_id ASC"
	}
	if err := query.Order(order).Limit(200).Find(&records).Error; err != nil {
		return nil, errors.New("messages unavailable")
	}
	result := make([]messageResolver, len(records))
	ids := make([]string, 0, len(records))
	indexes := make(map[string]int, len(records))
	for i, record := range records {
		result[i] = messageResolver{record: record, media: []messageMediaResolver{}, reactions: []messageReactionResolver{}}
		ids = append(ids, record.ID)
		indexes[record.ID] = i
	}
	if len(ids) == 0 {
		return result, nil
	}
	var inbound []inboundMediaRecord
	if err := s.readORM.WithContext(ctx).Where("message_id IN ?", ids).Find(&inbound).Error; err != nil {
		return nil, errors.New("media unavailable")
	}
	for _, media := range inbound {
		result[indexes[media.MessageID]].media = append(result[indexes[media.MessageID]].media, messageMediaResolver{media.ID, media.FileName, media.MIMEType})
	}
	var outbound []outboundMediaRecord
	if err := s.readORM.WithContext(ctx).Where("message_id IN ?", ids).Find(&outbound).Error; err != nil {
		return nil, errors.New("media unavailable")
	}
	for _, media := range outbound {
		result[indexes[media.MessageID]].media = append(result[indexes[media.MessageID]].media, messageMediaResolver{media.ID, media.FileName, media.MIMEType})
	}
	var reactions []smsReactionRecord
	if err := s.readORM.WithContext(ctx).Where("message_id IN ?", ids).Order("received_at ASC, reaction_id ASC").Find(&reactions).Error; err != nil {
		return nil, errors.New("reactions unavailable")
	}
	for _, reaction := range reactions {
		if reaction.MessageID != nil {
			if index, ok := indexes[*reaction.MessageID]; ok {
				result[index].reactions = append(result[index].reactions, messageReactionResolver{reaction.ID, reaction.Emoji, reaction.ReceivedAt})
			}
		}
	}
	return result, nil
}
