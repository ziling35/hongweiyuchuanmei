import { expect, test } from "bun:test";

import { hasEphemeralMediaUrls, isEphemeralMediaUrl, isLocalMediaStorageKey, stripEphemeralMediaUrls } from "@/lib/canvas/canvas-ephemeral-media";
import { parseCanvasStorageDocument, serializeCanvasStorageDocument } from "@/lib/canvas/canvas-storage-revision";
import type { CanvasProject } from "@/stores/canvas/use-canvas-store";
import { CanvasNodeType, type CanvasNodeData } from "@/types/canvas";

const BLOB_URL = "blob:https://ai.liehaotech.com/a20f98ff-6747-4ef5-bb1a-1c0ce86d62a7";

const node = (metadata: CanvasNodeData["metadata"], type: CanvasNodeData["type"] = CanvasNodeType.Image): CanvasNodeData => ({
    id: "image",
    type,
    title: "Image",
    position: { x: 0, y: 0 },
    width: 320,
    height: 240,
    metadata,
});

const project = (...nodes: CanvasNodeData[]): CanvasProject => ({
    id: "canvas",
    title: "Canvas",
    createdAt: "2026-01-01T00:00:00Z",
    updatedAt: "2026-01-01T00:00:00Z",
    nodes,
    connections: [],
    chatSessions: [],
    activeChatId: null,
    backgroundMode: "dots",
    showImageInfo: false,
    viewport: { x: 0, y: 0, k: 1 },
    previsScenes: [],
});

test("本地降级媒体 key 与资源 key 被区分开", () => {
    for (const key of ["image:scope:one", "generation-image:scope:one", "video:scope:one", "audio:scope:one", "file:scope:one"]) {
        expect(isLocalMediaStorageKey(key)).toBe(true);
    }
    for (const key of ["resource:abc", "https://cdn.example/image.png", "blob:https://ai.liehaotech.com/x", "", undefined]) {
        expect(isLocalMediaStorageKey(key)).toBe(false);
    }
});

test("blob URL 归一成空字符串，可重新解析的引用与非媒体字段保持原样", () => {
    const stripped = stripEphemeralMediaUrls({
        content: BLOB_URL,
        storageKey: "image:scope:one",
        prompt: "保留提示词",
        videoPreview: { content: BLOB_URL, storageKey: "resource:poster" },
        coverUrl: "https://cdn.example/cover.png",
    });

    expect(stripped).toEqual({
        content: "",
        storageKey: "image:scope:one",
        prompt: "保留提示词",
        videoPreview: { content: "", storageKey: "resource:poster" },
        coverUrl: "https://cdn.example/cover.png",
    });
});

test("没有 blob URL 时返回原引用，避免无意义的深比较与重渲染", () => {
    const value = { content: "/image.png", storageKey: "resource:abc", nested: [{ url: "https://cdn.example/a.png" }] };
    expect(stripEphemeralMediaUrls(value)).toBe(value);
});

test("持久化文档不含页面级 blob URL，且 content 归一为空字符串而不是删除字段", () => {
    const document = parseCanvasStorageDocument(null, [project(node({ content: BLOB_URL, storageKey: "image:scope:one" }))]);
    const serialized = serializeCanvasStorageDocument(document);

    expect(hasEphemeralMediaUrls(serialized)).toBe(false);
    expect(serialized).not.toContain(BLOB_URL);
    const restored = parseCanvasStorageDocument(serialized);
    const metadata = restored.state.projects[0]!.nodes[0]!.metadata!;
    // 空字符串而不是 undefined：云端同步只在字段是字符串时回填资源地址。
    expect(metadata.content).toBe("");
    expect(metadata.storageKey).toBe("image:scope:one");
});

test("历史缓存里的 blob URL 在读取时就被归一，渲染层拿不到死地址", () => {
    const legacy = JSON.stringify({
        state: { projects: [project(node({ content: BLOB_URL, previewContent: BLOB_URL, storageKey: "video:scope:one" }, CanvasNodeType.Video))] },
        version: 0,
        storageRevision: 3,
        tombstones: {},
    });

    const restored = parseCanvasStorageDocument(legacy);
    const metadata = restored.state.projects[0]!.nodes[0]!.metadata!;

    expect(isEphemeralMediaUrl(metadata.content)).toBe(false);
    expect(isEphemeralMediaUrl(metadata.previewContent)).toBe(false);
    expect(metadata.storageKey).toBe("video:scope:one");
    expect(restored.storageRevision).toBe(3);
});
test("非 blob 的正式媒体地址与文本正文不受影响", () => {
    const document = parseCanvasStorageDocument(null, [project(node({ content: "/api/resources/abc/file", storageKey: "resource:abc" }), node({ content: "分镜正文内容", prompt: "分镜正文内容" }, CanvasNodeType.Text))]);

    expect(document.state.projects[0]!.nodes[0]!.metadata!.content).toBe("/api/resources/abc/file");
    expect(document.state.projects[0]!.nodes[1]!.metadata!.content).toBe("分镜正文内容");
});
