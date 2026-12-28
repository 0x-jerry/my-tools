package nativemsg

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func frame(t *testing.T, payload string) []byte {
	t.Helper()
	var b bytes.Buffer
	var size [4]byte
	binary.LittleEndian.PutUint32(size[:], uint32(len(payload)))
	b.Write(size[:])
	b.WriteString(payload)
	return b.Bytes()
}

func responses(t *testing.T, data []byte) []response {
	t.Helper()
	var out []response
	for len(data) > 0 {
		if len(data) < 4 {
			t.Fatalf("short response header: %d bytes", len(data))
		}
		n := int(binary.LittleEndian.Uint32(data[:4]))
		data = data[4:]
		if len(data) < n {
			t.Fatalf("short response body: need %d, have %d", n, len(data))
		}
		var resp response
		if err := json.Unmarshal(data[:n], &resp); err != nil {
			t.Fatal(err)
		}
		out = append(out, resp)
		data = data[n:]
	}
	return out
}

func TestServeDeliversValidRequestsAndContinuesOnErrors(t *testing.T) {
	var in bytes.Buffer
	in.Write(frame(t, `{"tool":"vocab","data":{"action":"add","word":" apple "}}`))
	in.Write(frame(t, `{"tool":"vocab","data":{"action":"add","word":""}}`))
	in.Write(frame(t, `{"tool":"other","data":{"action":"add","word":"banana"}}`))
	in.Write(frame(t, `not json`))
	in.Write(frame(t, `{"tool":"vocab","data":{"action":"add","word":"苹果"}}`))

	var delivered []Request
	var out bytes.Buffer
	err := Serve(&in, &out, func(req Request) error {
		if req.Tool != "vocab" {
			return errors.New("unsupported tool")
		}
		var data struct {
			Action string `json:"action"`
			Word   string `json:"word"`
		}
		if err := json.Unmarshal(req.Data, &data); err != nil {
			return err
		}
		if data.Word == "" {
			return errors.New("word is empty")
		}
		delivered = append(delivered, req)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(delivered) != 2 {
		t.Fatalf("delivered = %+v", delivered)
	}
	got := responses(t, out.Bytes())
	if len(got) != 5 || !got[0].OK || got[1].OK || got[2].OK || got[3].OK || !got[4].OK {
		t.Fatalf("responses = %+v", got)
	}
	for i := 1; i < 4; i++ {
		if got[i].Error == "" {
			t.Fatalf("response %d has no error: %+v", i, got[i])
		}
	}
}

func TestServeReportsDeliveryFailure(t *testing.T) {
	var in bytes.Buffer
	in.Write(frame(t, `{"tool":"vocab","data":{"action":"add","word":"apple"}}`))
	var out bytes.Buffer
	err := Serve(&in, &out, func(Request) error { return errors.New("launch failed") })
	if err != nil {
		t.Fatal(err)
	}
	got := responses(t, out.Bytes())
	if len(got) != 1 || got[0].OK || !strings.Contains(got[0].Error, "launch failed") {
		t.Fatalf("responses = %+v", got)
	}
}

func TestServeRejectsInvalidFramesAndStopsAtEOF(t *testing.T) {
	var out bytes.Buffer
	if err := Serve(strings.NewReader(""), &out, func(Request) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Fatalf("wrote %d bytes for empty input", out.Len())
	}

	var size [4]byte
	binary.LittleEndian.PutUint32(size[:], 0)
	if err := Serve(bytes.NewReader(size[:]), &out, func(Request) error { return nil }); err == nil {
		t.Fatal("zero-length frame accepted")
	}

	in := bytes.NewBuffer(frame(t, `{"data":{}}`))
	if err := Serve(in, &out, func(Request) error { return nil }); err != nil {
		t.Fatal(err)
	}
	got := responses(t, out.Bytes())
	if len(got) != 1 || got[0].OK {
		t.Fatalf("missing tool response = %+v", got)
	}
}
