package main

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var errVersionConflict = errors.New("record changed; reload before saving")

func (s *server) storedProviders(ctx context.Context) ([]providerRecord, error) {
	var records []providerRecord
	err := s.readORM.WithContext(ctx).Order("id").Find(&records).Error
	return records, err
}

func (s *server) storeProvider(ctx context.Context, record providerRecord, expected int64, actor string) (int64, error) {
	err := s.writeORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if expected == 0 {
			record.Version = 1
			record.UpdatedBy = actor
			result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&record)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != 1 {
				return errVersionConflict
			}
		} else {
			result := tx.Model(&providerRecord{}).Where("id = ? AND version = ?", record.ID, expected).Updates(map[string]any{
				"configuration": record.Configuration, "version": expected + 1, "updated_at": gorm.Expr("now()"), "updated_by": actor,
			})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != 1 {
				return errVersionConflict
			}
			record.Version = expected + 1
		}
		return tx.Create(&adminAuditRow{Actor: actor, Action: "provider_saved", ObjectID: record.ID}).Error
	})
	return record.Version, err
}

func (s *server) removeProvider(ctx context.Context, id, actor string) error {
	return s.writeORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", id).Delete(&providerRecord{}).Error; err != nil {
			return err
		}
		return tx.Create(&adminAuditRow{Actor: actor, Action: "provider_deleted", ObjectID: id}).Error
	})
}

func (s *server) storedCatalog(ctx context.Context) (catalogRow, error) {
	var row catalogRow
	err := s.readORM.WithContext(ctx).Where("id = ?", true).Take(&row).Error
	return row, err
}

func (s *server) storeCatalog(ctx context.Context, raw []byte, expected int64, actor string) (int64, error) {
	var version int64
	err := s.writeORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if expected == 0 {
			row := catalogRow{ID: true, Configuration: raw, Version: 1, UpdatedBy: actor}
			result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != 1 {
				return errVersionConflict
			}
			version = 1
		} else {
			result := tx.Model(&catalogRow{}).Where("id = ? AND version = ?", true, expected).Updates(map[string]any{
				"configuration": raw, "version": expected + 1, "updated_at": gorm.Expr("now()"), "updated_by": actor,
			})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != 1 {
				return errVersionConflict
			}
			version = expected + 1
		}
		return tx.Create(&adminAuditRow{Actor: actor, Action: "sip_catalog_saved", ObjectID: "site"}).Error
	})
	return version, err
}

func (s *server) recentAudit(ctx context.Context) ([]adminAuditRow, error) {
	var rows []adminAuditRow
	err := s.readORM.WithContext(ctx).Order("id DESC").Limit(100).Find(&rows).Error
	return rows, err
}

func (s *server) appendAudit(ctx context.Context, actor, action, objectID string) error {
	return s.writeORM.WithContext(ctx).Create(&adminAuditRow{Actor: actor, Action: action, ObjectID: objectID}).Error
}

type outboundMediaUploadRow struct {
	ID        string `gorm:"column:id;primaryKey"`
	Owner     string `gorm:"column:owner"`
	ObjectKey string `gorm:"column:object_key"`
	FileName  string `gorm:"column:file_name"`
	MIMEType  string `gorm:"column:mime_type"`
	SizeBytes int64  `gorm:"column:size_bytes"`
}

func (outboundMediaUploadRow) TableName() string { return "public.sms_outbound_media" }

func (s *server) storeOutboundMedia(ctx context.Context, row outboundMediaUploadRow) error {
	return s.writeORM.WithContext(ctx).Create(&row).Error
}

func (s *server) outboundMediaForOwner(ctx context.Context, id, owner string) (outboundMediaUploadRow, error) {
	var row outboundMediaUploadRow
	err := s.writeORM.WithContext(ctx).Where("id = ? AND owner = ?", id, owner).Take(&row).Error
	return row, err
}

func (s *server) attachOutboundMedia(ctx context.Context, messageID, owner string, mediaIDs []string) error {
	return s.writeORM.WithContext(ctx).Model(&outboundMediaUploadRow{}).
		Where("owner = ? AND id IN ?", owner, mediaIDs).Update("message_id", messageID).Error
}

