package utils

import "github.com/hoangviet99/vp-management-be/constant"

// APIError represents a structured error response
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// NewAPIError creates a new APIError instance
func NewAPIError(code string, message string, details string) *APIError {
	return &APIError{
		Code:    code,
		Message: message,
		Details: details,
	}
}

var mapErrorCodeToMessage = map[string]string{
	constant.ERROR_INVALID_REQUEST:     "Invalid Request",
	constant.ERROR_CREATE_FAILED:       "Create Failed",
	constant.ERROR_UPDATE_FAILED:       "Update Failed",
	constant.ERROR_DELETE_FAILED:       "Delete Failed",
	constant.ERROR_NOT_HAVE_PERMISSION: "You Don't Have Permission",
	constant.ERROR_NOT_FOUND:           "Not Found",
	constant.ERROR_INVALID_LOGIN:       "Either username or password is incorrect",
	constant.ERROR_DUPLICATE_KEY:       "Duplicate Key",
	constant.ERROR_UNAUTHORIZED:        "Unauthorized",
	constant.ERROR_NO_DATA:             "No Data Found",
}

func NewAPIErrorWithMessage(prefix, code string) *APIError {
	message, ok := mapErrorCodeToMessage[code]
	if !ok {
		message = "Internal Server Error"
	}
	return NewAPIError(prefix+code, message, "")
}

