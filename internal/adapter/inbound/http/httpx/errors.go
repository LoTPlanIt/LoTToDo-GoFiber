package httpx

// AppError คือ error ที่รู้ HTTP status/code แล้ว
type AppError struct {
	Status  int
	Code    string
	Message string
	Err     error
}

func (e *AppError) Error() string { return e.Code + ": " + e.Message }
func (e *AppError) Unwrap() error { return e.Err }

func NewAppError(status int, code, msg string) *AppError {
	return &AppError{Status: status, Code: code, Message: msg}
}

// ErrorMapper แต่ละ module เขียนของตัวเอง คืน false ถ้าไม่รู้จัก error นี้
type ErrorMapper func(err error) (*AppError, bool)
