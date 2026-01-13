package databaseService

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"reflect"
	"strings"
	"time"

	"github.com/hoangviet99/vp-management-be/constant"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// contextKey is a custom type for context keys to avoid collisions
type contextKey string

// Define constant keys
const clientUUIDKey contextKey = "client_uuid"

func SetClientUUID(ctx context.Context, clientUUID string) context.Context {
	return context.WithValue(ctx, clientUUIDKey, clientUUID)
}

func GetClientUUID(ctx context.Context) (string, bool) {
	clientUUID, ok := ctx.Value(clientUUIDKey).(string)
	return clientUUID, ok
}

type PostgresRepository[T any] struct {
	db *gorm.DB
}

func NewPostgresRepository[T any](db *gorm.DB) Repository[T] {
	return &PostgresRepository[T]{db: db}
}

// Basic CRUD Operations
func (r *PostgresRepository[T]) Create(ctx context.Context, entity *T) error {
	fmt.Println(entity)
	return r.db.WithContext(ctx).Create(entity).Error
}

func (r *PostgresRepository[T]) CreateMany(ctx context.Context, entities []T) error {
	return r.db.WithContext(ctx).Create(entities).Error
}

func (r *PostgresRepository[T]) CreateInBatches(ctx context.Context, entities []T, batchSize int) error {
	return r.db.WithContext(ctx).CreateInBatches(entities, batchSize).Error
}

func (r *PostgresRepository[T]) Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(new(T)).Where("id = ?", id).Updates(updates).Error
}

func (r *PostgresRepository[T]) Upsert(ctx context.Context, entities []T) error {
	return r.db.WithContext(ctx).Save(entities).Error
}

func (r *PostgresRepository[T]) UpsertOnConstraint(ctx context.Context, entities []T, key string, assignments map[string]interface{}) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		OnConstraint: key,                             // Specify the key for conflict
		DoUpdates:    clause.Assignments(assignments), // Columns to update
	}).Save(entities).Error
}
func getVersionSequence(table string) string {
	seqMap := map[string]string{
		"shipping_transactions": "global_version_seq_shipping_transaction",
		"receive_transactions":  "global_version_seq_receive_transaction",
		"delivery_orders":       "global_version_seq_delivery_order",
	}

	return seqMap[table] // nếu không có thì trả về empty string
}

func (r *PostgresRepository[T]) UpsertWithFields(
	ctx context.Context,
	entities []T,
	constraint string,
	conflictColumns []string,
	updateFields []string,
) error {

	db := r.db.WithContext(ctx)

	var onConflict clause.OnConflict

	// Xác định kiểu conflict
	if constraint != "" {
		onConflict = clause.OnConflict{
			OnConstraint: constraint,
		}
	} else if len(conflictColumns) > 0 {
		onConflict = clause.OnConflict{
			Columns: toClauseColumns(conflictColumns),
		}
	} else {
		return gorm.ErrInvalidData
	}
	tableName := getTableNameByStruct[T](db)
	seq := getVersionSequence(tableName)
	// Build danh sách assignments
	assignments := make(map[string]interface{})
	if len(updateFields) > 0 {
		for _, f := range updateFields {
			if f == "version" && seq != "" {
				assignments[f] = gorm.Expr(fmt.Sprintf("nextval('%s')", seq))
				continue
			}
			assignments[f] = gorm.Expr("EXCLUDED." + f)
		}
	} else {
		assignments = buildFullAssignments[T]()
	}

	onConflict.DoUpdates = clause.Assignments(assignments)

	return db.Clauses(onConflict).Save(&entities).Error
}
func buildFullAssignments[T any]() map[string]interface{} {
	var entity T
	t := reflect.TypeOf(entity)
	assignments := make(map[string]interface{})

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		gormTag := field.Tag.Get("gorm")

		if contains(gormTag, "primaryKey") || contains(gormTag, "autoIncrement") {
			continue
		}

		column := field.Tag.Get("json")
		if column == "" {
			column = field.Name
		}

		assignments[column] = clause.Column{Name: column}
	}
	return assignments
}

