package helpers

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

func stripAccents(s string) string {
	// Transformer để loại bỏ dấu (diacritics)
	t := transform.Chain(
		norm.NFD, // Phân tách ký tự thành base character và dấu (e.g., 'é' -> 'e' + '´')

		// Thay thế transform.RemoveFunc(...)
		// runes.In(unicode.Mn) tạo ra điều kiện kiểm tra (tương đương với func(r rune) bool { return unicode.Is(unicode.Mn, r) })
		// runes.Remove(...) tạo ra Transformer để loại bỏ các rune thỏa mãn điều kiện
		runes.Remove(runes.In(unicode.Mn)),

		norm.NFC, // Chuẩn hóa lại thành dạng chuẩn tắc kết hợp
	)

	// Sử dụng transform.String để áp dụng transformation
	out, _, err := transform.String(t, s)
	if err != nil {
		// Xử lý lỗi nếu cần, hoặc trả về chuỗi gốc/trống.
		// Trong trường hợp này, ta giả định lỗi hiếm xảy ra và trả về kết quả đã được chuyển đổi một phần hoặc chuỗi gốc.
		return s
	}
	return out
}

func EmailNorm(s string) string {
	return strings.ToLower(s)
}

func UsernameNorm(s string) string {
	x := strings.TrimSpace(s)
	x = strings.ToLower(x)
	x = stripAccents(x)
	// gom nhiều khoảng trắng về 1
	x = strings.Join(strings.Fields(x), " ")
	return x
}
