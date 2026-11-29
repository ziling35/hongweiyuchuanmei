package app

import (
	"context"
	"strings"

	"yingce/backend/internal/model"
	"yingce/backend/internal/repository"
)

// adminCreditLedgerExportLimit 与支付导出同一上限：超过时要求先缩小筛选范围。
const adminCreditLedgerExportLimit = 10_000

// AdminCreditLedgerQuery 是后台积分流水查询条件。日期为北京时间自然日，闭区间。
type AdminCreditLedgerQuery struct {
	Type    string
	Keyword string
	From    string
	To      string
	Page    int
	Limit   int
}

// AdminCreditLedgerEntry 是流水行加上用户展示字段，避免后台再逐个查用户。
type AdminCreditLedgerEntry struct {
	model.CreditLedgerEntry
	TypeLabel       string `json:"typeLabel"`
	UserDisplayName string `json:"userDisplayName,omitempty"`
	UserAccount     string `json:"userAccount,omitempty"`
	UserEmail       string `json:"userEmail,omitempty"`
	// CreatedAtLabel 是北京时间文案，与导出的 CSV 完全一致，避免界面与对账表口径不同。
	CreatedAtLabel string `json:"createdAtLabel"`
}

type AdminCreditLedgerSummary struct {
	CreditMicrocredits int64 `json:"creditMicrocredits"`
	DebitMicrocredits  int64 `json:"debitMicrocredits"`
	NetMicrocredits    int64 `json:"netMicrocredits"`
	Count              int64 `json:"count"`
}

type AdminCreditLedgerPage struct {
	Entries []AdminCreditLedgerEntry `json:"entries"`
	Summary AdminCreditLedgerSummary `json:"summary"`
	Total   int64                    `json:"total"`
	Page    int                      `json:"page"`
	Limit   int                      `json:"limit"`
}

func creditLedgerTypeLabel(value model.CreditLedgerType) string {
	labels := map[model.CreditLedgerType]string{
		model.CreditLedgerRedeem:       "兑换码",
		model.CreditLedgerAdminGrant:   "管理员发放",
		model.CreditLedgerAdminAdjust:  "管理员调账",
		model.CreditLedgerConsume:      "生成消耗",
		model.CreditLedgerRefund:       "退回",
		model.CreditLedgerSignupBonus:  "注册赠送",
		model.CreditLedgerCheckinBonus: "签到赠送",
		model.CreditLedgerPaymentTopup: "充值",
		model.CreditLedgerReferral:     "邀请佣金",
		model.CreditLedgerTeamTransfer: "团队转账",
	}
	if label, ok := labels[value]; ok {
		return label
	}
	return string(value)
}

// creditLedgerFilter 把请求参数归一成仓储条件；未知类型直接拒绝，避免静默返回全部。
func (q AdminCreditLedgerQuery) filter() (repository.AdminCreditLedgerFilter, error) {
	filter := repository.AdminCreditLedgerFilter{Keyword: strings.TrimSpace(q.Keyword)}
	allowed := map[string]model.CreditLedgerType{
		string(model.CreditLedgerRedeem):       model.CreditLedgerRedeem,
		string(model.CreditLedgerAdminGrant):   model.CreditLedgerAdminGrant,
		string(model.CreditLedgerAdminAdjust):  model.CreditLedgerAdminAdjust,
		string(model.CreditLedgerConsume):      model.CreditLedgerConsume,
		string(model.CreditLedgerRefund):       model.CreditLedgerRefund,
		string(model.CreditLedgerSignupBonus):  model.CreditLedgerSignupBonus,
		string(model.CreditLedgerCheckinBonus): model.CreditLedgerCheckinBonus,
		string(model.CreditLedgerPaymentTopup): model.CreditLedgerPaymentTopup,
		string(model.CreditLedgerReferral):     model.CreditLedgerReferral,
		string(model.CreditLedgerTeamTransfer): model.CreditLedgerTeamTransfer,
	}
	for _, raw := range strings.Split(q.Type, ",") {
		value := strings.TrimSpace(raw)
		if value == "" || value == "all" {
			continue
		}
		ledgerType, ok := allowed[value]
		if !ok {
			return filter, BadAuthRequest("无效的积分流水类型")
		}
		filter.Types = append(filter.Types, ledgerType)
	}
	var err error
	filter.From, filter.Until, err = paymentDateRange(q.From, q.To)
	return filter, err
}

