package nativemsg

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

const maxMessageBytes = 8 << 20

// Request is one native messaging envelope. Tools own the shape of Data.
type Request struct {
	Tool string          `json:"tool"`
	Data json.RawMessage `json:"data"`
}

type response struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// Serve reads native messaging frames from r until EOF and delivers requests
// to deliver.
func Serve(r io.Reader, w io.Writer, deliver func(Request) error) error {
	for {
		payload, err := readFrame(r)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		req, err := parseRequest(payload)
		if err == nil {
			err = deliver(req)
		}
		if err != nil {
			if writeErr := writeResponse(w, response{Error: err.Error()}); writeErr != nil {
				return writeErr
			}
			continue
		}
		if err := writeResponse(w, response{OK: true}); err != nil {
			return err
		}
	}
}

func parseRequest(payload []byte) (Request, error) {
	var req Request
	if err := json.Unmarshal(payload, &req); err != nil {
		return Request{}, fmt.Errorf("invalid message: %w", err)
	}
	if req.Tool == "" {
		return Request{}, errors.New("tool is required")
	}
	if len(req.Data) == 0 || !json.Valid(req.Data) {
		return Request{}, errors.New("data is required")
	}
	return req, nil
}

func readFrame(r io.Reader) ([]byte, error) {
	var size [4]byte
	if _, err := io.ReadFull(r, size[:]); err != nil {
		return nil, err
	}
	n := binary.LittleEndian.Uint32(size[:])
	if n == 0 || n > maxMessageBytes {
		return nil, fmt.Errorf("invalid message length %d", n)
	}
	payload := make([]byte, n)
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, err
	}
	return payload, nil
}

func writeResponse(w io.Writer, resp response) error {
	payload, err := json.Marshal(resp)
	if err != nil {
		return err
	}
	var size [4]byte
	binary.LittleEndian.PutUint32(size[:], uint32(len(payload)))
	if _, err := w.Write(size[:]); err != nil {
		return err
	}
	_, err = w.Write(payload)
	return err
}
