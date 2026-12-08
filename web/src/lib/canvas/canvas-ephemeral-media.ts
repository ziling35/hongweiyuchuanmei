/**
 * `blob:` URL 指向创建它的文档进程内的 Blob，跨文档后会从 blob 注册表消失，
 * 浏览器按“文件不存在”报 `GET blob:... net::ERR_FILE_NOT_FOUND`。
 *
 * 画布的内存态允许携带这类地址（上传降级到本机时用于即时渲染），但持久化层
 * 只保留可以重新解析的引用：媒体字节由 storageKey 指向的 IndexedDB 记录承载，
 * 需要真实字节的出口按需从 IndexedDB 现取。本模块只做结构处理，不引入服务依赖，
 * 因此可以被存储序列化、恢复日志和页面出口共用。
 */

const BLOB_URL_PREFIX = "blob:";
const LOCAL_MEDIA_STORAGE_KEY_PREFIX = /^(image|generation-image|video|audio|file|video-reference|audio-reference):/;
export function isEphemeralMediaUrl(value: unknown): value is string {
    return typeof value === "string" && value.startsWith(BLOB_URL_PREFIX);
}

/** 序列化成字符串后的廉价检查：没有 blob URL 时跳过高成本的深拷贝。 */
export function hasEphemeralMediaUrls(serialized: string) {
    return serialized.includes(`"${BLOB_URL_PREFIX}`);
}

/**
 * 把结构里的 `blob:` 地址归一成空字符串。
 *
 * 归一成空字符串而不是删除字段：云端同步的 `applyResourceReference` 只在字段是
 * 字符串时才回填资源地址，删掉字段会让重传成功后也补不回来。
 * 没有可替换内容时返回原对象，保持引用相等，避免触发无意义的重渲染/深比较。
 */
export function stripEphemeralMediaUrls<T>(value: T): T {
    if (isEphemeralMediaUrl(value)) return "" as T;
    if (Array.isArray(value)) {
        let changed = false;
        const next = value.map((item) => {
            const stripped = stripEphemeralMediaUrls(item);
            if (stripped !== item) changed = true;
            return stripped;
        });
        return (changed ? next : value) as T;
    }
    if (!value || typeof value !== "object") return value;
    const source = value as Record<string, unknown>;
    let changed = false;
    const next: Record<string, unknown> = {};
    for (const key of Object.keys(source)) {
        const stripped = stripEphemeralMediaUrls(source[key]);
        if (stripped !== source[key]) changed = true;
        next[key] = stripped;
    }
    return (changed ? next : value) as T;
}

/** 尚未上传到服务端的本地媒体 key；这类 key 的字节在 IndexedDB 里。资源 key 形如 `resource:<id>`，不匹配该前缀。 */
export function isLocalMediaStorageKey(value: unknown): value is string {
    return typeof value === "string" && LOCAL_MEDIA_STORAGE_KEY_PREFIX.test(value);
}
