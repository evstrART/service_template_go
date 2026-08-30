package logger

const (
	RequestIDKeyLabel = "req-id"
	TraceIDKeyLabel   = "trace-id"
	PackageIDKeyLabel = "package-id"
	UserUUIDLabel     = "user-id"
	DeviceIDLabel     = "device-id"
	SessionIDLabel    = "session-id"
	RequestTTLLabel   = "req-ttl"
	ErrorLabel        = "error"
)

func ConcatAttributes(attributes []any, newAttributes ...any) []any {
	attributes = append(attributes, newAttributes...)

	return attributes
}