// Common error responses
var (
	// Permission
	ErrPermissionInvalidID      = NewAPIError("PM0001", "Invalid Permission ID", "")
	ErrPermissionGetID          = NewAPIError("PM0002", "Failed to get Permission", "")
	ErrPermissionListCommon     = NewAPIError("PM0003", "Failed to get List Permission", "")
	ErrPermissionListRole       = NewAPIError("PM0004", "Failed to get List Role", "")
	ErrPermissionInternalError  = NewAPIError("PM0005", "Internal Server Error", "")
	ErrPermissionDuplicateCode  = NewAPIError("PM0006", "Duplicate Permission's Code", "")
	ErrPermissionInvalidRequest = NewAPIError("PM0007", "Invalid Permission request", "")
	ErrPermissionInUse          = NewAPIError("PM0008", "Permission is in use", "")

	// Role
	ErrRoleInvalidID      = NewAPIError("RL0001", "Invalid Role ID", "")
	ErrRoleGetID          = NewAPIError("RL0002", "Failed to get Role", "")
	ErrRoleInternalError  = NewAPIError("RL0003", "Internal Server Error", "")
	ErrRoleDuplicateCode  = NewAPIError("RL0004", "Duplicate Role's Code", "")
	ErrRoleInvalidRequest = NewAPIError("RL0005", "Invalid Role request", "")

	// User
	ErrUserInvalidID         = NewAPIError("US0001", "Invalid User ID", "")
	ErrUserGetID             = NewAPIError("US0002", "Failed to get User", "")
	ErrUserInternalError     = NewAPIError("US0003", "Internal Server Error", "")
	ErrUserDuplicate         = NewAPIError("US0004", "Duplicate User's username", "")
	ErrUserInvalidRequest    = NewAPIError("US0005", "Invalid User request", "")
	ErrUserPassword          = NewAPIError("US0006", "Password and Confirm Password do not match", "")
	ErrUserPermissionFormat  = NewAPIError("US0007", "Invalid permission format", "")
	ErrUserInvalidLogin      = NewAPIError("US0008", "Either username or password is incorrect", "")
	ErrUserInvalidCredential = NewAPIError("US0009", "Invalid 2FA code", "")
	ErrUserOldPassword       = NewAPIError("US0010", "Old password is incorrect", "")

	// ReceiveSchedule
	ErrReceiveScheduleInvalidID      = NewAPIError("RS0001", "Invalid ReceiveSchedule ID", "")
	ErrReceiveScheduleGetID          = NewAPIError("RS0002", "Failed to get ReceiveSchedule", "")
	ErrReceiveScheduleInternalError  = NewAPIError("RS0003", "Internal Server Error", "")
	ErrReceiveScheduleDuplicateCode  = NewAPIError("RS0004", "Duplicate ReceiveSchedule's Code", "")
	ErrReceiveScheduleInvalidRequest = NewAPIError("RS0005", "Invalid ReceiveSchedule request", "")

	// Audit Log
	ErrAuditLogInvalidID      = NewAPIError("AL0001", "Invalid Audit Log ID", "")
	ErrAuditLogGetID          = NewAPIError("AL0002", "Failed to get Audit Log", "")
	ErrAuditLogInternalError  = NewAPIError("AL0003", "Internal Server Error", "")
	ErrAuditLogInvalidRequest = NewAPIError("AL0005", "Invalid Audit Log Request", "")

	// ReceiveTransaction
	ErrReceiveTransactionInvalidID      = NewAPIError("RT0001", "Invalid ReceiveTransaction ID", "")
	ErrReceiveTransactionGetID          = NewAPIError("RT0002", "Failed to get ReceiveTransaction", "")
	ErrReceiveTransactionInternalError  = NewAPIError("RT0003", "Internal Server Error", "")
	ErrReceiveTransactionInvalidRequest = NewAPIError("RT0004", "Invalid ReceiveTransaction request", "")

	// TruckType
	ErrTruckTypeInvalidID      = NewAPIError("TT0001", "Invalid Truck Type ID", "")
	ErrTruckTypeGetID          = NewAPIError("TT0002", "Failed to get Truck Type", "")
	ErrTruckTypeInternalError  = NewAPIError("TT0003", "Internal Server Error", "")
	ErrTruckTypeInvalidRequest = NewAPIError("TT0004", "Invalid Truck Type request", "")

	// Site
	ErrSiteInvalidID      = NewAPIError("ST0001", "Invalid Site ID", "")
	ErrSiteGetID          = NewAPIError("ST0002", "Failed to get Site", "")
	ErrSiteInternalError  = NewAPIError("ST0003", "Internal Server Error", "")
	ErrSiteInvalidRequest = NewAPIError("ST0004", "Invalid Site request", "")

	// ShippingUnitPrice
	ErrShippingUnitPriceInvalidID      = NewAPIError("SUP0001", "Invalid Shipping Unit Price ID", "")
	ErrShippingUnitPriceGetID          = NewAPIError("SUP0002", "Failed to get Shipping Unit Price", "")
	ErrShippingUnitPriceInternalError  = NewAPIError("SUP0003", "Internal Server Error", "")
	ErrShippingUnitPriceInvalidRequest = NewAPIError("SUP0004", "Invalid Shipping Unit Price request", "")

	// ShippingCarrier
	ErrShippingCarrierInvalidID      = NewAPIError("SC0001", "Invalid Shipping Carrier ID", "")
	ErrShippingCarrierGetID          = NewAPIError("SC0002", "Failed to get Shipping Carrier", "")
	ErrShippingCarrierInternalError  = NewAPIError("SC0003", "Internal Server Error", "")
	ErrShippingCarrierInvalidRequest = NewAPIError("SC0004", "Invalid Shipping Carrier request", "")

	// Place
	ErrPlaceInvalidID      = NewAPIError("PL0001", "Invalid Place ID", "")
	ErrPlaceGetID          = NewAPIError("PL0002", "Failed to get Place", "")
	ErrPlaceInternalError  = NewAPIError("PL0003", "Internal Server Error", "")
	ErrPlaceInvalidRequest = NewAPIError("PL0004", "Invalid Place request", "")

	// Location
	ErrLocationInvalidID      = NewAPIError("LC0001", "Invalid Location ID", "")
	ErrLocationGetID          = NewAPIError("LC0002", "Failed to get Location", "")
	ErrLocationInternalError  = NewAPIError("LC0003", "Internal Server Error", "")
	ErrLocationInvalidRequest = NewAPIError("LC0004", "Invalid Location request", "")

	// Item
	ErrItemInvalidID      = NewAPIError("IT0001", "Invalid Item ID", "")
	ErrItemGetID          = NewAPIError("IT0002", "Failed to get Item", "")
	ErrItemInternalError  = NewAPIError("IT0003", "Internal Server Error", "")
	ErrItemInvalidRequest = NewAPIError("IT0004", "Invalid Item request", "")

	// ItemCodeMapping
	ErrItemCodeMappingInvalidID      = NewAPIError("ICM0001", "Invalid Item Code Mapping ID", "")
	ErrItemCodeMappingGetID          = NewAPIError("ICM0002", "Failed to get Item Code Mapping", "")
	ErrItemCodeMappingInternalError  = NewAPIError("ICM0003", "Internal Server Error", "")
	ErrItemCodeMappingInvalidRequest = NewAPIError("ICM0004", "Invalid Item Code Mapping request", "")

	// ItemCategory
	ErrItemCategoryInvalidID      = NewAPIError("IC0001", "Invalid Item Category ID", "")
	ErrItemCategoryGetID          = NewAPIError("IC0002", "Failed to get Item Category", "")
	ErrItemCategoryInternalError  = NewAPIError("IC0003", "Internal Server Error", "")
	ErrItemCategoryInvalidRequest = NewAPIError("IC0004", "Invalid Item Category request", "")

	// DepartureTime
	ErrDepartureTimeInvalidID      = NewAPIError("DT0001", "Invalid Departure Time ID", "")
	ErrDepartureTimeGetID          = NewAPIError("DT0002", "Failed to get Departure Time", "")
	ErrDepartureTimeInternalError  = NewAPIError("DT0003", "Internal Server Error", "")
	ErrDepartureTimeInvalidRequest = NewAPIError("DT0004", "Invalid Departure Time request", "")
	ErrDepartureTimeDuplicateKey   = NewAPIError("DT0005", "Duplicate Departure Time Key", "")

	// Currency
	ErrCurrencyInvalidID      = NewAPIError("CR0001", "Invalid Currency ID", "")
	ErrCurrencyGetID          = NewAPIError("CR0002", "Failed to get Currency", "")
	ErrCurrencyInternalError  = NewAPIError("CR0003", "Internal Server Error", "")
	ErrCurrencyInvalidRequest = NewAPIError("CR0004", "Invalid Currency request", "")

	// Country
	ErrCountryInvalidID      = NewAPIError("CT0001", "Invalid Country ID", "")
	ErrCountryGetID          = NewAPIError("CT0002", "Failed to get Country", "")
	ErrCountryInternalError  = NewAPIError("CT0003", "Internal Server Error", "")
	ErrCountryInvalidRequest = NewAPIError("CT0004", "Invalid Country request", "")

	// BP
	ErrBPInvalidID      = NewAPIError("BP0001", "Invalid BP ID", "")
	ErrBPGetID          = NewAPIError("BP0002", "Failed to get BP", "")
	ErrBPInternalError  = NewAPIError("BP0003", "Internal Server Error", "")
	ErrBPInvalidRequest = NewAPIError("BP0004", "Invalid BP request", "")

	// Area
	ErrAreaInvalidID      = NewAPIError("AA0001", "Invalid Area ID", "")
	ErrAreaGetID          = NewAPIError("AA0002", "Failed to get Area", "")
	ErrAreaInternalError  = NewAPIError("AA0003", "Internal Server Error", "")
	ErrAreaInvalidRequest = NewAPIError("AA0004", "Invalid Area request", "")

	// ShippingSchedule
	ErrShippingScheduleInvalidID      = NewAPIError("SS0001", "Invalid shipping schedule ID", "")
	ErrShippingScheduleGetID          = NewAPIError("SS0002", "Failed to get shipping schedule", "")
	ErrShippingScheduleInternalError  = NewAPIError("SS0003", "Internal Server Error", "")
	ErrShippingScheduleInvalidRequest = NewAPIError("SS0004", "Invalid shipping schedule request", "")

	// ShippingInstruction
	ErrShippingInstructionInvalidID      = NewAPIError("SI0001", "Invalid Shipping Instruction ID", "")
	ErrShippingInstructionGetID          = NewAPIError("SI0002", "Failed to get Shipping Instruction", "")
	ErrShippingInstructionInternalError  = NewAPIError("SI0003", "Internal Server Error", "")
	ErrShippingInstructionInvalidRequest = NewAPIError("SI0004", "Invalid Shipping Instruction request", "")

	// ShippingTransaction
	ErrShippingTransactionInvalidID      = NewAPIError("ST0001", "Invalid Shipping Transaction ID", "")
	ErrShippingTransactionGetID          = NewAPIError("ST0002", "Failed to get Shipping Transaction", "")
	ErrShippingTransactionInternalError  = NewAPIError("ST0003", "Internal Server Error", "")
	ErrShippingTransactionInvalidRequest = NewAPIError("ST0004", "Invalid Shipping Transaction request", "")
	ErrShippingTransactionQueryFailed    = NewAPIError("ST0005", "Failed to query Shipping Transaction", "")
)