// Helper: chuyển []string thành []clause.Column
func toClauseColumns(cols []string) []clause.Column {
	result := make([]clause.Column, len(cols))
	for i, c := range cols {
		result[i] = clause.Column{Name: c}
	}
	return result
}

// Helper: check substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (reflect.ValueOf(s).String() == substr || reflect.ValueOf(s).String() == s)
}

// Advanced Query Operations
func (r *PostgresRepository[T]) Find(ctx context.Context, conditions map[string]interface{}, selectFields []string, limit, offset int, sort ...string) ([]T, error) {
	var entities []T
	query := r.db.WithContext(ctx)

	if len(selectFields) > 0 {
		query = query.Select(selectFields)
	}

	query = applyConditions(query, conditions)

	if limit > 0 {
		query = query.Limit(limit)
	}

	if offset > 0 {
		query = query.Offset(offset)
	}

	if len(sort) > 0 {
		multiSort := strings.Split(sort[0], ",")
		for _, sortField := range multiSort {
			sortField = strings.TrimSpace(sortField)
			isDESCSort := strings.HasPrefix(sortField, "-")
			if isDESCSort {
				field := sortField[1:]
				exists := CheckIfColumnExists(new(T), field)
				if !exists {
					continue
				}
				query = query.Order(field + " DESC")
				continue
			}

			exists := CheckIfColumnExists(new(T), sortField)
			if !exists {
				continue
			}
			query = query.Order(sortField)
		}
	}

	if exists := CheckIfColumnExists(new(T), "is_delete"); exists {
		query = query.Where("is_delete = ?", false)
	} else if exists := CheckIfColumnExists(new(T), "deleted_at"); exists {
		query = query.Where("deleted_at IS NULL")
	}

	if exists := CheckIfColumnExists(new(T), "created_at"); exists {
		query = query.Order("created_at desc")
	}

	if exists := CheckIfColumnExists(new(T), "created_date"); exists {
		query = query.Order("created_date desc")
	}

	err := query.Find(&entities).Error
	if err != nil {
		return nil, err
	}

	return entities, nil
}

// Advanced Query Operations
func (r *PostgresRepository[T]) FindWithoutClient(ctx context.Context, conditions map[string]interface{}, selectFields []string, limit, offset int, options ...clause.Expression) ([]T, error) {
	var entities []T
	query := r.db.Debug().WithContext(ctx)

	if len(selectFields) > 0 {
		query = query.Select(selectFields)
	}

	query = applyConditions(query, conditions)

	if limit > 0 {
		query = query.Limit(limit)
	}

	if offset > 0 {
		query = query.Offset(offset)
	}

	if options != nil {
		query.Clauses(options...)
	}

	query = query.Where("is_delete = ?", false)

	err := query.Order("created_at desc").Find(&entities).Error
	if err != nil {
		return nil, err
	}

	return entities, nil
}

func (r *PostgresRepository[T]) FindWithUnscoped(ctx context.Context, conditions map[string]interface{}, selectFields []string, limit, offset int, options ...clause.Expression) ([]T, error) {
	var entities []T
	query := r.db.Debug().WithContext(ctx)

	if len(selectFields) > 0 {
		query = query.Select(selectFields)
	}

	query = applyConditions(query, conditions)

	if limit > 0 {
		query = query.Limit(limit)
	}

	if offset > 0 {
		query = query.Offset(offset)
	}

	if options != nil {
		query.Clauses(options...)
	}

	if exists := CheckIfColumnExists(new(T), "created_at"); exists {
		query = query.Order("created_at desc")
	}

	if exists := CheckIfColumnExists(new(T), "created_date"); exists {
		query = query.Order("created_date desc")
	}

	err := query.Unscoped().Find(&entities).Error
	if err != nil {
		return nil, err
	}

	return entities, nil
}

