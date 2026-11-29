package repository

import (
	"strings"
	"time"

	"yingce/backend/internal/model"

	"gorm.io/gorm"
)

// AdminCreditLedgerFilter 是后台积分流水查询条件。From/Until 是半开区间 [From, Until)。
type AdminCreditLedgerFilter struct {
	Types       []model.CreditLedgerType
	Keyword     string
	From, Until time.Time
}

// adminCreditLedgerQuery 与用户钱包同一口径：预授权不改变可用积分，因此不出现在资金流水里。
func (r *Repository) adminCreditLedgerQuery(filter AdminCreditLedgerFilter) *gorm.DB {
	query := r.db.Model(&model.CreditLedgerEntry{}).Where("type <> ?", model.CreditLedgerReserve)
	if len(filter.Types) > 0 {
		query = query.Where("type IN ?", filter.Types)
	}
	if normalized := strings.TrimSpace(filter.Keyword); normalized != "" {
		like := "%" + normalized + "%"
		users := r.db.Model(&model.User{}).Select("id").Where("LOWER(username) LIKE ? OR LOWER(display_name) LIKE ? OR LOWER(email) LIKE ?", strings.ToLower(like), strings.ToLower(like), strings.ToLower(like))
		query = query.Where("user_id = ? OR user_id IN (?)", normalized, users)
	}
	if !filter.From.IsZero() {
		query = query.Where("created_at >= ?", filter.From)
	}
	if !filter.Until.IsZero() {
		query = query.Where("created_at < ?", filter.Until)
	}
	return query
}

func (r *Repository) AdminCreditLedger(filter AdminCreditLedgerFilter, limit, offset int) ([]model.CreditLedgerEntry, int64, error) {
	var total int64
	if err := r.adminCreditLedgerQuery(filter).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.CreditLedgerEntry
	err := r.adminCreditLedgerQuery(filter).Order("created_at desc, id desc").Limit(limit).Offset(offset).Find(&items).Error
	return items, total, err
}

// AdminCreditLedgerTotals 用同一筛选条件汇总加/减积分，资金核对时不必再手工加总整页。
// amount_microcredits 正数为增加、负数为扣减，SUM 按符号拆分。
func (r *Repository) AdminCreditLedgerTotals(filter AdminCreditLedgerFilter) (creditMicrocredits int64, debitMicrocredits int64, count int64, err error) {
	var row struct {
		Credit int64
		Debit  int64
		Count  int64
	}
	err = r.adminCreditLedgerQuery(filter).
		Select("COALESCE(SUM(CASE WHEN amount_microcredits > 0 THEN amount_microcredits ELSE 0 END), 0) AS credit, COALESCE(SUM(CASE WHEN amount_microcredits < 0 THEN amount_microcredits ELSE 0 END), 0) AS debit, COUNT(*) AS count").
		Scan(&row).Error
	return row.Credit, row.Debit, row.Count, err
}
