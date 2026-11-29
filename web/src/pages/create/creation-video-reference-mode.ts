/**
 * 创作页视频参考图的用法。`first` 只用第一张图做首帧，`frames` 用前两张做首尾帧，
 * `reference` 全部按普通参考图提交（operation = reference_to_video）。
 */
export type CreationVideoReferenceMode = "first" | "frames" | "reference";

export const creationVideoReferenceModes: CreationVideoReferenceMode[] = ["first", "frames", "reference"];

export const creationVideoReferenceModeLabels: Record<CreationVideoReferenceMode, string> = {
    first: "首帧",
    frames: "首尾帧",
    reference: "参考图",
};

export type CreationVideoReferenceContext = {
    /** 当前已添加的参考图数量；视频和音频附件不参与该模式。 */
    imageCount: number;
    /** 当前视频模型的图片上限。 */
    maxImages: number;
    /** 当前视频模型是否声明了全模态参考（reference_to_video）。 */
    supportsReference: boolean;
};

/**
 * 默认用法：1 张图按参考图（模型支持全模态参考时），否则首帧；恰好 2 张默认首尾帧；
 * 其余数量沿用原来的全模态参考意图，避免和旧行为分叉。
 */
export function defaultCreationVideoReferenceMode({ imageCount, supportsReference }: CreationVideoReferenceContext): CreationVideoReferenceMode {
    if (imageCount === 2) return "frames";
    if (imageCount === 1) return supportsReference ? "reference" : "first";
    return "reference";
}

/** 该用法当前不可用的原因；空字符串表示可用。 */
export function creationVideoReferenceModeIssue(mode: CreationVideoReferenceMode, context: CreationVideoReferenceContext) {
    if (mode === "reference") return context.supportsReference ? "" : "当前模型不支持全模态参考";
    if (context.imageCount < 1) return "先添加参考图再选择用法";
    if (context.imageCount > 2) return "首帧和首尾帧最多用 2 张图，更多图片请用参考图";
    if (mode === "frames" && context.imageCount < 2) return "首尾帧需要 2 张图";
    if (context.maxImages < context.imageCount) return `当前模型最多 ${context.maxImages} 张参考图`;
    return "";
}

/** 生效用法：显式选择在不适用时回落到默认值，保证界面和提交一致。 */
export function resolveCreationVideoReferenceMode(selected: CreationVideoReferenceMode | null, context: CreationVideoReferenceContext): CreationVideoReferenceMode {
    if (selected && !creationVideoReferenceModeIssue(selected, context)) return selected;
    return defaultCreationVideoReferenceMode(context);
}

/** 提交的任务操作。参考视频只在全模态参考下有意义，与 inferVideoOperation 保持同一口径。 */
export function creationVideoOperation(mode: CreationVideoReferenceMode, counts: { imageCount: number; videoCount: number; audioCount: number }) {
    if (counts.videoCount > 0) return "reference_to_video";
    if (counts.imageCount > 0) return mode === "reference" ? "reference_to_video" : "image_to_video";
    return counts.audioCount > 0 ? "audio_to_video" : "text_to_video";
}

/**
 * 写进任务 metadata 的参考模式。创作页没有画布节点，帧素材标识使用附件 id：
 * 后端按同一字段把对应图片标成首帧/尾帧，其余图片回落到普通参考图。
 * 单图首帧不写标识，保持与历史单图提交完全一致的载荷。
 */
export function creationVideoReferenceMetadata(mode: CreationVideoReferenceMode, imageIds: string[]) {
    if (mode === "reference") return { videoReferenceMode: "all" };
    const metadata: Record<string, string> = { videoReferenceMode: "frames" };
    if (imageIds.length > 1) metadata.videoStartFrameNodeId = imageIds[0];
    if (mode === "frames" && imageIds.length > 1) metadata.videoEndFrameNodeId = imageIds[1];
    return metadata;
}
