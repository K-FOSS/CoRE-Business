package main

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRepositoryDatabase(t *testing.T) {
	dsn := os.Getenv("SMS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires disposable localhost *_test PostgreSQL")
	}
	u, err := url.Parse(dsn)
	if err != nil || !strings.HasSuffix(u.Path, "_test") || (u.Hostname() != "127.0.0.1" && u.Hostname() != "localhost") {
		t.Fatal("only disposable localhost *_test database allowed")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, createMessagesTable+adminSchema); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE public.avoip_bridged_calls,public.avoip_callback_destinations,public.sms_outbound_media,public.flowroute_inbound_messages CASCADE`); err != nil {
		t.Fatal(err)
	}
	s := &server{pool: pool}
	closeORM, err := s.initializeORM()
	if err != nil {
		t.Fatal(err)
	}
	defer closeORM()
	owner := "repository-fixture"
	destinationID := newUUID()
	if err := s.storeCallbackDestination(ctx, callbackDestinationRow{ID: destinationID, Owner: owner, Label: "Home", Kind: "external", Destination: "+12065550100"}); err != nil {
		t.Fatal(err)
	}
	destinations, err := s.callbackDestinations(ctx, owner)
	if err != nil || len(destinations) != 1 || destinations[0].ID != destinationID {
		t.Fatalf("callback destination round trip failed: %v, %+v", err, destinations)
	}
	callID := newUUID()
	created, err := s.storeNewCall(ctx, bridgedCallInsertRow{ID: callID, Owner: owner, CallbackKind: "external", CallbackDestination: "+12065550100", Extension: "7101", CallerID: "+12065550100", ProviderID: "fixture", ScheduledAt: time.Now().UTC(), Timezone: "UTC", Status: callScheduled, IdempotencyKey: "repository-key", CallbackUUID: newUUID(), ExtensionUUID: newUUID()}, "schedule")
	if err != nil || !created {
		t.Fatalf("new call save failed: %v", err)
	}
	calls, err := s.callsForOwner(ctx, owner, false)
	if err != nil || len(calls) != 1 || calls[0].ID != callID {
		t.Fatalf("bridged call round trip failed: %v, %+v", err, calls)
	}
	call, err := s.callForOwner(ctx, callID, owner, false)
	if err != nil || call.ID != callID {
		t.Fatalf("bridged call lookup failed: %v", err)
	}
	count, err := s.countCalls(ctx, owner, []string{callScheduled})
	if err != nil || count != 1 {
		t.Fatalf("bridged call count failed: %v, %d", err, count)
	}
	if err := s.rescheduleCall(ctx, callID, owner, false, time.Now().Add(time.Hour), "UTC"); err != nil {
		t.Fatalf("bridged call reschedule failed: %v", err)
	}
	if _, err := s.requestCallCancellation(ctx, callID, owner, false); err != nil {
		t.Fatalf("bridged call cancellation failed: %v", err)
	}
	call, err = s.callForOwner(ctx, callID, owner, false)
	if err != nil || call.Status != callCancelled {
		t.Fatalf("bridged call cancellation state failed: %v, %s", err, call.Status)
	}
	secondID := newUUID()
	created, err = s.storeNewCall(ctx, bridgedCallInsertRow{ID: secondID, Owner: owner, CallbackKind: "external", CallbackDestination: "+12065550100", Extension: "7101", CallerID: "+12065550100", ProviderID: "fixture", ScheduledAt: time.Now().Add(-time.Second), Timezone: "UTC", Status: callScheduled, IdempotencyKey: "repository-key-two", CallbackUUID: newUUID(), ExtensionUUID: newUUID()}, "now")
	if err != nil || !created {
		t.Fatalf("second call save failed: %v", err)
	}
	claimed, err := s.claimScheduledCalls(ctx)
	if err != nil || len(claimed) != 1 || claimed[0] != secondID {
		t.Fatalf("scheduled call claim failed: %v, %+v", err, claimed)
	}
	started, err := s.startCallDispatch(ctx, secondID)
	if err != nil || started.ID != secondID || started.ProviderID != "fixture" {
		t.Fatalf("call dispatch start failed: %v, %+v", err, started)
	}
	if err := s.recordOriginationAccepted(ctx, secondID, "fixture-job"); err != nil {
		t.Fatal(err)
	}
	if err := s.markCallStage(ctx, secondID, callConnected); err != nil {
		t.Fatal(err)
	}
	if err := s.finalizeCall(ctx, secondID); err != nil {
		t.Fatal(err)
	}
	finished, err := s.callReconciliationState(ctx, secondID)
	if err != nil || finished.Status != callCompleted || finished.StartedAt == nil {
		t.Fatalf("call state transition failed: %v, %+v", err, finished)
	}
	messageID := "repository-message"
	_, err = pool.Exec(ctx, `INSERT INTO public.flowroute_inbound_messages(message_id,sender,recipient,direction,is_mms,received_at) VALUES($1,'+12065550100','+12065550101','outbound',false,now())`, messageID)
	if err != nil {
		t.Fatal(err)
	}
	mediaID := newUUID()
	if err := s.storeOutboundMedia(ctx, outboundMediaUploadRow{ID: mediaID, Owner: owner, ObjectKey: "repository/" + mediaID, FileName: "test.png", MIMEType: "image/png", SizeBytes: 4}); err != nil {
		t.Fatal(err)
	}
	media, err := s.outboundMediaForOwner(ctx, mediaID, owner)
	if err != nil || media.FileName != "test.png" {
		t.Fatalf("outbound media lookup failed: %v", err)
	}
	if err := s.attachOutboundMedia(ctx, messageID, owner, []string{mediaID}); err != nil {
		t.Fatal(err)
	}
	var attached string
	if err := pool.QueryRow(ctx, `SELECT message_id FROM public.sms_outbound_media WHERE id=$1`, mediaID).Scan(&attached); err != nil || attached != messageID {
		t.Fatalf("outbound media association failed: %v", err)
	}
	served, err := s.mediaForNumbers(ctx, mediaID, []string{"+12065550100"})
	if err != nil || served.ObjectKey == nil || *served.ObjectKey != "repository/"+mediaID {
		t.Fatalf("authorized media lookup failed: %v", err)
	}
	if _, err := s.mediaForNumbers(ctx, mediaID, []string{"+12065550199"}); err == nil {
		t.Fatal("media lookup ignored number access")
	}
	inboundID, inboundMediaID, inboundKey := "repository-inbound", "repository-inbound-media", "repository/inbound"
	body := "inbound message"
	inserted, err := s.persistInboundMessage(ctx, smsRecord{ID: inboundID, Sender: "+12065550101", Recipient: "+12065550100", Body: &body, Direction: "inbound", ReceivedAt: time.Now().UTC(), ProviderID: "flowroute"}, []inboundMediaRecord{{ID: inboundMediaID, MessageID: inboundID, FileName: "incoming.png", MIMEType: "image/png", ObjectKey: &inboundKey}})
	if err != nil || !inserted {
		t.Fatalf("inbound persistence failed: %v", err)
	}
	served, err = s.mediaForNumbers(ctx, inboundMediaID, []string{"+12065550100"})
	if err != nil || served.ObjectKey == nil || *served.ObjectKey != inboundKey {
		t.Fatalf("inbound media lookup failed: %v", err)
	}
	if err := s.deleteStoredMessage(ctx, inboundID, owner); err != nil {
		t.Fatal(err)
	}
	inserted, err = s.persistInboundMessage(ctx, smsRecord{ID: inboundID, Sender: "+12065550101", Recipient: "+12065550100", Body: &body, Direction: "inbound", ReceivedAt: time.Now().UTC(), ProviderID: "flowroute"}, nil)
	if err != nil || inserted {
		t.Fatalf("deleted inbound message was replayed: %v", err)
	}
}
