export const canReusePrompt = (textOffset: number | undefined) => textOffset === 0
export const readingRevealPart = (anchor: number | undefined, focus: number) => anchor ?? focus

export type ReadingPosition = { at: number; before: boolean; scroll: number; anchor?: number; offset?: number; textOffset?: number }
export type AnchorCandidate = { partIndex: number; rectCount: number; bottom: number; folded: boolean }

// 只从当前可见且未折叠的段落里取阅读锚点，避免刷新或切回时把已折叠的过程记录误展开。
export function selectVisibleAnchor(candidates: readonly AnchorCandidate[], top: number): AnchorCandidate | undefined {
  return candidates.find(candidate => !candidate.folded && candidate.rectCount > 0 && candidate.bottom >= top)
}

// 同一窗口的内容更新恢复阅读锚点；显式导航产生的新窗口有更高优先级。
export function refreshPosition(previousVersion: number, version: number, sameDestination: boolean, position: ReadingPosition): ReadingPosition | null {
  return previousVersion !== version && sameDestination ? { ...position } : null
}
