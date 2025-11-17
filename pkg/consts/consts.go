package consts

// Exception names
const (
	ValidationException       = "ValidationException"
	UnauthorizedException     = "UnauthorizedException"
	NotFoundException         = "NotFoundException"
	DefaultServerException    = "DefaultServerException"
	InvalidParameterException = "InvalidParameterException"
	AlreadyExistsException    = "AlreadyExistsException"
)

// Error codes
const (
	ERROR_SERVER       = "SERVER_ERROR"
	ERROR_VALIDATION   = "VALIDATION_ERROR"
	ERROR_UNAUTHORIZED = "UNAUTHORIZED"
	ERROR_NOT_FOUND    = "NOT_FOUND"
	ERROR_EXISTS       = "ALREADY_EXISTS"
)

// Messages
const (
	DEFAULT            = "Something went wrong"
	VALIDATION_FAILED  = "Validation failed"
	UNAUTHORIZED       = "Unauthorized"
	NOT_FOUND          = "Resource not found"
	INVALID_PAGINATION = "Invalid pagination parameters"
	ALREADY_EXISTS     = "Resource already exists"
)
