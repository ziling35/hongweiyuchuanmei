import { Alert, Button, DatePicker } from "antd";
import type { ColumnsType } from "antd/es/table";
import dayjs from "dayjs";
import { RefreshCw, RotateCcw, Search } from "lucide-react";
import { useEffect, useState } from "react";
import { useSearchParams } from "react-router";

import { Select } from "@/components/ui/base/select";
import { formatCredits } from "@/constant/credits";
import { useDebouncedValue } from "@/hooks/use-debounced-value";
import { exportAdminCreditLedger, listAdminCreditLedger, type AdminCreditLedgerEntry, type AdminCreditLedgerSummary } from "@/services/api/wallet";
import { AdminPageFrame } from "../components/admin-shell";
import { AdminSearchInput } from "../components/admin-search-input";
import { AdminDataTable, AdminExportButton, AdminStatTile, AdminTableEmpty, PaginationBar } from "../components/admin-ui";

const ledgerTypeOptions = [
    { value: "", label: "全部变动类型" },
    { value: "admin_grant", label: "管理员发放" },
    { value: "admin_adjustment", label: "管理员调账" },
    { value: "redeem", label: "兑换码" },
    { value: "payment_topup", label: "充值" },
    { value: "signup_bonus", label: "注册赠送" },
    { value: "checkin_bonus", label: "签到赠送" },
    { value: "referral_commission", label: "邀请佣金" },
    { value: "team_transfer", label: "团队转账" },
    { value: "consume", label: "生成消耗" },
    { value: "refund", label: "退回" },
];

const emptySummary: AdminCreditLedgerSummary = { creditMicrocredits: 0, debitMicrocredits: 0, netMicrocredits: 0, count: 0 };

