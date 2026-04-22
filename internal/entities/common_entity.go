package entities

//common failed response
const (
	MESSAGE_SUCCESS = "success"
)
const (
	// 4xx
	MESSAGE_FAILED_GET_PARAM    = "Invalid parameters"       // thiếu / sai query/path param
	MESSAGE_FAILED_BIND_BODY    = "Invalid body payload"     // JSON body không hợp lệ
	MESSAGE_FAILED_BIND_QUERY   = "Invalid query parameters" // query không hợp lệ
	MESSAGE_FAILED_BAD_REQUEST  = "Bad request"              // request không hợp lệ chung
	MESSAGE_FAILED_UNAUTHORIZED = "Unauthorized"             // thiếu/ sai token
	MESSAGE_FAILED_FORBIDDEN    = "Forbidden"                // không có quyền
	MESSAGE_FAILED_NOT_FOUND    = "Resource not found"       // tài nguyên không tồn tại
	MESSAGE_FAILED_CONFLICT     = "Conflict"                 // xung đột trạng thái
	MESSAGE_FAILED_PARSE_TIME   = "Failed to parse time"     // parse thời gian lỗi
	MESSAGE_FAILED_RATE_LIMIT   = "Too many requests"        // giới hạn tần suất
	MESSAGE_FAILED_VALIDATION   = "Validation failed"        // validate dữ liệu lỗi

	// 5xx
	MESSAGE_FAILED_INTERNAL     = "Internal server error" // lỗi server chung
	MESSAGE_FAILED_DB           = "Database error"        // lỗi truy vấn DB
	MESSAGE_FAILED_TIMEOUT      = "Request timeout"       // xử lý quá thời gian
	MESSAGE_FAILED_SERVICE_UNAV = "Service unavailable"   // dịch vụ phụ trợ down
)

// Phân trang chung (cursor theo seq hoặc time)
type PageMeta struct {
	HasMore bool   `json:"has_more"`
	Next    string `json:"next,omitempty"` // ví dụ: nextCursor (seq hoặc iso time)
}

type MessagesPage struct {
	Items []Message `json:"items"`
	Meta  PageMeta  `json:"meta"`
}

type RoomsPage struct {
	Items []RoomSummary `json:"items"`
	Meta  PageMeta      `json:"meta"`
}
