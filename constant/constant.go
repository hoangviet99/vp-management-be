package constant

const (
	DATETIME_FORMAT_REQUEST             = "2006-01-02 15:04:05 +0000 UTC"
	DB_DATE                             = "2006-01-02"
	DB_TIME                             = "15:04:05"
	DB_TIME_2                           = "15:04"
	DB_DATE_TIME                        = "2006-01-02 15:04:05"
	DB_DATE_TIME_2                      = "2006/01/02 15:04:05"
	DB_DATE_TIME_UTC                    = "2006-01-02T15:04:05.999Z"
	DB_DATE_STR                         = "060102"
	DB_DATE_STR_2                       = "2006/01/02"
	DB_DATE_STR_3                       = "02/01/2006"
	DB_DATE_STR_4                       = "02/01/2006 15:04"
	DB_DATE_STR_5                       = "02/01/06"
	DB_DATE_STR_6                       = "1/2/2006"
	DB_DATE_STR_WITHOUT_SEPERATE        = "20060102"
	DB_DATE_TIME_STR_WITHOUT_SEPERATE   = "20060102150405"
	DB_DATE_TIME_STR_WITHOUT_SEPERATE_2 = "060102150405"
	DB_DATE_TZ                          = "2006-01-02 15:04:05-07:00"

	ACTIVE   = true
	INACTIVE = false
	DELETE   = true
	UNDELETE = false

	CONDITION_NOT_IN                   = " NOT IN"
	CONDITION_IN                       = " IN"
	CONDITION_EXIST_IN_ARRAY_OF_OBJECT = " @>"
	CONDITION_BETWEEN_AND              = " BETWEEN_AND"
	CONDITION_LIKE                     = " LIKE"
	CONDITION_IS_NULL                  = " IS NULL"
	CONDITION_NOT_NULL                 = " IS NOT NULL"
	CONDITION_ILIKE                    = " NOT_LIKE"
	CONDITION_ILIKE_ESCAPE             = " NOT_LIKE ESCAPE"
	CONDITION_EQUAL                    = " EQUAL"
	CONDITION_NOT_EQUAL                = " <>"
	CONDITION_GREATER_THAN             = " GREATER_THAN"
	CONDITION_GREATER_THAN_OR_EQUAL    = " GREATER_THAN_OR_EQUAL"
	CONDITION_LESS_THAN                = " LESS_THAN"
	CONDITION_LESS_THAN_OR_EQUAL       = " LESS_THAN_OR_EQUAL"
	CONDITION_IN_JSON                  = " ?"
	CONDITION_QUERY                    = " CONDITION_QUERY"

	ERROR_PREFIX_AUTH = "AU"

	ERROR_INVALID_REQUEST     = "0001"
	ERROR_CREATE_FAILED       = "0002"
	ERROR_UPDATE_FAILED       = "0003"
	ERROR_DELETE_FAILED       = "0004"
	ERROR_NOT_FOUND           = "0005"
	ERROR_NOT_HAVE_PERMISSION = "0006"
	ERROR_INVALID_LOGIN       = "0007"
	ERROR_DUPLICATE_KEY       = "0008"
	ERROR_UNAUTHORIZED        = "0009"
	ERROR_INVALID_DATE        = "0016"
	ERROR_NO_DATA             = "0017"

	ERROR_PREFIX_DEPARTMENT = "DE"
)
