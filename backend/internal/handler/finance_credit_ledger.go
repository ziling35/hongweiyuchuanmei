package handler

import (
	"net/http"
	"time"

	"yingce/backend/internal/service"

	"github.com/gin-gonic/gin"
)

func creditLedgerQuery(c *gin.Context) service.AdminCreditLedgerQuery {
	return service.AdminCreditLedgerQuery{Type: c.Query("type"), Keyword: c.Query("keyword"), From: c.Query("from"), To: c.Query("to")}
}

// registerCreditLedgerRoutes 提供后台积分流水查询与按同一筛选条件导出，用于资金核对。
func registerCreditLedgerRoutes(r *gin.RouterGroup, svc *service.Service) {
	r.GET("/admin/credit-ledger", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		page, limit, err := parsePaginationQuery(c, 20)
		if err != nil {
			fail(c, http.StatusBadRequest, err)
			return
		}
		query := creditLedgerQuery(c)
		query.Page, query.Limit = page, limit
		result, err := svc.AdminCreditLedgerPage(c.Request.Context(), user, query)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, result)
	})
	r.GET("/admin/credit-ledger/export.csv", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		data, err := svc.AdminCreditLedgerCSV(c.Request.Context(), user, creditLedgerQuery(c))
		if err != nil {
			failService(c, err)
			return
		}
		c.Header("Content-Disposition", "attachment; filename=credit-ledger-"+time.Now().UTC().Format("20060102-150405")+".csv")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Data(http.StatusOK, "text/csv; charset=utf-8", data)
	})
}