func (r *PostgresRepository[T]) FindOne(ctx context.Context, conditions map[string]interface{}, selectFields []string) (*T, error) {
	var entity T
	query := r.db.WithContext(ctx)

	if len(selectFields) > 0 {
		query = query.Select(selectFields)
	}

	query = applyConditions(query, conditions)

	if exists := CheckIfColumnExists(new(T), "is_delete"); exists {
		query = query.Where("is_delete = ?", false)
	} else if exists := CheckIfColumnExists(new(T), "deleted_at"); exists {
		query = query.Where("deleted_at IS NULL")
	}

	err := query.First(&entity).Error
	if err != nil {
		return nil, err
	}
	return &entity, nil
}
func (r *PostgresRepository[T]) FindOneWithoutClient(ctx context.Context, conditions map[string]interface{}, selectFields []string, options ...clause.Expression) (*T, error) {
	var entity T
	query := r.db.WithContext(ctx)

	if len(selectFields) > 0 {
		query = query.Select(selectFields)
	}

	query = applyConditions(query, conditions)

	if options != nil {
		query.Clauses(options...)
	}

	query = query.Where("is_delete = ?", false)
	err := query.First(&entity).Error
	if err != nil {
		return nil, err
	}
	return &entity, nil
}

func (r *PostgresRepository[T]) Count(ctx context.Context, conditions map[string]interface{}) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(new(T))

	query = applyConditions(query, conditions)
	if exists := CheckIfColumnExists(new(T), "is_delete"); exists {
		query = query.Where("is_delete = ?", false)
	} else if exists := CheckIfColumnExists(new(T), "deleted_at"); exists {
		query = query.Where("deleted_at IS NULL")
	}

	err := query.Count(&count).Error
	return count, err
}

func (r *PostgresRepository[T]) CountWithJoin(ctx context.Context, conditions map[string]interface{}, joins []string) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(new(T))

	// Apply joins
	for _, join := range joins {
		query = query.Joins(join)
	}

	query = applyConditions(query, conditions)

	err := query.Count(&count).Error
	return count, err
}

func (r *PostgresRepository[T]) FindWithPreload(
	ctx context.Context,
	preloads []PreloadData,
	selectFields []string,
	conditions map[string]interface{},
	limit, offset int,
	orderBy ...interface{},
) ([]T, error) {
	var entities []T
	query := r.db.WithContext(ctx)

	if len(orderBy) > 0 {
		for _, v := range orderBy {
			query = query.Order(v)
		}
	}

	if len(selectFields) > 0 {
		query = query.Select(selectFields)
	}

	for _, preload := range preloads {
		query = query.Preload(preload.Field, preload.Args...)
	}

	query = applyConditions(query, conditions)

	if limit > 0 {
		query = query.Limit(limit)
	}

	if offset > 0 {
		query = query.Offset(offset)
	}
	if exists := CheckIfColumnExists(new(T), "is_delete"); exists {
		query = query.Where("is_delete = ?", false)
	} else if exists := CheckIfColumnExists(new(T), "deleted_at"); exists {
		query = query.Where("deleted_at IS NULL")
	}
	if exists := CheckIfColumnExists(new(T), "created_at"); exists {
		query = query.Order("created_at desc")
	}

	if exists := CheckIfColumnExists(new(T), "created_date"); exists {
		query = query.Order("created_date desc")
	}

	if exists := CheckIfColumnExists(new(T), "create_date"); exists {
		query = query.Order("create_date desc")
	}

	err := query.Find(&entities).Error
	if err != nil {
		return nil, err
	}
	return entities, nil
}

func (r *PostgresRepository[T]) UpdateFields(ctx context.Context, conditions map[string]interface{}, updates map[string]interface{}) error {
	query := r.db.WithContext(ctx).Model(new(T))

	query = applyConditions(query, conditions)

	return query.Updates(updates).Error
}

func (r *PostgresRepository[T]) DeleteWhere(ctx context.Context, conditions map[string]interface{}) error {
	query := r.db.WithContext(ctx)

	query = applyConditions(query, conditions)

	return query.Delete(new(T)).Error
}

