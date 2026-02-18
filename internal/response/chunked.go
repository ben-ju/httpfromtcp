package response

import (
	"errors"
	"strconv"
)

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	size := strconv.FormatInt(int64(len(p)), 16)

	if _, err := w.conn.Write([]byte(size + "\r\n")); err != nil {
		return 0, err
	}

	n, err := w.conn.Write(p)
	if err != nil {
		return 0, err
	}

	if _, err := w.conn.Write([]byte("\r\n")); err != nil {
		return 0, err
	}

	return n, nil
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	n, err := w.conn.Write([]byte("0\r\n"))
	if err != nil {
		return 0, err
	}
	w.writerState = WRITER_STATE_TRAILERS
	return n, nil
}

func (w *Writer) WriteTrailersTerminator() (int, error) {
	if w.writerState != WRITER_STATE_TRAILERS {
		return 0, errors.New("cannot write trailers terminator in current state")
	}
	return w.conn.Write([]byte("\r\n"))
}
