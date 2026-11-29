import { describe, expect, test } from "bun:test";

import { creationVideoOperation, creationVideoReferenceMetadata, creationVideoReferenceModeIssue, defaultCreationVideoReferenceMode, resolveCreationVideoReferenceMode } from "../src/pages/create/creation-video-reference-mode";

const referenceModel = { imageCount: 1, maxImages: 4, supportsReference: true };
const frameOnlyModel = { imageCount: 1, maxImages: 2, supportsReference: false };

describe("创作页参考图用法默认值", () => {
    test("单图在支持全模态参考时默认参考图，否则默认首帧", () => {
        expect(defaultCreationVideoReferenceMode(referenceModel)).toBe("reference");
        expect(defaultCreationVideoReferenceMode(frameOnlyModel)).toBe("first");
    });

    test("两张图默认首尾帧，三张以上沿用全模态参考", () => {
        expect(defaultCreationVideoReferenceMode({ ...referenceModel, imageCount: 2 })).toBe("frames");
        expect(defaultCreationVideoReferenceMode({ ...frameOnlyModel, imageCount: 2 })).toBe("frames");
        expect(defaultCreationVideoReferenceMode({ ...referenceModel, imageCount: 3 })).toBe("reference");
        expect(defaultCreationVideoReferenceMode({ ...referenceModel, imageCount: 0 })).toBe("reference");
    });
});

describe("创作页参考图用法可用性", () => {
    test("首帧与首尾帧按图片数量限制，参考图按模型能力限制", () => {
        expect(creationVideoReferenceModeIssue("first", referenceModel)).toBe("");
        expect(creationVideoReferenceModeIssue("frames", referenceModel)).toBe("首尾帧需要 2 张图");
        expect(creationVideoReferenceModeIssue("frames", { ...referenceModel, imageCount: 2 })).toBe("");
        expect(creationVideoReferenceModeIssue("first", { ...referenceModel, imageCount: 3 })).toBe("首帧和首尾帧最多用 2 张图，更多图片请用参考图");
        expect(creationVideoReferenceModeIssue("reference", frameOnlyModel)).toBe("当前模型不支持全模态参考");
        expect(creationVideoReferenceModeIssue("first", { ...referenceModel, imageCount: 0 })).toBe("先添加参考图再选择用法");
    });

    test("不适用的手动选择回落到默认值", () => {
        expect(resolveCreationVideoReferenceMode("frames", referenceModel)).toBe("reference");
        expect(resolveCreationVideoReferenceMode("first", { ...referenceModel, imageCount: 2 })).toBe("first");
        expect(resolveCreationVideoReferenceMode("reference", frameOnlyModel)).toBe("first");
        expect(resolveCreationVideoReferenceMode(null, { ...referenceModel, imageCount: 2 })).toBe("frames");
    });
});

describe("创作页参考图用法提交内容", () => {
    test("操作与用法一致，参考视频仍走全模态参考", () => {
        expect(creationVideoOperation("first", { imageCount: 1, videoCount: 0, audioCount: 0 })).toBe("image_to_video");
        expect(creationVideoOperation("frames", { imageCount: 2, videoCount: 0, audioCount: 0 })).toBe("image_to_video");
        expect(creationVideoOperation("reference", { imageCount: 1, videoCount: 0, audioCount: 0 })).toBe("reference_to_video");
        expect(creationVideoOperation("first", { imageCount: 1, videoCount: 1, audioCount: 0 })).toBe("reference_to_video");
        expect(creationVideoOperation("reference", { imageCount: 0, videoCount: 0, audioCount: 1 })).toBe("audio_to_video");
        expect(creationVideoOperation("reference", { imageCount: 0, videoCount: 0, audioCount: 0 })).toBe("text_to_video");
    });

    test("只有多图首帧/首尾帧才写帧标识，单图首帧保持历史载荷", () => {
        expect(creationVideoReferenceMetadata("reference", ["a", "b"])).toEqual({ videoReferenceMode: "all" });
        expect(creationVideoReferenceMetadata("first", ["a"])).toEqual({ videoReferenceMode: "frames" });
        expect(creationVideoReferenceMetadata("first", ["a", "b"])).toEqual({ videoReferenceMode: "frames", videoStartFrameNodeId: "a" });
        expect(creationVideoReferenceMetadata("frames", ["a", "b"])).toEqual({ videoReferenceMode: "frames", videoStartFrameNodeId: "a", videoEndFrameNodeId: "b" });
    });
});