func adminCreditLedgerEntries(entries []model.CreditLedgerEntry, users map[string]model.User) []AdminCreditLedgerEntry {
	result := make([]AdminCreditLedgerEntry, 0, len(entries))
	for _, entry := range entries {
		row := AdminCreditLedgerEntry{CreditLedgerEntry: entry, TypeLabel: creditLedgerTypeLabel(entry.Type), CreatedAtLabel: paymentCSVTime(&entry.CreatedAt)}
		if user, ok := users[entry.UserID]; ok {
			row.UserDisplayName = user.DisplayName
			row.UserAccount = user.Username
			row.UserEmail = user.Email
		}
		result = append(result, row)
	}
	return result
}

func creditLedgerUserIDs(entries []model.CreditLedgerEntry) []string {
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		ids = append(ids, entry.UserID)
	}
	return uniqueNonEmpty(ids)
}

func (s *Service) AdminCreditLedgerPage(ctx context.Context, actor *model.User, query AdminCreditLedgerQuery) (*AdminCreditLedgerPage, error) {
	if err := s.RequireAdmin(actor); err != nil {
		return nil, err
	}
	filter, err := query.filter()
	if err != nil {
		return nil, err
	}
	page, limit := normalizeAdminPage(query.Page, query.Limit)
	entries, total, err := s.repo.WithContext(ctx).AdminCreditLedger(filter, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}
	credit, debit, count, err := s.repo.WithContext(ctx).AdminCreditLedgerTotals(filter)
	if err != nil {
		return nil, err
	}
	users, err := s.repo.WithContext(ctx).UsersByIDs(creditLedgerUserIDs(entries))
	if err != nil {
		return nil, err
	}
	return &AdminCreditLedgerPage{
		Entries: adminCreditLedgerEntries(entries, users),
		Summary: AdminCreditLedgerSummary{CreditMicrocredits: credit, DebitMicrocredits: debit, NetMicrocredits: credit + debit, Count: count},
		Total:   total,
		Page:    page,
		Limit:   limit,
	}, nil
}

func (s *Service) AdminCreditLedgerCSV(ctx context.Context, actor *model.User, query AdminCreditLedgerQuery) ([]byte, error) {
	if err := s.RequireAdmin(actor); err != nil {
		return nil, err
	}
	filter, err := query.filter()
	if err != nil {
		return nil, err
	}
	entries, _, err := s.repo.WithContext(ctx).AdminCreditLedger(filter, adminCreditLedgerExportLimit+1, 0)
	if err != nil {
		return nil, err
	}
	if err := checkPaymentExportSize(len(entries)); err != nil {
		return nil, err
	}
	users, err := s.repo.WithContext(ctx).UsersByIDs(creditLedgerUserIDs(entries))
	if err != nil {
		return nil, err
	}
	rows := make([][]string, 0, len(entries)+1)
	rows = append(rows, []string{"流水ID", "用户ID", "用户名", "显示名称", "邮箱", "变动类型", "变动积分", "变动后可用积分", "变动后预授权积分", "模型", "场景", "计费订单", "支付订单", "兑换码", "操作人", "备注", "时间（北京时间）"})
	for _, entry := range adminCreditLedgerEntries(entries, users) {
		rows = append(rows, []string{
			paymentCSVIdentifier(entry.ID),
			paymentCSVIdentifier(entry.UserID),
			entry.UserAccount,
			entry.UserDisplayName,
			entry.UserEmail,
			entry.TypeLabel,
			paymentDecimal(entry.AmountMicrocredits, 6, true),
			paymentDecimal(entry.AvailableAfterMicrocredits, 6, true),
			paymentDecimal(entry.ReservedAfterMicrocredits, 6, true),
			entry.Model,
			entry.Scene,
			paymentCSVIdentifier(entry.BillingOrderID),
			paymentCSVIdentifier(entry.PaymentOrderID),
			paymentCSVIdentifier(entry.RedeemCodeID),
			paymentCSVIdentifier(entry.ActorUserID),
			entry.Note,
			entry.CreatedAtLabel,
		})
	}
	return paymentCSV(rows)
}
