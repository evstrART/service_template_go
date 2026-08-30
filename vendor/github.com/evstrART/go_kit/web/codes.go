package web

const (
	UnauthorizedCode         = "general_unauthorized"
	AccessDeniedCode         = "general_access_denied"
	InternalErrorCode        = "general_internal"
	BadRequestErrorCode      = "general_bad_request_error"
	ThrottlingErrorCode      = "general_throttling"
	TokenMissingCode         = "general_missing_token"
	TokenWasExpiredCode      = "general_expired_token"
	InactiveTokenCode        = "general_inactive_token"
	BadTokenCode             = "general_bad_token"
	UpdateRequiredCode       = "general_update_required"
	UnexpectedAuthSchemeCode = "general_unexpected_auth_scheme"
	ServiceNotFoundCode      = "general_service_not_found"
	ValidationErrorCode      = "go_validation"
)