export default function CreditLedgerPage() {
    const [searchParams, setSearchParams] = useSearchParams();
    const type = searchParams.get("type") || "";
    const keyword = searchParams.get("keyword") || "";
    const from = searchParams.get("from") || "";
    const to = searchParams.get("to") || "";
    const rawPage = Number(searchParams.get("page") || 1);
    const page = Number.isSafeInteger(rawPage) && rawPage > 0 ? rawPage : 1;
    const rawSize = Number(searchParams.get("pageSize") || 20);
    const pageSize = [20, 50, 100].includes(rawSize) ? rawSize : 20;
    const debouncedKeyword = useDebouncedValue(keyword);
    const [entries, setEntries] = useState<AdminCreditLedgerEntry[]>([]);
    const [summary, setSummary] = useState<AdminCreditLedgerSummary>(emptySummary);
    const [total, setTotal] = useState(0);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState("");
    const [retry, setRetry] = useState(0);
    const filtered = Boolean(type || keyword || from || to);
    const filters = { type: type || undefined, keyword: debouncedKeyword || undefined, from: from || undefined, to: to || undefined };

    const update = (patch: Record<string, string | number>, replace = false) => {
        const next = new URLSearchParams(searchParams);
        for (const [key, value] of Object.entries(patch)) {
            if (value === "" || (key === "page" && value === 1) || (key === "pageSize" && value === 20)) next.delete(key);
            else next.set(key, String(value));
        }
        setSearchParams(next, { replace });
    };

    const resetFilters = () => update({ type: "", keyword: "", from: "", to: "", page: 1 });

    useEffect(() => {
        const controller = new AbortController();
        setLoading(true);
        setError("");
        void listAdminCreditLedger({ ...filters, page, pageSize }, controller.signal)
            .then((data) => {
                if (controller.signal.aborted) return;
                setEntries(data.entries);
                setSummary(data.summary);
                setTotal(data.total);
                if (page > 1 && !data.entries.length) update({ page: 1 }, true);
            })
            .catch((cause) => {
                if (controller.signal.aborted) return;
                setEntries([]);
                setSummary(emptySummary);
                setTotal(0);
                setError(cause instanceof Error ? cause.message : "读取积分流水失败");
            })
            .finally(() => {
                if (!controller.signal.aborted) setLoading(false);
            });
        return () => controller.abort();
        // filters 由上面的查询参数推导，依赖已逐项列出。
    }, [debouncedKeyword, type, from, to, page, pageSize, retry]);

    const columns: ColumnsType<AdminCreditLedgerEntry> = [
        { title: "时间（北京时间）", dataIndex: "createdAtLabel", width: 170 },
        {
            title: "用户 / 账号",
            width: 210,
            render: (_, entry) => (
                <div className="min-w-0">
                    <div className="truncate font-medium">{entry.userDisplayName || entry.userAccount || "未关联用户"}</div>
                    <div className="truncate text-xs text-foreground/50">{entry.userAccount ? `@${entry.userAccount}` : entry.userId}</div>
                </div>
            ),
        },
        { title: "变动类型", dataIndex: "typeLabel", width: 120 },
        {
            title: "变动积分",
            width: 140,
            align: "right",
            render: (_, entry) => (
                <span className="font-medium tabular-nums">
                    {entry.amountMicrocredits > 0 ? "+" : ""}
                    {formatCredits(entry.amountMicrocredits)}
                </span>
            ),
        },
        { title: "变动后可用", width: 130, align: "right", render: (_, entry) => <span className="tabular-nums">{formatCredits(entry.availableAfterMicrocredits)}</span> },
        {
            title: "模型 / 场景",
            width: 190,
            render: (_, entry) =>
                entry.model || entry.scene ? (
                    <div className="min-w-0">
                        <div className="truncate">{entry.model || "—"}</div>
                        <div className="truncate text-xs text-foreground/50">{entry.scene || ""}</div>
                    </div>
                ) : (
                    <span className="text-foreground/35">—</span>
                ),
        },
        {
            title: "关联单据",
            width: 210,
            render: (_, entry) => {
                const links = [
                    entry.billingOrderId ? `计费 ${entry.billingOrderId}` : "",
                    entry.paymentOrderId ? `支付 ${entry.paymentOrderId}` : "",
                    entry.redeemCodeId ? `兑换码 ${entry.redeemCodeId}` : "",
                    entry.actorUserId ? `操作人 ${entry.actorUserId}` : "",
                ].filter(Boolean);
                if (!links.length) return <span className="text-foreground/35">—</span>;
                return (
                    <div className="space-y-0.5 text-xs">
                        {links.map((link) => (
                            <div key={link} className="truncate font-mono" title={link}>
                                {link}
                            </div>
                        ))}
                    </div>
                );
            },
        },
        { title: "备注", dataIndex: "note", width: 240, render: (value: string) => <span className="line-clamp-2">{value || "—"}</span> },
    ];

    return (
        <AdminPageFrame
            title="积分流水"
            description="按北京时间自然日查询积分增加与扣减 · 导出 CSV 与页面口径一致，便于资金核对"
            actions={
                <>
                    <AdminExportButton exportFile={() => exportAdminCreditLedger(filters)} fileName={() => `credit-ledger-${from || "all"}-${to || "all"}.csv`} label="导出 CSV" successMessage="已导出当前筛选条件下的积分流水" />
                    <Button icon={<RefreshCw className="size-4" />} loading={loading} onClick={() => setRetry((value) => value + 1)}>
                        刷新
                    </Button>
                </>
            }
        >
            {error ? (
                <Alert
                    type="error"
                    showIcon
                    title="积分流水读取失败"
                    description={error}
                    action={
                        <Button size="small" onClick={() => setRetry((value) => value + 1)}>
                            重试
                        </Button>
                    }
                />
            ) : null}
            <div className="mb-3 grid grid-cols-2 gap-2 lg:grid-cols-4" aria-label="当前筛选范围内的积分汇总">
                <AdminStatTile label="加积分" value={`+${formatCredits(summary.creditMicrocredits)}`} detail="所选范围内全部增加" />
                <AdminStatTile label="扣减积分" value={`-${formatCredits(Math.abs(summary.debitMicrocredits))}`} detail="所选范围内全部扣减" />
                <AdminStatTile label="净变动" value={formatCredits(summary.netMicrocredits)} detail="增加减扣减" />
                <AdminStatTile label="记录数" value={`${summary.count}`} detail="条流水" />
            </div>
            <AdminDataTable<AdminCreditLedgerEntry>
                onReset={resetFilters}
                toolbar={
                    <div className="flex flex-wrap items-center gap-2">
                        <AdminSearchInput
                            allowClear
                            className="min-w-[220px]"
                            prefix={<Search className="size-4 text-foreground/40" />}
                            value={keyword}
                            placeholder="搜索用户昵称、账号、邮箱或 ID"
                            aria-label="搜索积分流水用户"
                            onValueChange={(value) => update({ keyword: value, page: 1 }, true)}
                        />
                        <Select ariaLabel="变动类型" value={type} options={ledgerTypeOptions} onChange={(value) => update({ type: value, page: 1 })} />
                        <DatePicker.RangePicker
                            format="YYYY-MM-DD"
                            allowEmpty={[true, true]}
                            presets={[
                                { label: "今天", value: [dayjs(), dayjs()] },
                                { label: "近 7 天", value: [dayjs().subtract(6, "day"), dayjs()] },
                                { label: "近 30 天", value: [dayjs().subtract(29, "day"), dayjs()] },
                                { label: "本月", value: [dayjs().startOf("month"), dayjs()] },
                            ]}
                            aria-label="积分流水时间范围"
                            value={[from && dayjs(from).isValid() ? dayjs(from) : null, to && dayjs(to).isValid() ? dayjs(to) : null]}
                            placeholder={["开始日期", "结束日期"]}
                            onChange={(dates) => update({ from: dates?.[0]?.format("YYYY-MM-DD") || "", to: dates?.[1]?.format("YYYY-MM-DD") || "", page: 1 })}
                        />
                        <Button type="text" disabled={!filtered} title={filtered ? "清除全部筛选条件" : "当前未应用筛选"} icon={<RotateCcw className="size-3.5" />} onClick={resetFilters}>
                            重置
                        </Button>
                    </div>
                }
                empty={
                    error ? (
                        <AdminTableEmpty title="积分流水暂时无法读取" description="请重试，当前未展示查询结果。" />
                    ) : (
                        <AdminTableEmpty filtered={filtered} title={filtered ? "没有匹配的积分流水" : "暂无积分流水"} description={filtered ? "调整时间范围或筛选条件后重试。" : "用户获得或消耗积分后会记录在这里。"} />
                    )
                }
                footer={<PaginationBar alwaysShow current={page} pageSize={pageSize} total={total} onChange={(next, size) => update({ page: next, pageSize: size })} />}
                table={{ rowKey: "id", dataSource: entries, columns, loading, pagination: false, scroll: { x: 1500 }, size: "small" }}
            />
        </AdminPageFrame>
    );
}
