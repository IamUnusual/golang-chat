package utils

import (
	"time"
)

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Time    time.Time   `json:"time"`
}

func SuccessResponse(data interface{}) *Response {
	return &Response{
		Success: true,
		Data:    data,
		Time:    time.Now(),
	}
}

func ErrorResponse(error string) *Response {
	return &Response{
		Success: false,
		Error:   error,
		Time:    time.Now(),
	}
}
