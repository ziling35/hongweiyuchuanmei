import { suppressBeforeUnloadGuard } from "@/stores/use-sync-progress-store";

import { getResourceAccess, resolveResourceAccessURL, resourceIdFromStorageKey, type ResourceAccessVariant } from "@/services/api/resources";
import { getLocalMediaBlob } from "@/services/file-storage";

export type BrowserMediaDownload = {
    fileName: string;
    storageKey?: string;
    url?: string;
    variant?: ResourceAccessVariant;
};

/**
 * Hand a media download directly to the browser.
 *
 * Remote resources use the OSS/CDN download access contract so the object
 * store sends the bytes and Content-Disposition header. This function must
 * not fetch the payload or materialize a Blob: doing so wastes browser memory
 * and can accidentally turn the platform into a media relay.
 */
export async function downloadBrowserMedia({ fileName, storageKey, url, variant = "original" }: BrowserMediaDownload) {
    startBrowserDownload(await resolveBrowserMediaDownloadHref({ fileName, storageKey, url, variant }), fileName);
}

/**
 * 本地降级媒体只存在于 IndexedDB：持久化层不再保存页面级 blob URL，
 * 下载时按 storageKey 现取字节，并临时造一个仅供此次下载使用的地址。
 */
async function localMediaBlobHref(storageKey?: string) {
    const blob = await getLocalMediaBlob(storageKey).catch(() => null);
    if (!blob) return "";
    const href = URL.createObjectURL(blob);
    // 浏览器在 anchor.click() 之后才真正读取，留出与转码下载一致的回收窗口。
    setTimeout(() => URL.revokeObjectURL(href), 10_000);
    return href;
}

/** 换取浏览器下载地址。批量下载先并发换取（资源访问请求会合并），再逐个交给浏览器。 */
export async function resolveBrowserMediaDownloadHref({ fileName, storageKey, url, variant = "original" }: BrowserMediaDownload) {
    const normalizedStorageKey = storageKey?.trim();
    const normalizedUrl = url?.trim();
    const href =
        normalizedStorageKey && resourceIdFromStorageKey(normalizedStorageKey)
            ? resolveResourceAccessURL((await getResourceAccess(normalizedStorageKey, "download", variant, fileName)).url)
            : (await localMediaBlobHref(normalizedStorageKey)) || normalizedUrl;
    if (!href) throw new Error("媒体资源不存在");
    return href;
}

export function startBrowserDownload(href: string, fileName: string) {
    const anchor = document.createElement("a");
    anchor.href = href;
    anchor.download = fileName;
    anchor.rel = "noopener noreferrer";
    anchor.style.display = "none";
    document.body.appendChild(anchor);
    // 跨域地址不会遵守 download 属性，点击会被当成一次导航；放行 beforeunload
    // 守卫，避免画布同步中弹出「离开此网站」确认框，让下载直接开始。
    suppressBeforeUnloadGuard();
    anchor.click();
    anchor.remove();
}
