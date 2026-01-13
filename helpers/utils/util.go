package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/hoangviet99/vp-management-be/contexts"
)

type JWTClaims struct {
	JWTPayload
	jwt.StandardClaims
}

type JWTPayload struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
}

func DebugJson(value interface{}) {
	fmt.Println(reflect.TypeOf(value).String())
	prettyJSON, _ := json.MarshalIndent(value, "", "    ")
	fmt.Printf("%s\n", string(prettyJSON))
}

func PtrToString(ptr *string) string {
	if ptr == nil {
		return ""
	}
	return *ptr
}
func PtrToInt64(ptr *int64) int64 {
	if ptr == nil {
		return 0
	}
	return *ptr
}
func PtrToFloat64(ptr *float64) float64 {
	if ptr == nil {
		return 0
	}
	return *ptr
}

func ReturnCustomError(c *gin.Context, sc *contexts.ServiceContext, errorPrefix, errorCode, message string, err error, httpCode ...int) {
	if err == nil {
		err = fmt.Errorf(message)
	}
	customErr := NewAPIErrorWithMessage(errorPrefix, errorCode)
	errMsg := fmt.Sprintf("%s | %s | %s", message, customErr.Message, err.Error())
	sc.Logger.Error(errMsg)
	httpStatusCode := http.StatusUnprocessableEntity
	if len(httpCode) > 0 {
		httpStatusCode = httpCode[0]
	}
	c.JSON(httpStatusCode, customErr)
}

func DebugSQL(query string, args []interface{}) {
	// Replace from high index to low index to avoid $1 matching $10 etc.
	for i := len(args); i >= 1; i-- {
		ph := fmt.Sprintf("$%d", i)
		val := args[i-1]

		var repl string
		switch v := val.(type) {
		case string:
			// escape single quotes
			repl = fmt.Sprintf("'%s'", strings.ReplaceAll(v, "'", "''"))
		case time.Time:
			// format ISO + timezone
			repl = fmt.Sprintf("'%s'", v.UTC().Format(time.RFC3339))
		case uuid.UUID:
			repl = fmt.Sprintf("'%s'", v.String())
		case []byte:
			repl = fmt.Sprintf("'%s'", strings.ReplaceAll(string(v), "'", "''"))
		default:
			// integers, floats, bools...
			repl = fmt.Sprintf("%v", v)
		}

		// Replace all occurrences of exact placeholder (after handling larger indices first)
		query = strings.ReplaceAll(query, ph, repl)
	}

	fmt.Println(query)
}
