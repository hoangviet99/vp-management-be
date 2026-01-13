package databaseService

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// QueryOption represents a function that modifies a GORM query
type QueryOption func(*gorm.DB) *gorm.DB

type PreloadData struct {
	Field string
	Args  []interface{}
}
type Pagination[T any] struct {
	Total     int64 `json:"total"`
	Items     []T   `json:"items"`
	Limit     int   `json:"limit"`
	Page      int   `json:"page"`
	TotalPage int   `json:"total_page"`
}
type BatchUpdateItem struct {
	Filter map[string]interface{}
	Update map[string]interface{}
}
type BatchUpdateItemWithCustomFilter struct {
	FilterQuery string
	FilterArgs  []interface{}
	Update      map[string]interface{}
}

type Repository[T any] interface {
	GetDB() *gorm.DB
	WithTx(tx *gorm.DB) Repository[T]

	Create(ctx context.Context, entity *T) error
	CreateMany(ctx context.Context, entities []T) error
	Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	Upsert(ctx context.Context, entities []T) error
	UpsertOnConstraint(ctx context.Context, entities []T, key string, assignments map[string]interface{}) error
	UpsertWithFields(ctx context.Context,
		entities []T,
		constraint string,
		conflictColumns []string,
		updateFields []string) error
	Find(ctx context.Context, conditions map[string]interface{}, selectFields []string, limit, offset int, sort ...string) ([]T, error)
	FindWithoutClient(ctx context.Context, conditions map[string]interface{}, selectFields []string, limit, offset int, options ...clause.Expression) ([]T, error)
	FindWithUnscoped(ctx context.Context, conditions map[string]interface{}, selectFields []string, limit, offset int, options ...clause.Expression) ([]T, error)
	FindOne(ctx context.Context, conditions map[string]interface{}, selectFields []string) (*T, error)
	FindOneWithoutClient(ctx context.Context, conditions map[string]interface{}, selectFields []string, options ...clause.Expression) (*T, error)
	Count(ctx context.Context, conditions map[string]interface{}) (int64, error)
	CountWithJoin(ctx context.Context, conditions map[string]interface{}, joins []string) (int64, error)
	FindWithPreload(ctx context.Context, preloads []PreloadData, selectFields []string, conditions map[string]interface{}, limit, offset int, orderBy ...interface{}) ([]T, error)
	UpdateFields(ctx context.Context, conditions map[string]interface{}, updates map[string]interface{}) error
	DeleteWhere(ctx context.Context, conditions map[string]interface{}) error
	First(ctx context.Context, id uuid.UUID) (*T, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Paginate(ctx context.Context, conditions map[string]interface{}, selectFields []string, limit, offset int, sort string) Pagination[T]
	BatchUpdate(ctx context.Context, updateItems []BatchUpdateItem) error
	BatchUpdateWithCustomFilter(ctx context.Context, updateItems []BatchUpdateItemWithCustomFilter) error
	FindWithJoinAndPreload(ctx context.Context, conditions map[string]interface{}, selectFields []string, limit, offset int, sort *string, joins []string, preloads []PreloadData) ([]T, error)
	FindOneWithPreload(ctx context.Context, preloads []PreloadData, conditions map[string]interface{}, selectFields []string) (*T, error)
	TruncateModel(ctx context.Context, tableName string) error
	CreateInBatches(ctx context.Context, entities []T, batchSize int) error
}
