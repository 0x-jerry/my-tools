package nativemsg

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

const maxMessageBytes = 8 << 20

type Request struct {
	Tool string          `json:"tool"`
	Data json.RawMessage `json:"data"`
}

type response struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// Serve reads native messaging frames from r until EOF and delivers valid
// vocab add requests to deliver.
func Serve(r io.Reader, w io.Writer, deliver func(word string) error) error {
	for {
		payload, err := readFrame(r)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		word, err := parseVocabAdd(payload)
		if err == nil {
			err = deliver(word)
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

func parseVocabAdd(payload []byte) (string, error) {
	var req Request
	if err := json.Unmarshal(payload, &req); err != nil {
		return "", fmt.Errorf("invalid message: %w", err)
	}
	if req.Tool != "vocab" {
		return "", fmt.Errorf("unsupported tool %q", req.Tool)
	}
	var data struct {
		Action string `json:"action"`
		Word   string `json:"word"`
	}
	if err := json.Unmarshal(req.Data, &data); err != nil {
		return "", fmt.Errorf("invalid data: %w", err)
	}
	if data.Action != "add" {
		return "", fmt.Errorf("unsupported action %q", data.Action)
	}
	word := strings.TrimSpace(data.Word)
	if word == "" {
		return "", errors.New("word is empty")
	}
	return word, nil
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
