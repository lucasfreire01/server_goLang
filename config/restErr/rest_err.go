package restErr

import (
	"net/http"
)


type Resterr struct{
	Message string `json:"message"`
	Err string `json:"error`
	Code int `json: "code"`
	Causes []Causes `json:"causes"`
}

type Causes struct{
	Field string `json:"field"`
	Message string `json:"message"`
}

func (r *Resterr) Error() string{
	return r.Message
}

func NewRerstErr(message, err string, code int, causes []Causes) *Resterr{
	return &Resterr{
		Message: message,
		Err: err,
		Code: code,
		Causes: causes}
}

func NewBadRequest(message string) *Resterr{
	return &Resterr{
		Message: message,
		Err: "bad_request",
		Code: http.StatusBadRequest,}
}

func NewBadRequestValidator(message string, causes []Causes) *Resterr{
	return &Resterr{
		Message: message,
		Err: "bad_request",
		Code: http.StatusBadRequest,
		Causes: causes,}
}

func InternalServerError(message string) *Resterr{
	return &Resterr{	
		Message: message,
		Err: "Internal server error",
		Code: http.StatusInternalServerError,
	}
}

func NotPermition(message string) *Resterr{
	return &Resterr{
		Message: message,
		Err: "not_permition",
		Code: http.StatusForbidden,
	}
}

func NotFound(message string) *Resterr{
	return &Resterr{
		Message: message,
		Err: "not_found",
		Code: http.StatusNotFound,
	}
}

func Unauthorized(message string) *Resterr{
	return &Resterr{
		Message: message,
		Err: "unauthorized",
		Code: http.StatusUnauthorized,	
	}
}

func BadGetway(message string) *Resterr{
	return &Resterr{
		Message: message,
		Err: "bad_getway",
		Code: http.StatusBadGateway,
	}
}

func ServiceUnavaiable(message string) *Resterr{
	return &Resterr{
		Message: message,
		Err: "service_unavaiable",
		Code: http.StatusServiceUnavailable,
	}
}

func GetwayTimeout(message string) *Resterr{
	return &Resterr{
		Message: message,
		Err: "getway_timeout",
		Code: http.StatusGatewayTimeout,
	}
}


func TooManyRequest(message string) *Resterr{
	return &Resterr{
		Message: message,
		Err: "too_many_request",
		Code: http.StatusTooManyRequests,
	}	
}