type callbackDestinationRow struct {
	ID          string `gorm:"column:id;primaryKey"`
	Owner       string `gorm:"column:owner"`
	Label       string `gorm:"column:label"`
	Kind        string `gorm:"column:kind"`
	Destination string `gorm:"column:destination"`
}

func (callbackDestinationRow) TableName() string { return "public.avoip_callback_destinations" }

func (s *server) storeCallbackDestination(ctx context.Context, row callbackDestinationRow) error {
	return s.writeORM.WithContext(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "owner"}, {Name: "label"}, {Name: "destination"}}, DoNothing: true}).Create(&row).Error
}

func (s *server) callbackDestinations(ctx context.Context, owner string) ([]callbackDestinationRow, error) {
	var rows []callbackDestinationRow
	err := s.writeORM.WithContext(ctx).Where("owner = ?", owner).Order("label").Find(&rows).Error
	return rows, err
}

func (s *server) callbackDestination(ctx context.Context, id string) (callbackDestinationRow, error) {
	var row callbackDestinationRow
	err := s.writeORM.WithContext(ctx).Where("id = ?", id).Take(&row).Error
	return row, err
}

type callStatusCount struct {
	Status string
	Count  int64
}

func (s *server) callStatusCounts(ctx context.Context) ([]callStatusCount, error) {
	var counts []callStatusCount
	err := s.writeORM.WithContext(ctx).Model(&bridgedCall{}).Select("status, count(*) AS count").Group("status").Scan(&counts).Error
	return counts, err
}

func (s *server) countCalls(ctx context.Context, owner string, statuses []string) (int64, error) {
	query := s.writeORM.WithContext(ctx).Model(&bridgedCall{}).Where("status IN ?", statuses)
	if owner != "" {
		query = query.Where("owner = ?", owner)
	}
	var count int64
	err := query.Count(&count).Error
	return count, err
}

func (s *server) callByIdempotency(ctx context.Context, owner, key string) (string, error) {
	var row bridgedCall
	err := s.writeORM.WithContext(ctx).Select("id").Where("owner = ? AND idempotency_key = ?", owner, key).Take(&row).Error
	return row.ID, err
}

func (s *server) callsForOwner(ctx context.Context, owner string, all bool) ([]bridgedCall, error) {
	query := s.writeORM.WithContext(ctx).Model(&bridgedCall{})
	if !all {
		query = query.Where("owner = ?", owner)
	}
	var calls []bridgedCall
	err := query.Order("scheduled_at DESC").Limit(100).Find(&calls).Error
	return calls, err
}

func (s *server) callForOwner(ctx context.Context, id, owner string, admin bool) (bridgedCall, error) {
	var call bridgedCall
	query := s.writeORM.WithContext(ctx).Where("id = ?", id)
	if !admin {
		query = query.Where("owner = ?", owner)
	}
	err := query.Take(&call).Error
	return call, err
}

type inboxMediaContent struct {
	MIMEType  string
	FileName  string
	ObjectKey *string
	Content   []byte
}

func (s *server) mediaForNumbers(ctx context.Context, id string, numbers []string) (inboxMediaContent, error) {
	var media inboxMediaContent
	inbound := s.readORM.WithContext(ctx).Table("public.flowroute_inbound_media AS m").
		Select("m.mime_type, m.file_name, m.object_key, m.content").
		Joins("JOIN public.flowroute_inbound_messages AS msg ON msg.message_id = m.message_id").
		Where("m.media_id = ? AND msg.direction = ? AND msg.recipient IN ?", id, "inbound", numbers).Take(&media).Error
	if inbound == nil || !errors.Is(inbound, gorm.ErrRecordNotFound) {
		return media, inbound
	}
	media = inboxMediaContent{}
	err := s.readORM.WithContext(ctx).Table("public.sms_outbound_media AS m").
		Select("m.mime_type, m.file_name, m.object_key").
		Joins("JOIN public.flowroute_inbound_messages AS msg ON msg.message_id = m.message_id").
		Where("m.id = ? AND msg.direction = ? AND msg.sender IN ?", id, "outbound", numbers).Take(&media).Error
	return media, err
}

type deletedMessageRow struct {
	MessageID string `gorm:"column:message_id;primaryKey"`
	DeletedBy string `gorm:"column:deleted_by"`
}

