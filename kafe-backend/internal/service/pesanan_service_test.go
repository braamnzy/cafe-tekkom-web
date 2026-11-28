package service

import (
	"errors"
	"testing"

	"kafe-backend/internal/dto"
	"kafe-backend/internal/model"

	"gorm.io/gorm"
)

type pesananRepoStub struct {
	findAllFn         func(page, limit int, status string, userID uint, role string) ([]model.Pesanan, int64, error)
	findByIDFn        func(id uint) (*model.Pesanan, error)
	createWithDetails func(p *model.Pesanan, details []model.DetailPesanan) error
	updateStatusFn    func(id uint, status string) error
	deleteFn          func(id uint) error

	findAllArgs struct {
		page, limit int
		status      string
		userID      uint
		role        string
	}
}

func (r *pesananRepoStub) FindAll(page, limit int, status string, userID uint, role string) ([]model.Pesanan, int64, error) {
	r.findAllArgs.page = page
	r.findAllArgs.limit = limit
	r.findAllArgs.status = status
	r.findAllArgs.userID = userID
	r.findAllArgs.role = role
	if r.findAllFn != nil {
		return r.findAllFn(page, limit, status, userID, role)
	}
	return nil, 0, nil
}

func (r *pesananRepoStub) FindByID(id uint) (*model.Pesanan, error) {
	if r.findByIDFn != nil {
		return r.findByIDFn(id)
	}
	return nil, nil
}

func (r *pesananRepoStub) CreateWithDetails(p *model.Pesanan, details []model.DetailPesanan) error {
	if r.createWithDetails != nil {
		return r.createWithDetails(p, details)
	}
	return nil
}

func (r *pesananRepoStub) UpdateStatus(id uint, status string) error {
	if r.updateStatusFn != nil {
		return r.updateStatusFn(id, status)
	}
	return nil
}

func (r *pesananRepoStub) Delete(id uint) error {
	if r.deleteFn != nil {
		return r.deleteFn(id)
	}
	return nil
}

type menuRepoStub struct {
	menus     map[uint]*model.Menu
	findError error
	findCalls int
}

func (r *menuRepoStub) FindAll(int, int, string, string) ([]model.Menu, int64, error) {
	return nil, 0, nil
}

func (r *menuRepoStub) FindByID(id uint) (*model.Menu, error) {
	r.findCalls++
	if r.findError != nil {
		return nil, r.findError
	}
	return r.menus[id], nil
}

func (r *menuRepoStub) Create(*model.Menu) error { return nil }
func (r *menuRepoStub) Update(*model.Menu) error { return nil }
func (r *menuRepoStub) Delete(uint) error        { return nil }

type memberRepoStub struct {
	members   map[uint]*model.Member
	findError error
	findCalls int
}

func (r *memberRepoStub) FindAll(int, int, string, *bool) ([]model.Member, int64, error) {
	return nil, 0, nil
}

func (r *memberRepoStub) FindByID(id uint) (*model.Member, error) {
	r.findCalls++
	if r.findError != nil {
		return nil, r.findError
	}
	return r.members[id], nil
}

func (r *memberRepoStub) FindByTelepon(string) (*model.Member, error) { return nil, nil }
func (r *memberRepoStub) Create(*model.Member) error                  { return nil }
func (r *memberRepoStub) Update(*model.Member) error                  { return nil }
func (r *memberRepoStub) Delete(uint) error                           { return nil }

func newPesananServiceForTest(pesananRepo *pesananRepoStub, menuRepo *menuRepoStub, memberRepo *memberRepoStub) PesananService {
	return NewPesananService(pesananRepo, menuRepo, memberRepo)
}

