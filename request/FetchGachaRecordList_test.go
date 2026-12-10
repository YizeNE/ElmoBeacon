package request

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchGachaRecordListClassifiesErrors(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"","data":{"list":[{"pool_id":1,"item":1001,"time":1700000000}],"next":""}}`))
	})
	mux.HandleFunc("/unauthorized", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})
	mux.HandleFunc("/badjson", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html>gateway error</html>`))
	})
	mux.HandleFunc("/apicode", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40101,"message":"token invalid","data":null}`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	t.Run("success", func(t *testing.T) {
		data, err := FetchGachaRecordList(server.URL+"/ok", "Bearer t", "", 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(data.RecordList) != 1 || data.RecordList[0].ItemId != 1001 {
			t.Fatalf("unexpected data: %+v", data)
		}
		if IsTokenError(err) {
			t.Fatal("success should not be a token error")
		}
	})

	t.Run("http401", func(t *testing.T) {
		_, err := FetchGachaRecordList(server.URL+"/unauthorized", "Bearer t", "", 1)
		if err == nil {
			t.Fatal("expected error")
		}
		if !IsTokenError(err) {
			t.Fatalf("401 should be a token error, got %v", err)
		}
	})

	t.Run("nonJsonBody", func(t *testing.T) {
		_, err := FetchGachaRecordList(server.URL+"/badjson", "Bearer t", "", 1)
		if err == nil {
			t.Fatal("expected error")
		}
		if !IsTokenError(err) {
			t.Fatalf("non-json body should be a token error, got %v", err)
		}
	})

	t.Run("apiCode", func(t *testing.T) {
		_, err := FetchGachaRecordList(server.URL+"/apicode", "Bearer t", "", 1)
		if err == nil {
			t.Fatal("expected error")
		}
		if !IsTokenError(err) {
			t.Fatalf("api code != 0 should be a token error, got %v", err)
		}
		if err.Error() != "token invalid(Code:40101)" {
			t.Errorf("error message = %q", err.Error())
		}
	})

	t.Run("nilError", func(t *testing.T) {
		if IsTokenError(nil) {
			t.Fatal("nil should not be a token error")
		}
	})
}
