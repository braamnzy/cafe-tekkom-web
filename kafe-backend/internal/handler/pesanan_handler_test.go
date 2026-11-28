package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kafe-backend/internal/dto"
	"kafe-backend/internal/model"
	"kafe-backend/internal/service"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type pesananHandlerServiceStub struct {
	daftarFn       func(page, limit int, status string, userID uint, role string) ([]model.Pesanan, int64, error)
	detailFn       func(id, userID uint, role string) (*model.Pesanan, error)
	buatFn         func(userID uint, req dto.PesananRequest) (*model.Pesanan, error)
	updateStatusFn func(id uint, status string) (*model.Pesanan, error)
	hapusFn        func(id uint) error
}

func (s *pesananHandlerServiceStub) Daftar(page, limit int, status string, userID uint, role string) ([]model.Pesanan, int64, error) {
	if s.daftarFn != nil {
		return s.daftarFn(page, limit, status, userID, role)
	}
	return nil, 0, nil
}

func (s *pesananHandlerServiceStub) Detail(id, userID uint, role string) (*model.Pesanan, error) {
	if s.detailFn != nil {
		return s.detailFn(id, userID, role)
	}
	return nil, nil
}

func (s *pesananHandlerServiceStub) Buat(userID uint, req dto.PesananRequest) (*model.Pesanan, error) {
	if s.buatFn != nil {
		return s.buatFn(userID, req)
	}
	return nil, nil
}

func (s *pesananHandlerServiceStub) UpdateStatus(id uint, status string) (*model.Pesanan, error) {
	if s.updateStatusFn != nil {
		return s.updateStatusFn(id, status)
	}
	return nil, nil
}

func (s *pesananHandlerServiceStub) Hapus(id uint) error {
	if s.hapusFn != nil {
		return s.hapusFn(id)
	}
	return nil
}

type handlerResponse struct {
	Sukses bool              `json:"sukses"`
	Data   json.RawMessage   `json:"data"`
	Meta   *responseMeta     `json:"meta"`
	Pesan  string            `json:"pesan"`
	Errors map[string]string `json:"errors"`
}

type responseMeta struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

func newPesananHandlerTestApp(svc service.PesananService, userID uint, role string) *fiber.App {
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals("user_id", userID)
		c.Locals("role", role)
		return c.Next()
	})

	handler := NewPesananHandler(svc)
	app.Get("/pesanan", handler.DaftarPesanan)
	app.Get("/pesanan/:id", handler.DetailPesanan)
	app.Post("/pesanan", handler.BuatPesanan)
	app.Put("/pesanan/:id", handler.UpdateStatusPesanan)
	app.Delete("/pesanan/:id", handler.HapusPesanan)
	return app
}

func sendHandlerRequest(t *testing.T, app *fiber.App, method, path, body string) (*http.Response, handlerResponse) {
	t.Helper()

	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := app.Test(request)
	if err != nil {
		t.Fatalf("Fiber test request failed: %v", err)
	}

	defer response.Body.Close()
	var payload handlerResponse
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	return response, payload
}

func TestDaftarPesananReturnsPaginatedDTOs(t *testing.T) {
	var gotPage, gotLimit int
	var gotStatus, gotRole string
	var gotUserID uint
	svc := &pesananHandlerServiceStub{
		daftarFn: func(page, limit int, status string, userID uint, role string) ([]model.Pesanan, int64, error) {
			gotPage, gotLimit, gotStatus, gotUserID, gotRole = page, limit, status, userID, role
			return []model.Pesanan{{
				ID:       3,
				Subtotal: 20,
				Total:    20,
				Status:   "menunggu",
				Detail: []model.DetailPesanan{{
					MenuID:       6,
					Jumlah:       2,
					HargaSatuan:  10,
					SubtotalItem: 20,
					Menu:         &model.Menu{ID: 6, Nama: "Kopi", Harga: 10},
				}},
			}}, 14, nil
		},
	}
	app := newPesananHandlerTestApp(svc, 25, "pelanggan")

	response, payload := sendHandlerRequest(t, app, http.MethodGet, "/pesanan?page=0&limit=500&status=menunggu", "")
	if response.StatusCode != http.StatusOK || !payload.Sukses {
		t.Fatalf("expected 200 success, got status=%d payload=%+v", response.StatusCode, payload)
	}
	if gotPage != 1 || gotLimit != 100 || gotStatus != "menunggu" || gotUserID != 25 || gotRole != "pelanggan" {
		t.Fatalf("unexpected service arguments: page=%d limit=%d status=%q userID=%d role=%q", gotPage, gotLimit, gotStatus, gotUserID, gotRole)
	}
	if payload.Meta == nil || payload.Meta.Page != 1 || payload.Meta.Limit != 100 || payload.Meta.Total != 14 {
		t.Fatalf("unexpected pagination metadata: %+v", payload.Meta)
	}

	var data []dto.PesananResponse
	if err := json.Unmarshal(payload.Data, &data); err != nil {
		t.Fatalf("failed to decode order DTOs: %v", err)
	}
	if len(data) != 1 || data[0].ID != 3 || len(data[0].Detail) != 1 || data[0].Detail[0].Menu.Nama != "Kopi" {
		t.Fatalf("unexpected response data: %+v", data)
	}
}

