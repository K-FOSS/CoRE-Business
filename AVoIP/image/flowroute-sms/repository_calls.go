package main

import (
	"context"
	"encoding/json"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// This claim must select and update a bounded batch atomically across Admin
// replicas. PostgreSQL's SKIP LOCKED update is intentionally kept as SQL.
func (s *server) claimScheduledCalls(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `WITH claimed AS (SELECT id FROM public.avoip_bridged_calls WHERE status=$1 AND scheduled_at <= now() AND scheduled_at >= now() - interval '15 minutes' ORDER BY scheduled_at FOR UPDATE SKIP LOCKED LIMIT 8) UPDATE public.avoip_bridged_calls c SET status=$2,started_at=COALESCE(started_at,now()),updated_at=now(),version=version+1 FROM claimed WHERE c.id=claimed.id RETURNING c.id::text`, callScheduled, callCallingYou)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *server) startCallDispatch(ctx context.Context, id string) (bridgedCall, error) {
	var call bridgedCall
	err := s.writeORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("id = ? AND status IN ? AND telephony_job_id = ? AND scheduled_at <= now()", id, []string{callScheduled, callCallingYou}, "").Take(&call).Error
		if err != nil {
			return err
		}
		return tx.Model(&bridgedCall{}).Where("id = ?", id).Updates(map[string]any{
			"status": callCallingYou, "started_at": gorm.Expr("COALESCE(started_at, now())"),
			"updated_at": gorm.Expr("now()"), "version": gorm.Expr("version + 1"),
		}).Error
	})
	return call, err
}

func (s *server) recordOriginationAccepted(ctx context.Context, id, job string) error {
	detail, err := json.Marshal(map[string]string{"job": job})
	if err != nil {
		return err
	}
	return s.writeORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&bridgedCall{}).Where("id = ? AND telephony_job_id = ?", id, "").Updates(map[string]any{
			"telephony_job_id": job, "status": callCallingYou, "updated_at": gorm.Expr("now()"), "version": gorm.Expr("version + 1"),
		}).Error; err != nil {
			return err
		}
		return tx.Create(&bridgedCallEventRow{CallID: id, EventType: "origination_accepted", Detail: detail}).Error
	})
}

func (s *server) markCallFailed(ctx context.Context, id, reason string) error {
	return s.writeORM.WithContext(ctx).Model(&bridgedCall{}).
		Where("id = ? AND status NOT IN ?", id, terminalCallStatuses()).Updates(map[string]any{
		"status": callFailed, "failure_code": reason, "completed_at": gorm.Expr("now()"),
		"updated_at": gorm.Expr("now()"), "version": gorm.Expr("version + 1"),
	}).Error
}

func terminalCallStatuses() []string {
	return []string{callCompleted, callCancelled, callFailed, callBusy, callNoAnswer}
}

func (s *server) markCallStage(ctx context.Context, id, status string) error {
	updates := map[string]any{
		"status": status, "answered_at": gorm.Expr("COALESCE(answered_at, now())"),
		"updated_at": gorm.Expr("now()"), "version": gorm.Expr("version + 1"),
	}
	if status == callConnected {
		updates["connected_at"] = gorm.Expr("COALESCE(connected_at, now())")
	}
	return s.writeORM.WithContext(ctx).Model(&bridgedCall{}).
		Where("id = ? AND status NOT IN ?", id, terminalCallStatuses()).Updates(updates).Error
}

func (s *server) finalizeCall(ctx context.Context, id string) error {
	return s.writeORM.WithContext(ctx).Model(&bridgedCall{}).
		Where("id = ? AND status NOT IN ?", id, terminalCallStatuses()).Updates(map[string]any{
		"status":       gorm.Expr("CASE WHEN cancellation_requested THEN ? WHEN status = ? THEN ? ELSE ? END", callCancelled, callConnected, callCompleted, callNoAnswer),
		"completed_at": gorm.Expr("now()"),
		"cancelled_at": gorm.Expr("CASE WHEN cancellation_requested THEN now() ELSE cancelled_at END"),
		"updated_at":   gorm.Expr("now()"), "version": gorm.Expr("version + 1"),
	}).Error
}

func (s *server) callReconciliationState(ctx context.Context, id string) (bridgedCall, error) {
	return s.callForOwner(ctx, id, "", true)
}
