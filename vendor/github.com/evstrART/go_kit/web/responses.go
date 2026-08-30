package web

type Status string

const (
	OK    = Status("OK")
	ERROR = Status("ERROR")
)

type (
	Response struct {
		Status   Status `json:"status"`
		MsgCode  string `json:"msg_code"`
		Data     any    `json:"data,omitempty"`
		Meta     any    `json:"_meta,omitempty"`
		httpCode int    `json:"-"`
	}
)

func OKResponse(msgCode string, body, meta any) Response {
	return Response{
		Status:  OK,
		MsgCode: msgCode,
		Data:    body,
		Meta:    meta,
	}
}

func ErrorResponse(msgCode string, body, meta any) Response {
	return Response{
		Status:  ERROR,
		MsgCode: msgCode,
		Data:    body,
		Meta:    meta,
	}
}