func TestDaftarNormalizesPaginationAndForwardsFilters(t *testing.T) {
	repo := &pesananRepoStub{
		findAllFn: func(int, int, string, uint, string) ([]model.Pesanan, int64, error) {
			return []model.Pesanan{{ID: 1}}, 12, nil
		},
	}
	svc := newPesananServiceForTest(repo, &menuRepoStub{}, &memberRepoStub{})

	pesanans, total, err := svc.Daftar(0, 150, "menunggu", 8, "pelanggan")
	if err != nil {
		t.Fatalf("Daftar returned error: %v", err)
	}
	if len(pesanans) != 1 || total != 12 {
		t.Fatalf("unexpected result: len=%d total=%d", len(pesanans), total)
	}
	if repo.findAllArgs.page != 1 || repo.findAllArgs.limit != 100 {
		t.Fatalf("unexpected pagination forwarded: page=%d limit=%d", repo.findAllArgs.page, repo.findAllArgs.limit)
	}
	if repo.findAllArgs.status != "menunggu" || repo.findAllArgs.userID != 8 || repo.findAllArgs.role != "pelanggan" {
		t.Fatalf("unexpected filters forwarded: %+v", repo.findAllArgs)
	}

	_, _, err = svc.Daftar(3, 0, "", 2, "admin")
	if err != nil {
		t.Fatalf("Daftar with default limit returned error: %v", err)
	}
	if repo.findAllArgs.page != 3 || repo.findAllArgs.limit != 10 {
		t.Fatalf("unexpected default limit: page=%d limit=%d", repo.findAllArgs.page, repo.findAllArgs.limit)
	}
}

func TestDetailEnforcesCustomerOwnership(t *testing.T) {
	repo := &pesananRepoStub{
		findByIDFn: func(uint) (*model.Pesanan, error) {
			return &model.Pesanan{ID: 4, UserID: 21}, nil
		},
	}
	svc := newPesananServiceForTest(repo, &menuRepoStub{}, &memberRepoStub{})

	if _, err := svc.Detail(4, 22, "pelanggan"); err == nil || err.Error() != "akses ditolak" {
		t.Fatalf("expected access denied, got %v", err)
	}
	pesanan, err := svc.Detail(4, 22, "admin")
	if err != nil || pesanan == nil || pesanan.ID != 4 {
		t.Fatalf("admin should access the order: pesanan=%+v err=%v", pesanan, err)
	}
}

func TestBuatCalculatesItemsDiscountAndReloadsOrder(t *testing.T) {
	memberID := uint(5)
	menuRepo := &menuRepoStub{menus: map[uint]*model.Menu{
		1: {ID: 1, Harga: 25},
		2: {ID: 2, Harga: 10},
	}}
	memberRepo := &memberRepoStub{members: map[uint]*model.Member{
		memberID: {ID: memberID, Diskon: 15, Aktif: true},
	}}

	var savedPesanan model.Pesanan
	var savedDetails []model.DetailPesanan
	repo := &pesananRepoStub{}
	repo.createWithDetails = func(p *model.Pesanan, details []model.DetailPesanan) error {
		p.ID = 77
		savedPesanan = *p
		savedDetails = append([]model.DetailPesanan(nil), details...)
		return nil
	}
	repo.findByIDFn = func(id uint) (*model.Pesanan, error) {
		if id != 77 {
			t.Fatalf("expected re-fetch by created ID 77, got %d", id)
		}
		return &model.Pesanan{ID: id, Detail: savedDetails}, nil
	}

	svc := newPesananServiceForTest(repo, menuRepo, memberRepo)
	pesanan, err := svc.Buat(9, dto.PesananRequest{
		MemberID: &memberID,
		Items: []dto.ItemRequest{
			{MenuID: 1, Jumlah: 2},
			{MenuID: 2, Jumlah: 3},
		},
	})
	if err != nil {
		t.Fatalf("Buat returned error: %v", err)
	}
	if savedPesanan.UserID != 9 || savedPesanan.MemberID == nil || *savedPesanan.MemberID != memberID {
		t.Fatalf("unexpected order ownership/member: %+v", savedPesanan)
	}
	if savedPesanan.Subtotal != 80 || savedPesanan.DiskonPersen != 15 || savedPesanan.Total != 68 {
		t.Fatalf("unexpected calculated totals: %+v", savedPesanan)
	}
	if savedPesanan.Status != "menunggu" {
		t.Fatalf("unexpected initial status: %q", savedPesanan.Status)
	}
	if len(savedDetails) != 2 || savedDetails[0].HargaSatuan != 25 || savedDetails[0].SubtotalItem != 50 || savedDetails[1].SubtotalItem != 30 {
		t.Fatalf("unexpected details: %+v", savedDetails)
	}
	if pesanan == nil || pesanan.ID != 77 || len(pesanan.Detail) != 2 {
		t.Fatalf("expected reloaded order with details, got %+v", pesanan)
	}
}