func TestDetailPesananMapsIDAndServiceErrors(t *testing.T) {
	t.Run("invalid ID", func(t *testing.T) {
		called := false
		svc := &pesananHandlerServiceStub{
			detailFn: func(uint, uint, string) (*model.Pesanan, error) {
				called = true
				return nil, nil
			},
		}
		response, _ := sendHandlerRequest(t, newPesananHandlerTestApp(svc, 1, "pelanggan"), http.MethodGet, "/pesanan/not-a-number", "")
		if response.StatusCode != http.StatusBadRequest || called {
			t.Fatalf("expected 400 without service call, got status=%d called=%t", response.StatusCode, called)
		}
	})

	for _, test := range []struct {
		name       string
		err        error
		wantStatus int
	}{
		{name: "access denied", err: errors.New("akses ditolak"), wantStatus: http.StatusForbidden},
		{name: "not found", err: gorm.ErrRecordNotFound, wantStatus: http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			svc := &pesananHandlerServiceStub{
				detailFn: func(uint, uint, string) (*model.Pesanan, error) {
					return nil, test.err
				},
			}
			response, _ := sendHandlerRequest(t, newPesananHandlerTestApp(svc, 1, "pelanggan"), http.MethodGet, "/pesanan/4", "")
			if response.StatusCode != test.wantStatus {
				t.Fatalf("expected status %d, got %d", test.wantStatus, response.StatusCode)
			}
		})
	}
}

func TestBuatPesananValidatesAndReturnsCreatedDTO(t *testing.T) {
	t.Run("malformed body", func(t *testing.T) {
		response, _ := sendHandlerRequest(t, newPesananHandlerTestApp(&pesananHandlerServiceStub{}, 1, "pelanggan"), http.MethodPost, "/pesanan", "{")
		if response.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", response.StatusCode)
		}
	})

	t.Run("validation error", func(t *testing.T) {
		response, payload := sendHandlerRequest(t, newPesananHandlerTestApp(&pesananHandlerServiceStub{}, 1, "pelanggan"), http.MethodPost, "/pesanan", `{}`)
		if response.StatusCode != http.StatusUnprocessableEntity || payload.Errors["items"] == "" {
			t.Fatalf("expected 422 with items error, got status=%d errors=%v", response.StatusCode, payload.Errors)
		}
	})

	t.Run("created", func(t *testing.T) {
		svc := &pesananHandlerServiceStub{
			buatFn: func(userID uint, req dto.PesananRequest) (*model.Pesanan, error) {
				if userID != 8 || len(req.Items) != 1 || req.Items[0].MenuID != 3 || req.Items[0].Jumlah != 2 {
					t.Fatalf("unexpected service arguments: userID=%d req=%+v", userID, req)
				}
				return &model.Pesanan{
					ID:     12,
					Total:  40,
					Status: "menunggu",
					Detail: []model.DetailPesanan{{
						Jumlah:       2,
						HargaSatuan:  20,
						SubtotalItem: 40,
						Menu:         &model.Menu{ID: 3, Nama: "Teh", Harga: 20},
					}},
				}, nil
			},
		}
		response, payload := sendHandlerRequest(t, newPesananHandlerTestApp(svc, 8, "pelanggan"), http.MethodPost, "/pesanan", `{"items":[{"menu_id":3,"jumlah":2}]}`)
		if response.StatusCode != http.StatusCreated || !payload.Sukses {
			t.Fatalf("expected 201 success, got status=%d payload=%+v", response.StatusCode, payload)
		}
		var data dto.PesananResponse
		if err := json.Unmarshal(payload.Data, &data); err != nil {
			t.Fatalf("failed to decode created DTO: %v", err)
		}
		if data.ID != 12 || data.Status != "menunggu" || len(data.Detail) != 1 || data.Detail[0].Menu.Nama != "Teh" {
			t.Fatalf("unexpected created response: %+v", data)
		}
	})
}

