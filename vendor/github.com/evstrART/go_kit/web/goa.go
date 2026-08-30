package web

import (
	"github.com/go-playground/validator/v10"
)

type (
	ValidationErrorPayload struct {
		Errors []ValidationError `json:"errors"`
	}
)

func GoaOKResponse(msgCode string, statusCode int, data, meta any) Response {
	return Response{
		Status:   OK,
		MsgCode:  msgCode,
		Data:     data,
		Meta:     meta,
		httpCode: statusCode,
	}
}

func GoaErrorResponse(msgCode string, statusCode int, data, meta any) Response {
	return Response{
		Status:   ERROR,
		MsgCode:  msgCode,
		Data:     data,
		Meta:     meta,
		httpCode: statusCode,
	}
}

func (w Response) StatusCode() int {
	return w.httpCode
}

func GoaValidationErrors[T ~struct {
	Tag   string
	Field string
	Param string
}](validatorErrors validator.ValidationErrors) []*T {
	errors := make([]*T, len(validatorErrors))

	for i, err := range validatorErrors {
		errors[i] = &T{
			Tag:   err.ActualTag(),
			Field: err.Field(),
			Param: err.Param(),
		}
	}

	return errors
}
