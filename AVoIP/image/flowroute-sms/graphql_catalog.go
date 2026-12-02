package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type catalogRow struct {
	ID            bool   `gorm:"column:id;primaryKey"`
	Configuration []byte `gorm:"column:configuration;type:jsonb"`
	Version       int64  `gorm:"column:version"`
	UpdatedBy     string `gorm:"column:updated_by"`
}

func (catalogRow) TableName() string { return "public.avoip_catalog" }

type adminAuditRow struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	Actor     string    `gorm:"column:actor"`
	Action    string    `gorm:"column:action"`
	ObjectID  string    `gorm:"column:object_id"`
	ChangedAt time.Time `gorm:"column:changed_at"`
}

func (adminAuditRow) TableName() string { return "public.avoip_admin_audit" }

type catalogUpdateResolver struct{ version string }

func (result catalogUpdateResolver) Version() string { return result.version }

var catalogRecordKeys = map[string]string{
	"providers": "id", "dids": "number", "extensions": "extension",
	"sip_users": "username", "limit_profiles": "id", "ivrs": "id",
	"audio_endpoints": "id",
}

// mutateCatalogRecord changes only one record in the versioned catalog. The
// complete candidate is still validated because routing references cross lists.
func mutateCatalogRecord(c sipCatalog, kind, id string, record *string) (sipCatalog, error) {
	key, ok := catalogRecordKeys[kind]
	if !ok || strings.TrimSpace(id) == "" {
		return c, errors.New("invalid catalog record")
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return c, err
	}
	var document map[string]json.RawMessage
	if err = json.Unmarshal(raw, &document); err != nil {
		return c, err
	}
	var items []map[string]json.RawMessage
	if len(document[kind]) > 0 {
		if err = json.Unmarshal(document[kind], &items); err != nil {
			return c, err
		}
	}
	index := -1
	for i, item := range items {
		var itemID string
		if json.Unmarshal(item[key], &itemID) == nil && itemID == id {
			index = i
			break
		}
	}
	if record == nil {
		if index < 0 {
			return c, errors.New("catalog record missing")
		}
		items = append(items[:index], items[index+1:]...)
	} else {
		var item map[string]json.RawMessage
		if len(*record) > 64<<10 || json.Unmarshal([]byte(*record), &item) != nil || item == nil {
			return c, errors.New("invalid catalog record")
		}
		var newID string
		if json.Unmarshal(item[key], &newID) != nil || newID == "" {
			return c, errors.New("invalid catalog record ID")
		}
		for i, existing := range items {
			var existingID string
			if i != index && json.Unmarshal(existing[key], &existingID) == nil && existingID == newID {
				return c, errors.New("catalog record already exists")
			}
		}
		if index < 0 {
			items = append(items, item)
		} else {
			items[index] = item
		}
	}
	document[kind], err = json.Marshal(items)
	if err != nil {
		return c, err
	}
	raw, err = json.Marshal(document)
	if err != nil {
		return c, err
	}
	var result sipCatalog
	if err = json.Unmarshal(raw, &result); err != nil {
		return c, err
	}
	if err = result.validate(); err != nil {
		return c, err
	}
	return result, nil
}

func (root *smsGraphQLResolver) UpdateCatalogRecord(ctx context.Context, args struct {
	Kind, ID, ExpectedVersion string
	Record                    *string
}) (catalogUpdateResolver, error) {
	r, ok := ctx.Value(graphqlRequestKey{}).(*http.Request)
	if !ok || !root.app.isAdmin(r) || !sameOrigin(r) {
		return catalogUpdateResolver{}, errors.New("forbidden")
	}
	expected, err := strconv.ParseInt(args.ExpectedVersion, 10, 64)
	if err != nil || expected < 0 {
		return catalogUpdateResolver{}, errors.New("invalid catalog version")
	}
	base, err := loadConfiguredCatalog()
	if err != nil || base.Source == "config" {
		return catalogUpdateResolver{}, errors.New("catalog is managed by configuration")
	}
	var updated sipCatalog
	err = root.app.writeORM.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row catalogRow
		lookup := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", true).Take(&row).Error
		if lookup != nil && !errors.Is(lookup, gorm.ErrRecordNotFound) {
			return errors.New("catalog unavailable")
		}
		if errors.Is(lookup, gorm.ErrRecordNotFound) {
			if expected != 0 {
				return errors.New("catalog changed; reload before saving")
			}
			updated = base
		} else {
			if row.Version != expected {
				return errors.New("catalog changed; reload before saving")
			}
			if json.Unmarshal(row.Configuration, &updated) != nil {
				return errors.New("invalid stored catalog")
			}
		}
		updated, err = mutateCatalogRecord(updated, args.Kind, args.ID, args.Record)
		if err != nil {
			return err
		}
		updated.Version = 0
		updated.Source = ""
		configuration, marshalErr := json.Marshal(updated)
		if marshalErr != nil {
			return marshalErr
		}
		actor := r.Header.Get("X-Authentik-Username")
		if errors.Is(lookup, gorm.ErrRecordNotFound) {
			row = catalogRow{ID: true, Configuration: configuration, Version: 1, UpdatedBy: actor}
			if err := tx.Create(&row).Error; err != nil {
				return errors.New("catalog save failed")
			}
		} else {
			result := tx.Model(&catalogRow{}).Where("id = ? AND version = ?", true, expected).Updates(map[string]any{
				"configuration": configuration, "version": expected + 1, "updated_at": gorm.Expr("now()"), "updated_by": actor,
			})
			if result.Error != nil {
				return errors.New("catalog save failed")
			}
			if result.RowsAffected != 1 {
				return errors.New("catalog changed; reload before saving")
			}
			row.Version = expected + 1
		}
		if err := tx.Create(&adminAuditRow{Actor: actor, Action: "sip_catalog_saved", ObjectID: args.Kind + "/" + args.ID}).Error; err != nil {
			return errors.New("catalog audit failed")
		}
		updated.Version = row.Version
		return nil
	})
	if err != nil {
		return catalogUpdateResolver{}, err
	}
	updated.Source = "admin"
	root.app.cacheCatalog(updated)
	return catalogUpdateResolver{version: strconv.FormatInt(updated.Version, 10)}, nil
}
