package handler

import (
	"bytes"
	"mime/multipart"
)

// multipartWriter builds a multipart body for the given field and returns
// the Content-Type header value.
func multipartWriter(body *bytes.Buffer, field, filename string, content []byte) string {
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile(field, filename)
	_, _ = part.Write(content)
	_ = writer.Close()
	return writer.FormDataContentType()
}
