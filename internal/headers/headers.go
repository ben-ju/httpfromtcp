package headers

import (
	"bytes"
	"errors"
	"strconv"
	"strings"
)

type Headers map[string]string

const crlf = "\r\n"
const validTCharSpecials = "!#$%&'*+-.^_`|~"

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	idx := bytes.Index(data, []byte(crlf))
	if idx == -1 {
		return 0, false, nil
	}
	if idx == 0 {
		return 2, true, nil
	}
	headersSplit := strings.SplitN(string(data[:idx]), ":", 2)

	if len(headersSplit) < 2 {
		return 0, false, errors.New("error: field and value header not supported")
	}
	field := string(headersSplit[0])
	value := string(headersSplit[1])

	trimmedField := strings.TrimSpace(field)
	trimmedValue := strings.TrimSpace(value)

	if field != trimmedField {
		return 0, false, errors.New("error: the field-name contains whitespace")
	}
	if !isValidFieldName(trimmedField) {
		return 0, false, errors.New("error: incorrect char")
	}
	h.Set(trimmedField, trimmedValue)
	return idx + 2, false, nil
}

func isValidFieldName(field string) bool {
	if len(field) == 0 {
		return false
	}

	for _, char := range field {
		if !isValidTChar(char) {
			return false
		}
	}
	return true
}

func isValidTChar(char rune) bool {
	// ALPHA (A-Z, a-z)
	if (char >= 'A' && char <= 'Z') || (char >= 'a' && char <= 'z') {
		return true
	}
	// DIGIT (0-9)
	if char >= '0' && char <= '9' {
		return true
	}
	// Special characters
	return strings.ContainsRune(validTCharSpecials, char)
}

func NewHeaders() Headers {
	return Headers{}
}

func (h Headers) Set(key string, v string) {
	key = strings.ToLower(key)
	val, ok := h[key]
	if ok {
		h[key] = strings.Join([]string{val, v}, ", ")
		return
	}
	h[strings.ToLower(key)] = v
}

func (h Headers) Get(key string) (string, bool) {
	key = strings.ToLower(key)
	v, ok := h[key]
	return v, ok
}

func GetDefaultHeaders(contentLen int) Headers {
	h := NewHeaders()
	h.Set("content-length", strconv.Itoa(contentLen))
	h.Set("connection", "close")
	h.Set("content-type", "text/plain")
	return h
}
func (h Headers) Remove(key string) {
	key = strings.ToLower(key)
	delete(h, key)
}