func (deletedMessageRow) TableName() string { return "public.sms_deleted_messages" }

func (s *server) messageExistsOrDeleted(ctx context.Context, id string) (bool, error) {
	var count int64
	if err := s.writeORM.WithContext(ctx).Model(&smsRecord{}).Where("message_id = ?", id).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}
	if err := s.writeORM.WithContext(ctx).Model(&deletedMessageRow{}).Where("message_id = ?", id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *server) storeOutboundMessage(ctx context.Context, message smsRecord) error {
	if message.Body != nil && message.BodyHash == "" {
		message.BodyHash = smsBodyHash(*message.Body)
	}
	if err := s.writeORM.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&message).Error; err != nil {
		return err
	}
	return s.resolvePendingReactions(s.writeORM.WithContext(ctx), message)
}

func (s *server) persistInboundMessage(ctx context.Context, message smsRecord, media []inboundMediaRecord) (bool, error) {
	if message.Body != nil {
		message.BodyHash = smsBodyHash(*message.Body)
	}
	inserted := false
	err := s.writeORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// The same advisory lock guards deletion and both inbound webhook paths.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?,0))", message.ID).Error; err != nil {
			return err
		}
		var deleted int64
		if err := tx.Model(&deletedMessageRow{}).Where("message_id = ?", message.ID).Count(&deleted).Error; err != nil {
			return err
		}
		if deleted > 0 {
			return nil
		}
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&message)
		if result.Error != nil {
			return result.Error
		}
		inserted = result.RowsAffected == 1
		if !inserted || len(media) == 0 {
			if inserted && message.BodyHash != "" {
				return s.resolvePendingReactions(tx, message)
			}
			return nil
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&media).Error; err != nil {
			return err
		}
		return s.resolvePendingReactions(tx, message)
	})
	return inserted, err
}

func (s *server) persistInboundReaction(ctx context.Context, reaction smsReactionRecord) (bool, error) {
	inserted := false
	err := s.writeORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?,0))", reaction.ID).Error; err != nil {
			return err
		}
		var target smsRecord
		err := tx.Where("body_hash = ? AND received_at < ? AND ((sender = ? AND recipient = ?) OR (sender = ? AND recipient = ?))", reaction.QuoteHash, reaction.ReceivedAt, reaction.Recipient, reaction.Sender, reaction.Sender, reaction.Recipient).Order("received_at DESC, message_id DESC").Take(&target).Error
		if err == nil {
			reaction.MessageID = &target.ID
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&reaction)
		if result.Error != nil {
			return result.Error
		}
		inserted = result.RowsAffected == 1
		return nil
	})
	return inserted, err
}

func (s *server) resolvePendingReactions(tx *gorm.DB, message smsRecord) error {
	if message.BodyHash == "" {
		return nil
	}
	return tx.Model(&smsReactionRecord{}).Where("message_id IS NULL AND quote_hash = ? AND received_at > ? AND ((sender = ? AND recipient = ?) OR (sender = ? AND recipient = ?))", message.BodyHash, message.ReceivedAt, message.Recipient, message.Sender, message.Sender, message.Recipient).Update("message_id", message.ID).Error
}

func (s *server) deleteStoredMessage(ctx context.Context, id, actor string) error {
	return s.writeORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?,0))", id).Error; err != nil {
			return err
		}
		var found int64
		if err := tx.Model(&smsRecord{}).Where("message_id = ?", id).Count(&found).Error; err != nil {
			return err
		}
		if found > 0 {
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&deletedMessageRow{MessageID: id, DeletedBy: actor}).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("message_id = ?", id).Delete(&smsRecord{}).Error; err != nil {
			return err
		}
		return tx.Create(&adminAuditRow{Actor: actor, Action: "message_deleted", ObjectID: id}).Error
	})
}

