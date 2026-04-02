package utils

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// MedanpediaResponse adalah struktur dasar balasan JSON dari API Medanpedia.
// Field "data" bisa berupa array (get services) atau object (order/status),
// maka digunakan json.RawMessage agar bisa di-parse belakangan sesuai kebutuhan.
// Field "orders" khusus untuk response bulk status check.
type MedanpediaResponse struct {
	Status  bool            `json:"status"`
	Msg     string          `json:"msg"`    // Medanpedia menggunakan key "msg", bukan "message"
	Data    json.RawMessage `json:"data"`   // Untuk response single object / array
	Orders  json.RawMessage `json:"orders"` // Untuk response bulk status check
}

// CallMedanpediaAPI melakukan request HTTP POST ke endpoint Medanpedia.
// Parameter "action" menjadi bagian dari PATH URL, bukan body parameter.
// Contoh: action="services" → POST https://api.medanpedia.co.id/services
func CallMedanpediaAPI(action string, additionalParams map[string]string) (*MedanpediaResponse, error) {
	// Ambil kredensial dari environment variable (.env)
	apiID  := os.Getenv("MEDANPEDIA_API_ID")
	apiKey := os.Getenv("MEDANPEDIA_API_KEY")

	// Susun URL lengkap: base URL + action sebagai path
	// Contoh: https://api.medanpedia.co.id/order
	fullURL := "https://api.medanpedia.co.id/" + action

	// Medanpedia menggunakan format application/x-www-form-urlencoded
	data := url.Values{}
	data.Set("api_id", apiID)
	data.Set("api_key", apiKey)
	// CATATAN: "action" TIDAK dikirim sebagai parameter body,
	// karena sudah diencoding sebagai path di URL.

	// Tambahkan parameter tambahan jika ada
	// Contoh saat order: {"service": "1", "target": "url", "quantity": "100"}
	// Contoh saat status: {"id": "1107"} atau {"id": "1107,1108,1109"}
	if additionalParams != nil {
		for key, value := range additionalParams {
			data.Set(key, value)
		}
	}

	// Buat HTTP Request POST
	req, err := http.NewRequest("POST", fullURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}

	// Header wajib untuk form-urlencoded
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	// Eksekusi request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Baca seluruh response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Parse JSON ke struct MedanpediaResponse
	var mpResponse MedanpediaResponse
	if err := json.Unmarshal(body, &mpResponse); err != nil {
		return nil, err
	}

	return &mpResponse, nil
}