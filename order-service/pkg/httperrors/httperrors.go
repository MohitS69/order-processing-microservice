package httperrors

const (
	ErrorInvalidRequest string = "Invalid request"
	ErrorUnauthorized   string = "Unauthorized"
	ErrorForbidden      string = "Forbidden"
	ErrorNotFound       string = "Not found"
	ErrorInternal       string = "Internal server error"
	ErrorOrderNotFound  string = "Order not found"
)

type HttpError struct {
	Message string `json:"error"`
	Code    int    `json:"code"`
}

func NewHttpError(err string, code int) *HttpError {
	return &HttpError{
		Message: err,
		Code:    code,
	}
}

func (e *HttpError) Error() string {
	return e.Message
}
