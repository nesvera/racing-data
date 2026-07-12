package telemetry

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestInvalidBody(t *testing.T) {
	h := Handler{service: &Service{repo: &mockRepo{err: nil}}}

	body := `{"event_id":` // intentionally broken JSON
	req := httptest.NewRequest(http.MethodPost, "/telemetry/debug", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.CreateGpsEventHandler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rr.Code, http.StatusBadRequest)
	}

	gotBody := strings.TrimSpace(rr.Body.String())
	wantBody := "Invalid request body"

	if gotBody != wantBody {
		t.Errorf("body = %s, want = %s", gotBody, wantBody)
	}

}

func TestRequestMissingField(t *testing.T) {
	h := Handler{service: &Service{repo: &mockRepo{err: nil}}}

	body := `{
"event_id": "10ba038e-48da-487b-96e8-8d32223847f4",
"device_id": "b2e7d5f0-7c6b-4b9a-a9f6-3d7c1a5e8f20",
"timestamp": "2026-07-11T14:30:00Z",
"speed": 123.11,
"latitude": "-12.120000",
"longituded": "120.550000"
}`
	req := httptest.NewRequest(http.MethodPost, "/telemetry/debug", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.CreateGpsEventHandler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rr.Code, http.StatusBadRequest)
	}

	gotBody := strings.TrimSpace(rr.Body.String())
	wantBody := "Invalid request body"

	if gotBody != wantBody {
		t.Errorf("body = %s, want = %s", gotBody, wantBody)
	}

}

func TestCreateGpsEventHandler(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name: "Empty event id",
			body: `{"device_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"timestamp":"2026-07-11T14:30:00Z",
"speed":123.11,
"latitude":"-12.12",
"longitude":"-12.12"
}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "Empty device id",
			body: `{"event_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"device_id":"",
"timestamp":"2026-07-11T14:30:00Z",
"speed":123.11,
"latitude":"-12.12",
"longitude":"-12.12"
}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "Invalid timestamp",
			body: `{"event_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"device_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"timestamp":"0001-01-01T00:00:00Z",
"speed":123.11,
"latitude":"-12.12",
"longitude":"-12.12"
}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "Negative speed",
			body: `{"event_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"device_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"timestamp":"2026-07-11T14:30:00Z",
"speed":-1,
"latitude":"-12.12",
"longitude":"-12.12"
}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "Invalid latitude value",
			body: `{"event_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"device_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"timestamp":"2026-07-11T14:30:00Z",
"speed":10,
"latitude":"middle of the ocean",
"longitude":"-12.12"
}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "Invalid latitude - value is greater than 90 degrees",
			body: `{"event_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"device_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"timestamp":"2026-07-11T14:30:00Z",
"speed":10,
"latitude":"-91.12",
"longitude":"-12.12"
}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "Invalid longitude value",
			body: `{"event_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"device_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"timestamp":"2026-07-11T14:30:00Z",
"speed":10,
"latitude":"-12.12",
"longitude":"middle of the ocean"
}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "Invalid longitude - value greater than 180 degree",
			body: `{"event_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"device_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"timestamp":"2026-07-11T14:30:00Z",
"speed":10,
"latitude":"-12.12",
"longitude":"181.00"
}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "Valid gps event",
			body: `{"event_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"device_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"timestamp":"2026-07-11T14:30:00Z",
"speed":10,
"latitude":"-12.12",
"longitude":"180.00"
}`,
			wantStatus: http.StatusCreated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := Handler{service: &Service{repo: &mockRepo{err: nil}}}

			req := httptest.NewRequest(http.MethodPost, "/telemetry/debug", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			h.CreateGpsEventHandler(rr, req)

			if rr.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body=%q", rr.Code, tt.wantStatus, rr.Body.String())
			}
		})
	}
}

func TestCreateGpsEventHandler_DatabaseErrors(t *testing.T) {
	tests := []struct {
		name       string
		mockErr    error
		wantStatus int
	}{
		{
			name:       "Device not found",
			mockErr:    ErrDeviceIdNotFound,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "Duplicate event id",
			mockErr:    ErrDuplicateEntry,
			wantStatus: http.StatusConflict,
		},
	}

	body := `{
"event_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"device_id":"10ba038e-48da-487b-96e8-8d32223847f4",
"timestamp":"2026-07-11T14:30:00Z",
"speed":10,
"latitude":"-12.12",
"longitude":"180.00"
}`

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := Handler{
				service: &Service{
					repo: &mockRepo{err: tt.mockErr},
				},
			}

			req := httptest.NewRequest(http.MethodPost, "/telemetry/debug", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			h.CreateGpsEventHandler(rr, req)

			if rr.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body=%q", rr.Code, tt.wantStatus, rr.Body.String())
			}
		})
	}
}
