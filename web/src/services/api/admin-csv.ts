import { ApiError, compactApiParams, http } from "@/services/api/request";

/**
 * 下载后台导出的 CSV。
 * 失败时后端仍返回 JSON 信封，只是被包成 Blob；这里还原 msg 再抛，避免把错误提示显示成乱码。
 */
export async function downloadAdminCSV(url: string, params: Record<string, string | undefined>) {
    try {
        const response = await http.raw<Blob>({ method: "get", url, params: compactApiParams(params), responseType: "blob" });
        return response.data;
    } catch (error) {
        const blob = error instanceof ApiError ? (error.cause as { response?: { data?: unknown } } | undefined)?.response?.data : undefined;
        if (blob instanceof Blob) {
            let envelope: { msg?: string; code?: number; reason?: string } | undefined;
            try {
                envelope = JSON.parse(await blob.text());
            } catch {
                /* Keep the original transport error. */
            }
            if (envelope?.msg && error instanceof ApiError) {
                throw new ApiError(envelope.msg, { status: error.status, code: envelope.code, reason: envelope.reason, cause: error });
            }
        }
        throw error;
    }
}
