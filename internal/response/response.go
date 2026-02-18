package response

type StatusCode int

type WriterState int

const (
	OK                  StatusCode = 200
	CREATED             StatusCode = 201
	NO_CONTENT          StatusCode = 204
	BAD_REQUEST         StatusCode = 400
	NOT_FOUND           StatusCode = 404
	METHOD_NOT_ALLOWED  StatusCode = 405
	INTERNAL_ERROR      StatusCode = 500
	NOT_IMPLEMENTED     StatusCode = 501
	BAD_GATEWAY         StatusCode = 502
	SERVICE_UNAVAILABLE StatusCode = 503

	CLIENT_ERROR = BAD_REQUEST
	SERVER_ERROR = INTERNAL_ERROR
)

const (
	WRITER_STATE_STATUS_LINE WriterState = iota
	WRITER_STATE_HEADERS
	WRITER_STATE_BODY
	WRITER_STATE_TRAILERS
)
