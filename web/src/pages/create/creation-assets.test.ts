import assert from "node:assert/strict";
import test from "node:test";

// Node 原生 TypeScript 测试运行器要求保留扩展名，项目编译器不允许该写法。
// @ts-expect-error -- Node 原生 TypeScript 测试运行器需要保留扩展名。
import { creationAssetKey, isSameCreationAsset, splitCreationDroppedFiles } from "./creation-assets.ts";

test("同一任务的同一结果只能匹配同一个素材", () => {
    const identity = { taskId: "task-1", resultIndex: 0 };
    const asset = { metadata: { creationAssetKey: creationAssetKey(identity) } };

    assert.equal(isSameCreationAsset(asset, identity), true);
    assert.equal(isSameCreationAsset(asset, { taskId: "task-1", resultIndex: 1 }), false);
});

test("不同任务的结果不能被误判为重复素材", () => {
    const asset = { metadata: { creationAssetKey: creationAssetKey({ taskId: "task-1", resultIndex: 0 }) } };

    assert.equal(isSameCreationAsset(asset, { taskId: "task-2", resultIndex: 0 }), false);
});

test("修复前只保存任务 ID 的素材首个结果仍可被识别", () => {
    const asset = { metadata: { source: "create-generation", taskId: "task-legacy" } };

    assert.equal(isSameCreationAsset(asset, { taskId: "task-legacy", resultIndex: 0 }), true);
    assert.equal(isSameCreationAsset(asset, { taskId: "task-legacy", resultIndex: 1 }), false);
});

const droppedFile = (name: string, type: string) => ({ name, type });

test("图片模式只接收图片，其余文件单独返回提示", () => {
    const { accepted, rejected } = splitCreationDroppedFiles("image", [droppedFile("a.png", "image/png"), droppedFile("b.mp4", "video/mp4"), droppedFile("c.pdf", "application/pdf")]);

    assert.deepEqual(
        accepted.map((file) => file.name),
        ["a.png"],
    );
    assert.deepEqual(
        rejected.map((file) => file.name),
        ["b.mp4", "c.pdf"],
    );
});

test("视频模式接收图片、视频和音频，文档被拒绝", () => {
    const { accepted, rejected } = splitCreationDroppedFiles("video", [droppedFile("a.png", "image/png"), droppedFile("b.mp4", "video/mp4"), droppedFile("c.mp3", "audio/mpeg"), droppedFile("d.pdf", "application/pdf")]);

    assert.deepEqual(
        accepted.map((file) => file.name),
        ["a.png", "b.mp4", "c.mp3"],
    );
    assert.deepEqual(
        rejected.map((file) => file.name),
        ["d.pdf"],
    );
});

test("文本模式接收媒体和文档扩展名，未知类型仍被拒绝", () => {
    const { accepted, rejected } = splitCreationDroppedFiles("text", [
        droppedFile("a.png", "image/png"),
        droppedFile("b.mp4", "video/mp4"),
        droppedFile("c.md", "application/octet-stream"),
        droppedFile("d.pdf", "application/pdf"),
        droppedFile("e.zip", "application/zip"),
    ]);

    assert.deepEqual(
        accepted.map((file) => file.name),
        ["a.png", "b.mp4", "c.md", "d.pdf"],
    );
    assert.deepEqual(
        rejected.map((file) => file.name),
        ["e.zip"],
    );
});