// Add these new methods
func (r *PostgresRepository[T]) GetDB() *gorm.DB {
	return r.db
}

func (r *PostgresRepository[T]) WithTx(tx *gorm.DB) Repository[T] {
	return &PostgresRepository[T]{db: tx}
}

func applyConditions(query *gorm.DB, conditions map[string]interface{}) *gorm.DB {
	if len(conditions) > 0 {
		for key, value := range conditions {
			cleanedKey := key
			if cleanedKey == "" || cleanedKey == "OR" || cleanedKey == "AND" {
				continue
			}
			switch {
			case strings.HasSuffix(cleanedKey, constant.CONDITION_IN):
				cleanKey := strings.TrimSuffix(cleanedKey, constant.CONDITION_IN)
				query = query.Where(cleanKey+" IN ?", value)
			case strings.HasSuffix(cleanedKey, constant.CONDITION_IN_JSON):
				cleanKey := strings.TrimSuffix(cleanedKey, constant.CONDITION_IN_JSON)
				query = query.Where(cleanKey + " ? '" + value.(string) + "'")
			case strings.HasSuffix(cleanedKey, constant.CONDITION_NOT_IN):
				cleanKey := strings.TrimSuffix(cleanedKey, constant.CONDITION_NOT_IN)
				query = query.Where(cleanKey+" NOT IN ?", value)
			case strings.HasSuffix(cleanedKey, constant.CONDITION_EXIST_IN_ARRAY_OF_OBJECT):
				cleanKey := strings.TrimSuffix(cleanedKey, constant.CONDITION_EXIST_IN_ARRAY_OF_OBJECT)
				query = query.Where(cleanKey+" @> ?", value)
			case strings.HasSuffix(cleanedKey, constant.CONDITION_BETWEEN_AND):
				if rangeValues, ok := value.([]interface{}); ok && len(rangeValues) == 2 {
					cleanKey := strings.TrimSuffix(cleanedKey, constant.CONDITION_BETWEEN_AND)
					query = query.Where(cleanKey+" BETWEEN ? AND ?", rangeValues[0], rangeValues[1])
				} else if rangeValues, ok := value.([]time.Time); ok && len(rangeValues) == 2 {
					cleanKey := strings.TrimSuffix(cleanedKey, constant.CONDITION_BETWEEN_AND)
					query = query.Where(cleanKey+" BETWEEN ? AND ?", rangeValues[0], rangeValues[1])
				} else {
					log.Printf("Invalid range values for key: %s", cleanedKey)
				}
			case strings.HasSuffix(cleanedKey, constant.CONDITION_LIKE):
				cleanKey := strings.TrimSuffix(cleanedKey, constant.CONDITION_LIKE)
				query = query.Where("LOWER("+cleanKey+") LIKE ?", "%"+strings.ToLower(value.(string))+"%")
			case strings.HasSuffix(cleanedKey, constant.CONDITION_IS_NULL):
				query = query.Where(cleanedKey)
			case strings.HasSuffix(cleanedKey, constant.CONDITION_NOT_NULL):
				query = query.Where(cleanedKey)
			case strings.HasSuffix(cleanedKey, constant.CONDITION_QUERY):
				cleanedKey = strings.TrimSuffix(cleanedKey, constant.CONDITION_QUERY)
				query = query.Where(cleanedKey)
			case strings.HasSuffix(cleanedKey, constant.CONDITION_ILIKE):
				cleanKey := strings.TrimSuffix(cleanedKey, constant.CONDITION_ILIKE)
				query = query.Where("LOWER("+cleanKey+") NOT LIKE ? ESCAPE '\\'", "%"+strings.ToLower(value.(string))+"%")
			case strings.HasSuffix(cleanedKey, constant.CONDITION_ILIKE_ESCAPE):
				cleanKey := strings.TrimSuffix(cleanedKey, constant.CONDITION_ILIKE_ESCAPE)
				query = query.Where("LOWER("+cleanKey+") NOT LIKE ? ESCAPE '\\'", "%"+strings.ToLower(value.(string))+"%")
			case strings.HasSuffix(cleanedKey, constant.CONDITION_EQUAL):
				cleanKey := strings.TrimSuffix(cleanedKey, constant.CONDITION_EQUAL)
				query = query.Where(cleanKey+" = ?", value)
			case strings.HasSuffix(cleanedKey, constant.CONDITION_NOT_EQUAL):
				cleanKey := strings.TrimSuffix(cleanedKey, constant.CONDITION_NOT_EQUAL)
				query = query.Where(cleanKey+" != ?", value)
			case strings.HasSuffix(cleanedKey, constant.CONDITION_GREATER_THAN):
				cleanKey := strings.TrimSuffix(cleanedKey, constant.CONDITION_GREATER_THAN)
				query = query.Where(cleanKey+" > ?", value)
			case strings.HasSuffix(cleanedKey, constant.CONDITION_GREATER_THAN_OR_EQUAL):
				cleanKey := strings.TrimSuffix(cleanedKey, constant.CONDITION_GREATER_THAN_OR_EQUAL)
				query = query.Where(cleanKey+" >= ?", value)
			case strings.HasSuffix(cleanedKey, constant.CONDITION_LESS_THAN):
				cleanKey := strings.TrimSuffix(cleanedKey, constant.CONDITION_LESS_THAN)
				query = query.Where(cleanKey+" < ?", value)
			case strings.HasSuffix(cleanedKey, constant.CONDITION_LESS_THAN_OR_EQUAL):
				cleanKey := strings.TrimSuffix(cleanedKey, constant.CONDITION_LESS_THAN_OR_EQUAL)
				query = query.Where(cleanKey+" <= ?", value)
			default:
				query = query.Where(cleanedKey+" = ?", value)
			}
		}
	}
	if orConditions, ok := conditions["OR"].([]map[string]interface{}); ok && len(orConditions) > 0 {
		orQuery := query.Session(&gorm.Session{NewDB: true})
		for _, cond := range orConditions {
			condition := query.Session(&gorm.Session{NewDB: true})
			condition = applyConditions(condition, cond)
			orQuery = orQuery.Or(condition)
		}

		query = query.Where(orQuery)
	}
	if andConditions, ok := conditions["AND"].([]map[string]interface{}); ok && len(andConditions) > 0 {
		andQuery := query.Session(&gorm.Session{NewDB: true})
		for _, cond := range andConditions {
			condition := query.Session(&gorm.Session{NewDB: true})
			condition = applyConditions(condition, cond)
			andQuery = andQuery.Where(condition)
		}

		query = query.Where(andQuery)
	}
	return query
}

