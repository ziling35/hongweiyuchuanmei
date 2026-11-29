package app

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"yingce/backend/internal/model"
	"yingce/backend/internal/repository"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newCreditLedgerTestService(t *testing.T) (*Service, *gorm.DB, *model.User, *model.User) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.CreditLedgerEntry{}); err != nil {
		t.Fatal(err)
	}
	admin := &model.User{ID: "admin-1", Username: "admin", DisplayName: "管理员", Role: model.UserRoleAdmin, Status: model.UserStatusActive}
	alice := &model.User{ID: "user-alice", Username: "alice", DisplayName: "Alice", Email: "alice@example.com", Role: model.UserRoleUser, Status: model.UserStatusActive}
	bob := &model.User{ID: "user-bob", Username: "bob", DisplayName: "Bob", Role: model.UserRoleUser, Status: model.UserStatusActive}
	for _, user := range []*model.User{admin, alice, bob} {
		if err := db.Create(user).Error; err != nil {
			t.Fatal(err)
		}
	}
	beijing := time.FixedZone("Asia/Shanghai", 8*60*60)
	entries := []model.CreditLedgerEntry{
		{ID: "ledger-1", UserID: alice.ID, AccountID: "account-alice", Type: model.CreditLedgerAdminGrant, AmountMicrocredits: 5_000_000, AvailableAfterMicrocredits: 5_000_000, Note: "活动补发", CreatedAt: time.Date(2026, 3, 1, 10, 0, 0, 0, beijing)},
		{ID: "ledger-2", UserID: alice.ID, AccountID: "account-alice", Type: model.CreditLedgerConsume, AmountMicrocredits: -2_000_000, ReservedDeltaMicrocredits: -2_000_000, AvailableAfterMicrocredits: 3_000_000, Model: "seedance", Scene: "create-page", CreatedAt: time.Date(2026, 3, 2, 10, 0, 0, 0, beijing)},
		{ID: "ledger-3", UserID: bob.ID, AccountID: "account-bob", Type: model.CreditLedgerRedeem, AmountMicrocredits: 1_000_000, AvailableAfterMicrocredits: 1_000_000, CreatedAt: time.Date(2026, 3, 3, 23, 30, 0, 0, beijing)},
		// 预授权不改变可用积分，资金核对口径里必须排除。
		{ID: "ledger-reserve", UserID: alice.ID, AccountID: "account-alice", Type: model.CreditLedgerReserve, AmountMicrocredits: 9_000_000, ReservedDeltaMicrocredits: 9_000_000, CreatedAt: time.Date(2026, 3, 2, 11, 0, 0, 0, beijing)},
		// 区间外记录不应出现。
		{ID: "ledger-outdated", UserID: bob.ID, AccountID: "account-bob", Type: model.CreditLedgerCheckinBonus, AmountMicrocredits: 300_000, AvailableAfterMicrocredits: 300_000, CreatedAt: time.Date(2026, 2, 1, 9, 0, 0, 0, beijing)},
	}
	if err := db.Create(&entries).Error; err != nil {
		t.Fatal(err)
	}
	return &Service{repo: repository.New(db), dataDir: t.TempDir()}, db, admin, alice
}

func TestAdminCreditLedgerPageFiltersByBeijingDateRange(t *testing.T) {
	svc, _, admin, _ := newCreditLedgerTestService(t)
	page, err := svc.AdminCreditLedgerPage(t.Context(), admin, AdminCreditLedgerQuery{From: "2026-03-01", To: "2026-03-03"})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 3 || len(page.Entries) != 3 {
		t.Fatalf("total = %d, entries = %d", page.Total, len(page.Entries))
	}
	if page.Summary.CreditMicrocredits != 6_000_000 || page.Summary.DebitMicrocredits != -2_000_000 || page.Summary.NetMicrocredits != 4_000_000 || page.Summary.Count != 3 {
		t.Fatalf("summary = %#v", page.Summary)
	}
	latest := page.Entries[0]
	if latest.ID != "ledger-3" || latest.CreatedAtLabel != "2026-03-03 23:30:00" || latest.UserDisplayName != "Bob" || latest.TypeLabel != "兑换码" {
		t.Fatalf("latest = %#v", latest)
	}
	if page.Entries[1].UserAccount != "alice" || page.Entries[1].UserEmail != "alice@example.com" || page.Entries[1].TypeLabel != "生成消耗" {
		t.Fatalf("second = %#v", page.Entries[1])
	}
}

func TestAdminCreditLedgerPageFiltersByTypeAndKeyword(t *testing.T) {
	svc, _, admin, _ := newCreditLedgerTestService(t)
	onlyConsume, err := svc.AdminCreditLedgerPage(t.Context(), admin, AdminCreditLedgerQuery{Type: "consume", From: "2026-03-01", To: "2026-03-03"})
	if err != nil {
		t.Fatal(err)
	}
	if onlyConsume.Total != 1 || onlyConsume.Entries[0].ID != "ledger-2" || onlyConsume.Summary.CreditMicrocredits != 0 {
		t.Fatalf("consume page = %#v", onlyConsume)
	}
	byUser, err := svc.AdminCreditLedgerPage(t.Context(), admin, AdminCreditLedgerQuery{Keyword: "alice", From: "2026-03-01", To: "2026-03-03"})
	if err != nil {
		t.Fatal(err)
	}
	if byUser.Total != 2 || byUser.Summary.Count != 2 {
		t.Fatalf("alice page = %#v", byUser)
	}
	if _, err := svc.AdminCreditLedgerPage(t.Context(), admin, AdminCreditLedgerQuery{Type: "reserve"}); err == nil {
		t.Fatal("expected invalid type to be rejected")
	}
}

func TestAdminCreditLedgerRequiresAdmin(t *testing.T) {
	svc, _, _, alice := newCreditLedgerTestService(t)
	if _, err := svc.AdminCreditLedgerPage(t.Context(), alice, AdminCreditLedgerQuery{}); err == nil {
		t.Fatal("expected non-admin to be rejected")
	}
	if _, err := svc.AdminCreditLedgerCSV(t.Context(), alice, AdminCreditLedgerQuery{}); err == nil {
		t.Fatal("expected non-admin export to be rejected")
	}
}

func TestAdminCreditLedgerCSVIncludesBOMAndExcludesReserve(t *testing.T) {
	svc, _, admin, _ := newCreditLedgerTestService(t)
	data, err := svc.AdminCreditLedgerCSV(t.Context(), admin, AdminCreditLedgerQuery{From: "2026-03-01", To: "2026-03-03"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatalf("missing BOM: %q", data[:min(len(data), 8)])
	}
	text := string(data)
	if !strings.Contains(text, "变动类型") || !strings.Contains(text, "管理员发放") || !strings.Contains(text, "2026-03-02 10:00:00") {
		t.Fatalf("csv missing expected cells:\n%s", text)
	}
	if strings.Contains(text, "ledger-reserve") || strings.Contains(text, "ledger-outdated") {
		t.Fatalf("csv leaked filtered rows:\n%s", text)
	}
}