type bridgedCallInsertRow struct {
	ID                   string    `gorm:"column:id;primaryKey"`
	Owner                string    `gorm:"column:owner"`
	InitiatorDisplayName string    `gorm:"column:initiator_display_name"`
	CallbackKind         string    `gorm:"column:callback_kind"`
	CallbackDestination  string    `gorm:"column:callback_destination"`
	CallbackLabel        string    `gorm:"column:callback_label"`
	Extension            string    `gorm:"column:extension"`
	CallerID             string    `gorm:"column:caller_id"`
	ProviderID           string    `gorm:"column:provider_id"`
	ScheduledAt          time.Time `gorm:"column:scheduled_at"`
	Timezone             string    `gorm:"column:timezone"`
	Status               string    `gorm:"column:status"`
	IdempotencyKey       string    `gorm:"column:idempotency_key"`
	CallbackUUID         string    `gorm:"column:callback_uuid"`
	ExtensionUUID        string    `gorm:"column:extension_uuid"`
}

func (bridgedCallInsertRow) TableName() string { return "public.avoip_bridged_calls" }

type bridgedCallEventRow struct {
	CallID    string `gorm:"column:call_id"`
	EventType string `gorm:"column:event_type"`
	Detail    []byte `gorm:"column:detail;type:jsonb"`
}

func (bridgedCallEventRow) TableName() string { return "public.avoip_bridged_call_events" }

func (s *server) storeNewCall(ctx context.Context, row bridgedCallInsertRow, mode string) (bool, error) {
	created := false
	err := s.writeORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "owner"}, {Name: "idempotency_key"}}, DoNothing: true}).Create(&row)
		if result.Error != nil {
			return result.Error
		}
		created = result.RowsAffected == 1
		if !created {
			return nil
		}
		return tx.Create(&bridgedCallEventRow{CallID: row.ID, EventType: "created", Detail: []byte(`{"mode":"` + mode + `"}`)}).Error
	})
	return created, err
}

func (s *server) activeCallIDs(ctx context.Context) ([]string, error) {
	var ids []string
	err := s.writeORM.WithContext(ctx).Model(&bridgedCall{}).
		Where("status IN ?", []string{callCallingYou, callAwaitingConfirmation, callCallingExtension, callConnected}).Pluck("id", &ids).Error
	return ids, err
}

func (s *server) markMissedScheduledCalls(ctx context.Context) error {
	return s.writeORM.WithContext(ctx).Model(&bridgedCall{}).
		Where("status = ? AND scheduled_at < now() - interval '15 minutes'", callScheduled).
		Updates(map[string]any{"status": callFailed, "failure_code": "missed", "completed_at": gorm.Expr("now()"), "updated_at": gorm.Expr("now()"), "version": gorm.Expr("version + 1")}).Error
}

func (s *server) requestCallCancellation(ctx context.Context, id, owner string, admin bool) (bridgedCall, error) {
	var call bridgedCall
	err := s.writeORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		query := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id)
		if !admin {
			query = query.Where("owner = ?", owner)
		}
		if err := query.Take(&call).Error; err != nil {
			return err
		}
		updates := map[string]any{}
		if call.Status == callScheduled {
			updates = map[string]any{"status": callCancelled, "cancelled_at": gorm.Expr("now()"), "completed_at": gorm.Expr("now()"), "updated_at": gorm.Expr("now()"), "version": gorm.Expr("version + 1")}
		} else if !terminalCallStatus(call.Status) {
			updates = map[string]any{"cancellation_requested": true, "updated_at": gorm.Expr("now()"), "version": gorm.Expr("version + 1")}
		}
		if len(updates) == 0 {
			return nil
		}
		return tx.Model(&bridgedCall{}).Where("id = ?", id).Updates(updates).Error
	})
	return call, err
}

func terminalCallStatus(status string) bool {
	switch status {
	case callCompleted, callCancelled, callFailed, callNoAnswer, callBusy:
		return true
	default:
		return false
	}
}

func (s *server) rescheduleCall(ctx context.Context, id, owner string, admin bool, at time.Time, timezone string) error {
	query := s.writeORM.WithContext(ctx).Model(&bridgedCall{}).Where("id = ? AND status = ?", id, callScheduled)
	if !admin {
		query = query.Where("owner = ?", owner)
	}
	result := query.Updates(map[string]any{"scheduled_at": at.UTC(), "timezone": timezone, "status": callScheduled, "version": gorm.Expr("version + 1"), "updated_at": gorm.Expr("now()")})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errVersionConflict
	}
	return nil
}