func (r *PostgresRepository[T]) First(ctx context.Context, id uuid.UUID) (*T, error) {
	conditions := map[string]interface{}{
		"is_delete": false,
	}
	var entity T

	err := r.db.WithContext(ctx).Where(conditions).First(&entity, id).Error
	if err != nil {
		return nil, err
	}

	// Convert JSON fields to structs if necessary
	if err := r.convertJSONFields(&entity); err != nil {
		return nil, fmt.Errorf("failed to convert JSON fields: %w", err)
	}

	return &entity, nil
}

func (r *PostgresRepository[T]) convertJSONFields(entity *T) error {
	// Get the type of the entity
	val := reflect.ValueOf(entity).Elem()
	typ := val.Type()

	// Iterate through the fields of the struct
	for i := 0; i < typ.NumField(); i++ {
		field := val.Field(i)
		fieldType := typ.Field(i)

		// Check if the field is of type datatypes.JSON
		if fieldType.Type == reflect.TypeOf(datatypes.JSON{}) {
			// Get the actual JSON data
			jsonData := field.Interface().(datatypes.JSON)

			// Look for a "json" tag to infer the struct field type
			tag := fieldType.Tag.Get("json")
			if tag == "" {
				return fmt.Errorf("field %s has no json tag", fieldType.Name)
			}

			// Get the field for conversion
			destField := val.FieldByName(fieldType.Name)
			if !destField.IsValid() || !destField.CanSet() {
				return fmt.Errorf("field %s is invalid or cannot be set", fieldType.Name)
			}

			// Create an instance of the field's type
			destValue := reflect.New(destField.Type()).Interface()

			// Unmarshal JSON into the field
			if err := json.Unmarshal(jsonData, destValue); err != nil {
				return fmt.Errorf("failed to unmarshal JSON for field %s: %w", fieldType.Name, err)
			}

			// Set the unmarshalled value back to the field
			destField.Set(reflect.ValueOf(destValue).Elem())
		}
	}

	return nil
}

