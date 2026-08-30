package contextkeys

type ctxKey string

const (
	UserIDCtx    ctxKey = "userID"
	DeviceIDCtx  ctxKey = "deviceID"
	SessionIDCtx ctxKey = "sessionID"
)
