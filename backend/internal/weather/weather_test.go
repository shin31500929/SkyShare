package weather

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestOpenMeteo_At(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/forecast" {
			http.NotFound(w, r)
			return
		}
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		// 1800000000 = 2027-01-15T08:00:00Z
		_, _ = w.Write([]byte(`{"hourly":{
			"time":[1799996400,1800000000,1800003600],
			"weather_code":[3,1,null],
			"temperature_2m":[4.24,5.06,6.0],
			"cloud_cover":[100,22.6,40]}}`))
	}))
	defer srv.Close()

	c := NewOpenMeteo(srv.URL, srv.Client())

	w, err := c.At(context.Background(), 35.68123, 139.76712, time.Unix(1800000000+20*60, 0))
	if err != nil {
		t.Fatal(err)
	}
	if w.Code != 1 || w.TemperatureC != 5.1 || w.CloudCover != 23 {
		t.Fatalf("unexpected weather: %+v", w)
	}
	for _, want := range []string{"latitude=35.6812", "longitude=139.7671", "timeformat=unixtime", "past_days=1"} {
		if !strings.Contains(gotQuery, want) {
			t.Errorf("query %q should contain %q", gotQuery, want)
		}
	}

	// null の時刻は飛ばし、30分より離れていればデータなし
	if _, err := c.At(context.Background(), 0, 0, time.Unix(1800003600, 0)); !errors.Is(err, ErrNoData) {
		t.Fatalf("expected ErrNoData, got %v", err)
	}
}

func TestOpenMeteo_ErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "rate limited", http.StatusTooManyRequests)
	}))
	defer srv.Close()

	if _, err := NewOpenMeteo(srv.URL, srv.Client()).At(context.Background(), 0, 0, time.Now()); err == nil {
		t.Fatal("expected error")
	}
}