func (r *PostgresRepository[T]) TruncateModel(ctx context.Context, tableName string) error {
	query := fmt.Sprintf("TRUNCATE TABLE %s", tableName)

	return r.db.WithContext(ctx).Exec(query).Error
}

func (r *PostgresRepository[T]) Delete(ctx context.Context, id uuid.UUID) error {
	if exists := CheckIfColumnExists(new(T), "is_delete"); exists {
		updates := map[string]interface{}{
			"is_delete":  true,
			"deleted_at": time.Now(),
		}
		return r.db.WithContext(ctx).Model(new(T)).Where("id = ?", id).Updates(updates).Error
	} else if exists := CheckIfColumnExists(new(T), "deleted_at"); exists {
		updates := map[string]interface{}{
			"deleted_at": time.Now(),
		}
		return r.db.WithContext(ctx).Model(new(T)).Where("id = ?", id).Updates(updates).Error
	}

	return r.DeleteWhere(ctx, map[string]interface{}{"id": id})
}

func (r *PostgresRepository[T]) Paginate(ctx context.Context, conditions map[string]interface{}, selectFields []string, limit, offset int, sort string) Pagination[T] {
	var entities []T
	var totalCount int64

	// Base query
	query := r.db.WithContext(ctx).Model(new(T))

	// Apply field selection
	if len(selectFields) > 0 {
		query = query.Select(selectFields)
	}

	// Apply conditions
	if len(conditions) > 0 {
		query = applyConditions(query, conditions)
	}

	if exists := CheckIfColumnExists(new(T), "is_delete"); exists {
		query = query.Where("is_delete = ?", false)
	} else if exists := CheckIfColumnExists(new(T), "deleted_at"); exists {
		query = query.Where("deleted_at IS NULL")
	}

	// Get total count before applying pagination
	countQuery := query.Session(&gorm.Session{})
	tableName := getTableNameByStruct[T](query)
	// Apply count with sub-query to ensure that the count is correct (handle .Select() case with distinct)
	countQuery.Table(fmt.Sprintf("(?) as %s", tableName), query).Count(&totalCount)

	// Apply pagination (limit and offset)
	if limit > 0 {
		query = query.Limit(limit)
	}

	if offset > 0 {
		query = query.Offset(offset)
	}

	// Apply sorting
	if sort != "" {
		multiSort := strings.Split(sort, ",")
		for _, sortField := range multiSort {
			sortField = strings.TrimSpace(sortField)
			isDESCSort := strings.HasPrefix(sortField, "-")
			if isDESCSort {
				field := sortField[1:]
				exists := CheckIfColumnExists(new(T), field)
				if !exists {
					continue
				}
				query = query.Order(field + " DESC")
				continue
			}

			exists := CheckIfColumnExistsV2(r.db.WithContext(ctx), new(T), sortField)
			if !exists {
				fmt.Println("sortField", sortField)
				continue
			}
			query = query.Order(sortField)
		}
	} else {
		if exists := CheckIfColumnExists(new(T), "created_at"); exists {
			query = query.Order("created_at desc")
		}

		if exists := CheckIfColumnExists(new(T), "created_date"); exists {
			query = query.Order("created_date desc")
		}

		if exists := CheckIfColumnExists(new(T), "create_date"); exists {
			query = query.Order("create_date desc")
		}
	}

	// Fetch paginated results
	query.Find(&entities)

	return Pagination[T]{
		Total:     totalCount,
		Items:     entities,
		Limit:     limit,
		Page:      offset/limit + 1,
		TotalPage: int(math.Ceil(float64(totalCount) / float64(limit))),
	}
}

