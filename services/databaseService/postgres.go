package databaseService

import (
	"fmt"
	"reflect"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm/clause"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// NewPostgresConnection creates a new PostgreSQL connection
// NewPostgresConnection creates a new PostgreSQL connection with connection pooling
func NewPostgresConnection(host, port, user, password, dbName string) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s",
		host, port, user, password, dbName)

	// Configure connection pooling
	pgConfig := postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true,
		WithoutReturning:     false,
	}

	// Open the database connection with GORM
	db, err := gorm.Open(postgres.New(pgConfig), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	registerClientIDCallback(db)
	//db = db.Debug()
	// Configure connection pool settings
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}
	// Set connection pool parameters
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}

func registerClientIDCallback(db *gorm.DB) {
	cbName := "inject_client_id"

	db.Callback().Query().Before("gorm:query").Register(cbName+"_query", injectClientIDForQuery)
	db.Callback().Create().Before("gorm:create").Register(cbName+"_create", injectClientIDForCreate)
	db.Callback().Update().Before("gorm:update").Register(cbName+"_update", injectClientIDForQuery)
	db.Callback().Delete().Before("gorm:delete").Register(cbName+"_delete", injectClientIDForQuery)
}

func injectClientIDForCreate(tx *gorm.DB) {
	ctx := tx.Statement.Context
	clientID, ok := ctx.Value("client_id").(string)
	if !ok {
		return
	}
	parsedID, err := uuid.Parse(clientID)
	if err != nil {
		tx.AddError(err)
		return
	}
	if field, ok := tx.Statement.Schema.FieldsByName["ClientId"]; ok {
		fmt.Println(tx.Statement.ReflectValue.Kind())
		if tx.Statement.ReflectValue.Kind() == reflect.Struct {
			val := field.ReflectValueOf(ctx, tx.Statement.ReflectValue)
			if val.IsZero() {
				field.Set(ctx, tx.Statement.ReflectValue, parsedID)
			}
		} else if tx.Statement.ReflectValue.Kind() == reflect.Slice {
			for i := 0; i < tx.Statement.ReflectValue.Len(); i++ {
				elem := tx.Statement.ReflectValue.Index(i)
				field.Set(ctx, elem, parsedID)
			}
		}
	}
}
func getTableName(tx *gorm.DB) string {
	if tx.Statement != nil && tx.Statement.Schema != nil {
		return tx.Statement.Schema.Table
	}
	return ""
}

func injectClientIDForQuery(tx *gorm.DB) {
	ctx := tx.Statement.Context
	clientID, ok := ctx.Value("client_id").(string)
	if !ok {
		return
	}

	if _, ok := tx.Statement.Schema.FieldsByName["ClientId"]; ok {
		field := "client_id"
		tableName := getTableName(tx)
		if tableName != "" {
			field = tableName + ".client_id"
		}
		tx.Statement.AddClause(clause.Where{
			Exprs: []clause.Expression{
				clause.Eq{Column: field, Value: clientID},
			},
		})
	}
}