func TestBuatWithoutMemberUsesNoDiscount(t *testing.T) {
	menuRepo := &menuRepoStub{menus: map[uint]*model.Menu{3: {ID: 3, Harga: 12.5}}}
	repo := &pesananRepoStub{
		createWithDetails: func(p *model.Pesanan, _ []model.DetailPesanan) error {
			p.ID = 10
			if p.MemberID != nil || p.DiskonPersen != 0 || p.Total != 25 {
				t.Fatalf("unexpected no-member order: %+v", p)
			}
			return nil
		},
		findByIDFn: func(id uint) (*model.Pesanan, error) {
			return &model.Pesanan{ID: id}, nil
		},
	}
	svc := newPesananServiceForTest(repo, menuRepo, &memberRepoStub{})

	_, err := svc.Buat(1, dto.PesananRequest{Items: []dto.ItemRequest{{MenuID: 3, Jumlah: 2}}})
	if err != nil {
		t.Fatalf("Buat without member returned error: %v", err)
	}
}

func TestBuatClampsMemberDiscount(t *testing.T) {
	for _, test := range []struct {
		name         string
		discount     int
		wantDiscount int
		wantTotal    float64
	}{
		{name: "below zero", discount: -5, wantDiscount: 0, wantTotal: 100},
		{name: "above one hundred", discount: 150, wantDiscount: 100, wantTotal: 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			memberID := uint(2)
			menuRepo := &menuRepoStub{menus: map[uint]*model.Menu{1: {ID: 1, Harga: 100}}}
			memberRepo := &memberRepoStub{members: map[uint]*model.Member{
				memberID: {ID: memberID, Aktif: true, Diskon: test.discount},
			}}
			repo := &pesananRepoStub{
				createWithDetails: func(p *model.Pesanan, _ []model.DetailPesanan) error {
					p.ID = 11
					if p.DiskonPersen != test.wantDiscount || p.Total != test.wantTotal {
						t.Fatalf("unexpected clamped discount: %+v", p)
					}
					return nil
				},
				findByIDFn: func(id uint) (*model.Pesanan, error) {
					return &model.Pesanan{ID: id}, nil
				},
			}
			svc := newPesananServiceForTest(repo, menuRepo, memberRepo)

			_, err := svc.Buat(1, dto.PesananRequest{
				MemberID: &memberID,
				Items:    []dto.ItemRequest{{MenuID: 1, Jumlah: 1}},
			})
			if err != nil {
				t.Fatalf("Buat returned error: %v", err)
			}
		})
	}
}