func (r *PostgresRepository[T]) BatchUpdate(ctx context.Context, updateItems []BatchUpdateItem) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range updateItems {
			if err := tx.Model(new(T)).
				Where(item.Filter).
				Updates(item.Update).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *PostgresRepository[T]) BatchUpdateWithCustomFilter(ctx context.Context, updateItems []BatchUpdateItemWithCustomFilter) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range updateItems {
			if err := tx.Model(new(T)).
				Where(item.FilterQuery, item.FilterArgs...).
				Updates(item.Update).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func CheckIfColumnExists(entity interface{}, columnName string) bool {
	val := reflect.ValueOf(entity).Elem()
	typ := val.Type()

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.Tag.Get("json") == columnName {
			return true
		}
	}
	return false
}
func (r *PostgresRepository[T]) FindWithJoinAndPreload(ctx context.Context, conditions map[string]interface{}, selectFields []string, limit, offset int, sort *string, joins []string, preloads []PreloadData) ([]T, error) {
	var entities []T
	query := r.db.WithContext(ctx)

	if len(selectFields) > 0 {
		query = query.Select(selectFields)
	}

	// Apply joins
	for _, join := range joins {
		query = query.Joins(join)
	}

	// Apply preloads
	for _, preload := range preloads {
		query = query.Preload(preload.Field, preload.Args...)
	}

	query = applyConditions(query, conditions)

	if limit > 0 {
		query = query.Limit(limit)
	}

	if offset > 0 {
		query = query.Offset(offset)
	}

	if sort != nil {
		multiSort := strings.Split(*sort, ",")
		for _, sortField := range multiSort {
			sortField = strings.TrimSpace(sortField)
			isDESCSort := strings.HasPrefix(sortField, "-")
			if isDESCSort {
				field := sortField[1:]
				exists := CheckIfColumnExists(new(T), field)
				if !exists {
					continue
				}
				query = query.Order(field + " DESC")
				continue
			}

			exists := CheckIfColumnExists(new(T), sortField)
			if !exists {
				continue
			}
			query = query.Order(sortField)
		}
	}

	err := query.Find(&entities).Error
	if err != nil {
		return nil, err
	}

	return entities, nil
}

func getTableNameByStruct[T any](db *gorm.DB) string {
	statement := &gorm.Statement{DB: db}
	_ = statement.Parse(new(T))
	return statement.Schema.Table
}

func CheckIfColumnExistsV2(db *gorm.DB, entity interface{}, columnName string) bool {
	stmt := &gorm.Statement{DB: db}
	err := stmt.Parse(entity)
	if err != nil {
		return false
	}

	for _, field := range stmt.Schema.Fields {
		if field.DBName == columnName {
			return true
		}
	}

	return false
}

func (r *PostgresRepository[T]) FindOneWithPreload(ctx context.Context, preloads []PreloadData, conditions map[string]interface{}, selectFields []string) (*T, error) {
	var entity T
	query := r.db.WithContext(ctx)

	if len(selectFields) > 0 {
		query = query.Select(selectFields)
	}

	query = applyConditions(query, conditions)

	if exists := CheckIfColumnExists(new(T), "is_delete"); exists {
		query = query.Where("is_delete = ?", false)
	} else if exists := CheckIfColumnExists(new(T), "deleted_at"); exists {
		query = query.Where("deleted_at IS NULL")
	}

	for _, preload := range preloads {
		query = query.Preload(preload.Field, preload.Args...)
	}

	err := query.First(&entity).Error
	if err != nil {
		return nil, err
	}
	return &entity, nil
}