func TestBuatPesananMapsBusinessErrors(t *testing.T) {
	for _, test := range []struct {
		name       string
		err        error
		wantStatus int
		wantField  string
	}{
		{name: "missing menu", err: gorm.ErrRecordNotFound, wantStatus: http.StatusNotFound},
		{name: "inactive member", err: errors.New("member tidak aktif"), wantStatus: http.StatusUnprocessableEntity, wantField: "member_id"},
		{name: "internal error", err: errors.New("database unavailable"), wantStatus: http.StatusInternalServerError},
	} {
		t.Run(test.name, func(t *testing.T) {
			svc := &pesananHandlerServiceStub{
				buatFn: func(uint, dto.PesananRequest) (*model.Pesanan, error) {
					return nil, test.err
				},
			}
			response, payload := sendHandlerRequest(t, newPesananHandlerTestApp(svc, 8, "pelanggan"), http.MethodPost, "/pesanan", `{"items":[{"menu_id":3,"jumlah":1}]}`)
			if response.StatusCode != test.wantStatus {
				t.Fatalf("expected status %d, got %d", test.wantStatus, response.StatusCode)
			}
			if test.wantField != "" && payload.Errors[test.wantField] == "" {
				t.Fatalf("expected validation error for %q, got %v", test.wantField, payload.Errors)
			}
			if test.wantStatus == http.StatusInternalServerError && payload.Pesan != "terjadi kesalahan internal" {
				t.Fatalf("unexpected internal error message: %q", payload.Pesan)
			}
		})
	}
}

func TestUpdateStatusPesananValidatesAndReturnsUpdatedDTO(t *testing.T) {
	t.Run("invalid ID", func(t *testing.T) {
		response, _ := sendHandlerRequest(t, newPesananHandlerTestApp(&pesananHandlerServiceStub{}, 1, "admin"), http.MethodPut, "/pesanan/nope", `{"status":"selesai"}`)
		if response.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", response.StatusCode)
		}
	})

	t.Run("invalid status", func(t *testing.T) {
		called := false
		svc := &pesananHandlerServiceStub{
			updateStatusFn: func(uint, string) (*model.Pesanan, error) {
				called = true
				return nil, nil
			},
		}
		response, payload := sendHandlerRequest(t, newPesananHandlerTestApp(svc, 1, "admin"), http.MethodPut, "/pesanan/3", `{"status":"dibatalkan"}`)
		if response.StatusCode != http.StatusUnprocessableEntity || payload.Errors["status"] == "" || called {
			t.Fatalf("expected 422 without service call, got status=%d errors=%v called=%t", response.StatusCode, payload.Errors, called)
		}
	})

	t.Run("updated", func(t *testing.T) {
		svc := &pesananHandlerServiceStub{
			updateStatusFn: func(id uint, status string) (*model.Pesanan, error) {
				if id != 3 || status != "diproses" {
					t.Fatalf("unexpected update args: id=%d status=%q", id, status)
				}
				return &model.Pesanan{ID: id, Status: status}, nil
			},
		}
		response, payload := sendHandlerRequest(t, newPesananHandlerTestApp(svc, 1, "admin"), http.MethodPut, "/pesanan/3", `{"status":"diproses"}`)
		if response.StatusCode != http.StatusOK || !payload.Sukses {
			t.Fatalf("expected 200 success, got status=%d payload=%+v", response.StatusCode, payload)
		}
	})

	t.Run("not found", func(t *testing.T) {
		svc := &pesananHandlerServiceStub{
			updateStatusFn: func(uint, string) (*model.Pesanan, error) {
				return nil, gorm.ErrRecordNotFound
			},
		}
		response, _ := sendHandlerRequest(t, newPesananHandlerTestApp(svc, 1, "admin"), http.MethodPut, "/pesanan/404", `{"status":"selesai"}`)
		if response.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", response.StatusCode)
		}
	})
}

func TestHapusPesananMapsIDAndServiceResults(t *testing.T) {
	t.Run("invalid ID", func(t *testing.T) {
		response, _ := sendHandlerRequest(t, newPesananHandlerTestApp(&pesananHandlerServiceStub{}, 1, "admin"), http.MethodDelete, "/pesanan/nope", "")
		if response.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", response.StatusCode)
		}
	})

	t.Run("not found", func(t *testing.T) {
		svc := &pesananHandlerServiceStub{
			hapusFn: func(uint) error { return gorm.ErrRecordNotFound },
		}
		response, _ := sendHandlerRequest(t, newPesananHandlerTestApp(svc, 1, "admin"), http.MethodDelete, "/pesanan/404", "")
		if response.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", response.StatusCode)
		}
	})

	t.Run("deleted", func(t *testing.T) {
		deletedID := uint(0)
		svc := &pesananHandlerServiceStub{
			hapusFn: func(id uint) error {
				deletedID = id
				return nil
			},
		}
		response, payload := sendHandlerRequest(t, newPesananHandlerTestApp(svc, 1, "admin"), http.MethodDelete, "/pesanan/13", "")
		if response.StatusCode != http.StatusOK || !payload.Sukses || deletedID != 13 {
			t.Fatalf("expected successful delete, status=%d payload=%+v deletedID=%d", response.StatusCode, payload, deletedID)
		}
	})
}