func TestBuatRejectsInvalidInputsAndInactiveMember(t *testing.T) {
	t.Run("empty items", func(t *testing.T) {
		menuRepo := &menuRepoStub{}
		svc := newPesananServiceForTest(&pesananRepoStub{}, menuRepo, &memberRepoStub{})
		if _, err := svc.Buat(1, dto.PesananRequest{}); err == nil || err.Error() != "items pesanan tidak boleh kosong" {
			t.Fatalf("expected empty-items validation error, got %v", err)
		}
		if menuRepo.findCalls != 0 {
			t.Fatalf("menu repository called for empty items")
		}
	})

	t.Run("missing menu", func(t *testing.T) {
		svc := newPesananServiceForTest(&pesananRepoStub{}, &menuRepoStub{}, &memberRepoStub{})
		_, err := svc.Buat(1, dto.PesananRequest{Items: []dto.ItemRequest{{MenuID: 99, Jumlah: 1}}})
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("expected not-found error for missing menu, got %v", err)
		}
	})

	t.Run("missing member", func(t *testing.T) {
		memberID := uint(99)
		menuRepo := &menuRepoStub{menus: map[uint]*model.Menu{1: {ID: 1, Harga: 10}}}
		svc := newPesananServiceForTest(&pesananRepoStub{}, menuRepo, &memberRepoStub{})
		_, err := svc.Buat(1, dto.PesananRequest{
			MemberID: &memberID,
			Items:    []dto.ItemRequest{{MenuID: 1, Jumlah: 1}},
		})
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("expected not-found error for missing member, got %v", err)
		}
	})

	t.Run("inactive member", func(t *testing.T) {
		memberID := uint(2)
		menuRepo := &menuRepoStub{menus: map[uint]*model.Menu{1: {ID: 1, Harga: 10}}}
		memberRepo := &memberRepoStub{members: map[uint]*model.Member{
			memberID: {ID: memberID, Aktif: false},
		}}
		svc := newPesananServiceForTest(&pesananRepoStub{}, menuRepo, memberRepo)
		_, err := svc.Buat(1, dto.PesananRequest{
			MemberID: &memberID,
			Items:    []dto.ItemRequest{{MenuID: 1, Jumlah: 1}},
		})
		if err == nil || err.Error() != "member tidak aktif" {
			t.Fatalf("expected inactive-member error, got %v", err)
		}
	})
}

func TestUpdateStatusValidatesAndUpdatesOrder(t *testing.T) {
	repo := &pesananRepoStub{
		findByIDFn: func(id uint) (*model.Pesanan, error) {
			return &model.Pesanan{ID: id, Status: "menunggu"}, nil
		},
		updateStatusFn: func(id uint, status string) error {
			if id != 5 || status != "selesai" {
				t.Fatalf("unexpected update args: id=%d status=%q", id, status)
			}
			return nil
		},
	}
	svc := newPesananServiceForTest(repo, &menuRepoStub{}, &memberRepoStub{})

	pesanan, err := svc.UpdateStatus(5, "selesai")
	if err != nil || pesanan == nil || pesanan.Status != "selesai" {
		t.Fatalf("expected updated order, pesanan=%+v err=%v", pesanan, err)
	}

	if _, err := svc.UpdateStatus(5, "dibatalkan"); err == nil || err.Error() != "status tidak valid" {
		t.Fatalf("expected invalid-status error, got %v", err)
	}
}

func TestUpdateStatusAndDeleteReturnNotFound(t *testing.T) {
	repo := &pesananRepoStub{
		findByIDFn: func(uint) (*model.Pesanan, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}
	svc := newPesananServiceForTest(repo, &menuRepoStub{}, &memberRepoStub{})

	if _, err := svc.UpdateStatus(404, "selesai"); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected not-found error updating missing order, got %v", err)
	}
	if err := svc.Hapus(404); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected not-found error deleting missing order, got %v", err)
	}
}

func TestHapusDeletesExistingOrder(t *testing.T) {
	deletedID := uint(0)
	repo := &pesananRepoStub{
		findByIDFn: func(id uint) (*model.Pesanan, error) {
			return &model.Pesanan{ID: id}, nil
		},
		deleteFn: func(id uint) error {
			deletedID = id
			return nil
		},
	}
	svc := newPesananServiceForTest(repo, &menuRepoStub{}, &memberRepoStub{})

	if err := svc.Hapus(12); err != nil {
		t.Fatalf("Hapus returned error: %v", err)
	}
	if deletedID != 12 {
		t.Fatalf("expected repository delete for ID 12, got %d", deletedID)
	}
}
