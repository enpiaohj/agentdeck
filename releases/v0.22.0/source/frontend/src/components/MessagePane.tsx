// 主区:会话消息流。对齐概念图:大标题 + chips 行 + 头像消息流(用户圆头像 /
// Agent 品牌方块)+ Markdown 围栏代码块(文件名头 + 行号 + 复制)+ 底部操作条。
import {
  makeStyles,
  mergeClasses,
  shorthands,
  tokens,
  Text,
  Button,
  Spinner,
  Tooltip,
  Menu,
  MenuTrigger,
  MenuPopover,
  MenuList,
  MenuItem,
  SplitButton,
} from '@fluentui/react-components'
import {
  PersonRegular,
  CopyRegular,
  CheckmarkRegular,
  ArrowClockwiseRegular,
  ArrowDownloadRegular,
  CommentMultipleRegular,
  OpenRegular,
  PanelRightRegular,
  AddRegular,
  ChevronRightRegular,
  WrenchRegular,
  ArrowUpRegular,
  ArrowDownRegular,
  ChevronLeftRegular,
  ChevronUpRegular,
  ChevronDownRegular,
  SearchRegular,
  DismissRegular,
  DismissCircleRegular,
  FolderArrowRightRegular,
  TextBulletListLtrRegular,
} from '@fluentui/react-icons'
import { createContext, useCallback, useContext, useEffect, useId, useMemo, useRef, useState } from 'react'
import { openExternal } from '../openExternal'
import type { SessionView, TranscriptView } from '../../bindings/github.com/enpiaohj/agentdeck/internal/app/models'
import * as sessionService from '../../bindings/github.com/enpiaohj/agentdeck/internal/app/sessionservice'
import { resumeInOtherDirectory, resumeWithLocation } from './ProjectLocationDialog'
import { openRebuild } from './RebuildDialog'
import { agentMeta, fmtTime } from '../util'
import { pickOpenPath } from '../nativeDialogs'
import { AgentMark } from '../icons/AgentMark'
import { PromptRail } from './PromptRail'
import { currentPrompt } from '../promptRail'
import { canReusePrompt, readingRevealPart, refreshPosition, selectVisibleAnchor, type ReadingPosition } from '../readingPosition'
import { highlight } from '../highlight'
import { clearFindHighlight, consumeFindJump, paintFindHighlight, scrollFindRange, type FindJump } from '../findHighlight'
import { useTheme } from '../hooks/useTheme'
import { foldedContent, isLongCode, markdownCodeText, transcriptGroups, processSummary, type FoldedContent } from '../transcriptPresentation'
import type { ComponentProps, ReactNode } from 'react'
import Markdown, { type Components } from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { usePreferences } from '../hooks/usePreferences'
import type { Notify } from '../hooks/useToasts'

const useStyles = makeStyles({
  wrap: {
    height: '100%',
    display: 'flex',
    flexDirection: 'column',
    minWidth: 0,
    minHeight: 0,
    backgroundColor: tokens.colorNeutralBackground1,
  },
  // ---- 头部:工作区路径 + 标题 + chips ----
  head: {
    padding: '16px 24px',
    borderBottom: `1px solid ${tokens.colorNeutralStroke3}`,
    display: 'flex',
    flexDirection: 'column',
    gap: '6px',
  },
  headRow: { display: 'flex', alignItems: 'flex-start', gap: '12px' },
  title: { flex: 1, minWidth: 0, fontSize: '18px', lineHeight: 1.5, display: '-webkit-box', WebkitLineClamp: 2, WebkitBoxOrient: 'vertical', overflow: 'hidden', letterSpacing: '-0.025em', overflowWrap: 'anywhere' },
  headActions: { display: 'flex', gap: '4px', flexShrink: 0 },
  chips: { display: 'flex', alignItems: 'center', gap: '8px', minWidth: 0, color: tokens.colorNeutralForeground3, overflow: 'hidden' },
  chipAdd: {
    flexShrink: 0,
    whiteSpace: 'nowrap',
    display: 'inline-flex',
    alignItems: 'center',
    gap: '3px',
    backgroundColor: 'transparent',
    cursor: 'pointer',
    fontSize: '12px',
    padding: '1px 6px',
    ...shorthands.borderRadius('6px'),
    ...shorthands.border('1px', 'dashed', tokens.colorNeutralStroke1),
    color: tokens.colorNeutralForeground3,
  },
  // ---- 消息流 ----
  body: { flex: 1, overflowY: 'auto', padding: '24px clamp(16px, 2vw, 32px) 8px', minHeight: 0, backgroundColor: tokens.colorNeutralBackground1 },
  msg: { display: 'flex', gap: '12px', marginBottom: '24px', paddingBottom: '20px', borderBottom: `1px solid ${tokens.colorNeutralStroke3}`, maxWidth: 'var(--ad-reader-width, 820px)', marginLeft: 'auto', marginRight: 'auto' },
  processMsg: { display: 'flex', alignItems: 'flex-start', gap: '7px', marginBottom: '8px', maxWidth: 'var(--ad-reader-width, 820px)', marginLeft: 'auto', marginRight: 'auto' },
  avatarCol: { flexShrink: 0, paddingTop: '2px' },
  userAvatar: {
    width: '26px',
    height: '26px',
    ...shorthands.borderRadius('50%'),
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: tokens.colorNeutralBackground4,
    color: tokens.colorNeutralForeground2,
  },
  msgBody: { flex: 1, minWidth: 0, display: 'flex', flexDirection: 'column', gap: '8px', padding: '0', backgroundColor: 'transparent' },
  userMessage: { backgroundColor: tokens.colorNeutralBackground2, padding: '14px 16px', ...shorthands.borderRadius('10px'), ...shorthands.border('1px', 'solid', tokens.colorNeutralStroke3) },
  msgHead: { display: 'flex', alignItems: 'center', gap: '8px', flexWrap: 'wrap' },
  roleName: { fontWeight: 600, fontSize: '12px' },
  msgTime: { fontSize: '11px', color: tokens.colorNeutralForeground3 },
  msgCopy: {
    marginLeft: 'auto',
    border: 'none',
    background: 'transparent',
    cursor: 'pointer',
    display: 'flex',
    alignItems: 'center',
    padding: '5px',
    ...shorthands.borderRadius('4px'),
    color: tokens.colorNeutralForeground3,
    opacity: 0,
    ':focus-visible': { opacity: 1 },
  },
  text: { fontSize: '14px', lineHeight: 1.7, whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' },
  // ---- 代码块 ----
  codeBlock: {
    ...shorthands.border('1px', 'solid', tokens.colorNeutralStroke3),
    ...shorthands.borderRadius('8px'),
    overflow: 'hidden',
    backgroundColor: tokens.colorNeutralBackground2,
  },
  codeHead: {
    display: 'flex',
    alignItems: 'center',
    gap: '8px',
    padding: '6px 12px',
    borderBottom: `1px solid ${tokens.colorNeutralStroke3}`,
    backgroundColor: tokens.colorNeutralBackground2,
    fontSize: '12px',
    color: tokens.colorNeutralForeground2,
  },
  // 语言徽标(概念图:代码块标题栏左侧的小色块)
  langBadge: {
    fontSize: '10.5px',
    fontWeight: 700,
    letterSpacing: '0.02em',
    padding: '1px 5px',
    ...shorthands.borderRadius('4px'),
    backgroundColor: tokens.colorBrandBackground2,
    color: tokens.colorBrandForeground2,
    flexShrink: 0,
  },
  codeName: { overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' },
  codeCopy: {
    marginLeft: 'auto',
    border: 'none',
    background: 'transparent',
    cursor: 'pointer',
    display: 'flex',
    alignItems: 'center',
    gap: '4px',
    fontSize: '12px',
    color: tokens.colorNeutralForeground3,
    padding: '2px 4px',
    ...shorthands.borderRadius('4px'),
  },
  codeBody: { display: 'flex', overflowX: 'auto', padding: '8px 0' },
  gutter: {
    fontFamily: 'Cascadia Code, Consolas, monospace',
    fontSize: '12.5px',
    lineHeight: 1.65,
    color: tokens.colorNeutralForeground4,
    textAlign: 'right',
    padding: '0 10px 0 12px',
    userSelect: 'none',
    flexShrink: 0,
  },
  codeText: {
    fontFamily: 'Cascadia Code, Consolas, monospace',
    fontSize: '12.5px',
    lineHeight: 1.65,
    whiteSpace: 'pre',
    paddingRight: '14px',
    color: tokens.colorNeutralForeground1,
  },
  fold: { backgroundColor: tokens.colorNeutralBackground2, border: `1px solid ${tokens.colorNeutralStroke3}`, borderRadius: '6px', overflow: 'hidden' },
  foldSummary: { display: 'flex', alignItems: 'center', gap: '7px', padding: '8px 10px', cursor: 'pointer', listStyleType: 'none', ':hover': { backgroundColor: tokens.colorNeutralBackground1Hover } },
  foldLabel: { fontSize: '12px', fontWeight: 600, color: tokens.colorNeutralForeground2, maxWidth: '65%', minWidth: 0, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' },
  foldPreview: { flex: 1, minWidth: 0, fontSize: '11px', color: tokens.colorNeutralForeground3, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' },
  foldCount: { fontSize: '11px', color: tokens.colorNeutralForeground3, whiteSpace: 'nowrap', flexShrink: 0 },
  foldBody: { padding: '0 10px 10px' },
  codeToggle: { border: 'none', background: 'transparent', cursor: 'pointer', color: tokens.colorBrandForeground1, fontSize: '11px', whiteSpace: 'nowrap', padding: '2px 4px', flexShrink: 0 },
  hit: { backgroundColor: tokens.colorBrandBackground2, ...shorthands.borderRadius('8px'), padding: '8px 10px', margin: '-8px -10px' },
  // ---- 底部操作条(概念图:居中一排胶囊按钮)----
  bottom: {
    padding: '7px 16px',
    minHeight: '44px',
    backgroundColor: tokens.colorNeutralBackground1,
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'flex-start',
    gap: '8px',
    flexWrap: 'wrap',
    borderTop: `1px solid ${tokens.colorNeutralStroke3}`,
  },
  grayed: { opacity: 0.5 },
  empty: {
    padding: '96px 40px 40px',
    textAlign: 'center',
    color: tokens.colorNeutralForeground3,
  },
  emptyIcon: {
    display: 'inline-flex',
    width: '56px',
    height: '56px',
    ...shorthands.borderRadius('16px'),
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: tokens.colorNeutralBackground3,
    color: tokens.colorNeutralForeground4,
  },
  errRow: { display: 'flex', alignItems: 'flex-start', gap: '8px' },
})

async function writeClipboard(text: string) {
  if (!navigator.clipboard) throw new Error('剪贴板不可用')
  await navigator.clipboard.writeText(text)
}

const isPartFolded = (element: Element | null) =>
  !!element && (!!element.closest('details:not([open])') || !!element.querySelector('details.ad-part-fold:not([open])'))
const isAnchorHidden = (body: HTMLElement | null, anchor: number | undefined) =>
  anchor !== undefined && isPartFolded(body?.querySelector(`[data-part-index="${anchor}"]`) ?? null)

const consumedJumps = new Map<string, number>()
const readingPositions = new Map<string, ReadingPosition>()

type Props = {
  session: SessionView | null
  sourceVersion: number
  jumpToken: number
  infoOpen: boolean
  onToggleInfo: () => void
  jumpPart: number // 搜索命中定位到 transcript 第 n 段(-1 = 不定位)
  jumpOffset: number
  jumpMatch: string // 全局搜索命中的原文：带进会话内查找，正文里同样高亮
  onOpenInfo: () => void
  notify?: Notify
}

export function MessagePane({ session, sourceVersion, jumpPart, jumpMatch, jumpOffset, jumpToken, infoOpen, onToggleInfo, onOpenInfo, notify }: Props) {
  const styles = useStyles()
  if (!session) {
    // 注意:此前用 `flex:1` 的 flex 容器做居中,该容器内的子元素在本项目
    // 的 WebView2 里完全不绘制(容器背景可见、文本不可见)。改用 block 布局。
    return (
      <div className={styles.wrap}>
        <div className={styles.empty}>
          <span className={styles.emptyIcon}><CommentMultipleRegular fontSize={26} /></span>
          <Text size={400} weight="semibold" style={{ display: 'block', marginTop: 10 }}>选择一个会话查看消息</Text>
          <Text size={200} style={{ display: 'block', marginTop: 6 }}>左侧会话列表按时间分组；Ctrl+K 可全文搜索消息内容</Text>
        </div>
      </div>
    )
  }
  return <Loaded key={session.key} session={session} sourceVersion={sourceVersion} jumpPart={jumpPart} jumpMatch={jumpMatch} jumpOffset={jumpOffset} jumpToken={jumpToken} infoOpen={infoOpen} onToggleInfo={onToggleInfo} onOpenInfo={onOpenInfo} notify={notify} />
}

function Loaded({ session, sourceVersion, jumpPart, jumpMatch, jumpOffset, jumpToken, infoOpen, onToggleInfo, onOpenInfo, notify }: { notify?: Notify; session: SessionView; sourceVersion: number; jumpPart: number; jumpMatch: string; jumpOffset: number; jumpToken: number; infoOpen: boolean; onToggleInfo: () => void; onOpenInfo: () => void }) {
  const styles = useStyles()
  const theme = useTheme()
  const m = agentMeta(session.agent)
  const { preferences, update: updatePreferences } = usePreferences()
  const explicitJump = useRef(jumpPart >= 0 && consumedJumps.get(session.key) !== jumpToken)
  const savedPosition = useRef(readingPositions.get(session.key))
  const restoreAnchor = useRef<ReadingPosition | null>(explicitJump.current ? null : savedPosition.current ?? null)
  const restoreScroll = useRef<number | null>(explicitJump.current ? null : savedPosition.current?.scroll ?? null)
  const [destination, setDestination] = useState(() => ({ at:explicitJump.current?jumpPart:savedPosition.current?.at ?? (preferences.readingStart==='latest'?-1:0), before:explicitJump.current?false:savedPosition.current?.before ?? false, focus:explicitJump.current?jumpPart:null as number|null, revision:0 }))
  useEffect(() => { if (explicitJump.current) consumedJumps.set(session.key, jumpToken) }, [])
  // 从全局搜索点进来时直接带着命中词打开查找：正文里高亮、可在本会话内逐处跳转。
  const seeded = explicitJump.current && !!jumpMatch.trim()
  const findJump = useRef<FindJump | null>(seeded ? { query: jumpMatch, part: jumpPart } : null)
  const [findOpen, setFindOpen] = useState(seeded)
  const [findQuery, setFindQuery] = useState(seeded ? jumpMatch : '')
  const [findHits, setFindHits] = useState<number[]>([])
  const [findSnippets, setFindSnippets] = useState<string[]>([])
  const findOffsets = useRef<number[]>([])
  const partOffset = useRef(explicitJump.current ? jumpOffset : savedPosition.current?.textOffset ?? -1)
  const loadedVersion = useRef(sourceVersion)
  const displayedDestination = useRef<typeof destination | null>(null)
  const [exportPath, setExportPath] = useState('')
  const [exporting, setExporting] = useState(false)
  const [findIndex, setFindIndex] = useState(-1)
  const [findBusy, setFindBusy] = useState(false)
  const [findError, setFindError] = useState('')
  const findInput = useRef<HTMLInputElement>(null)
  const findOrigin = useRef<ReadingPosition | null>(null)
  const lastJump = useRef(`${jumpPart}:${jumpToken}`)
  const request = useRef(0)
  const autoJumped = useRef(seeded ? jumpMatch : '')
  // 待选中的命中段：查找结果回来后把「第几处」对到用户点的那一段。
  const pendingPart = useRef(seeded ? jumpPart : -1)
  const viewPartRef = useRef(0)
  const [tr, setTr] = useState<TranscriptView | null>(null)
  const [err, setErr] = useState('')
  const [loading, setLoading] = useState(false)
  const [copied, setCopied] = useState('')
  const [actionError, setActionError] = useState('')
  const [actionBusy, setActionBusy] = useState(false)
  const hitRef = useRef<HTMLElement | null>(null)
  const latestRef = useRef<HTMLElement | null>(null)
  const bodyRef = useRef<HTMLDivElement>(null)
  const hitPart = destination.focus ?? -1
  const revealPart = readingRevealPart(restoreAnchor.current?.anchor, hitPart)
  const cancelFindJump = () => { findJump.current = null; autoJumped.current = findQuery; pendingPart.current = -1 }
  let latestIndex = -1
  tr?.parts.forEach((part,index)=>{if((part.role==='assistant'||part.role==='user')&&part.kind==='text')latestIndex=index})

  useEffect(()=>{
    const value=`${jumpPart}:${jumpToken}`
    if(lastJump.current===value)return
    lastJump.current=value
    // 同轮 sourceVersion 更新的 load 仍捕获旧 destination，先失效其刷新恢复资格。
    displayedDestination.current = null
    findJump.current = jumpPart >= 0 && jumpMatch.trim() ? { query: jumpMatch, part: jumpPart } : null
    if(jumpPart>=0) { partOffset.current=jumpOffset; consumedJumps.set(session.key, jumpToken); restoreAnchor.current=null; restoreScroll.current=null; findOrigin.current=null; if(jumpMatch.trim()){ autoJumped.current=jumpMatch; pendingPart.current=jumpPart; setFindQuery(jumpMatch); setFindOpen(true) } else setFindOpen(false); setDestination(previous=>({at:jumpPart,before:false,focus:jumpPart,revision:previous.revision+1})) }
  },[jumpPart,jumpToken])

  const [pageContext, setPageContext] = useState('')
  const navigate = (at:number,before=false) => {
    cancelFindJump()
    const neighbor = before ? tr?.parts[0] : tr?.parts.at(-1)
    setPageContext(tr && (before ? at === tr.start : at === tr.start + tr.parts.length) && neighbor ? `${before ? '后文' : '前文'}衔接 · ${neighbor.text.replace(/\s+/g, ' ').slice(before ? 0 : -180, before ? 180 : undefined)}` : '')
    partOffset.current = -1; restoreAnchor.current = null
    restoreScroll.current=null; setDestination(previous=>({at,before,focus:null,revision:previous.revision+1}))
  }
  const position = useRef<ReadingPosition>(savedPosition.current ?? { at: destination.at, before: destination.before, scroll: 0 })
  // 视口顶部是全文第几段：决定提问导航「当前第几问」；载入新窗口前沿用窗口起点
  const [viewPart, setViewPart] = useState<number | null>(null)
  const prompts = tr?.prompts ?? []
  viewPartRef.current = viewPart ?? destination.focus ?? tr?.start ?? 0
  const promptAt = currentPrompt(prompts, viewPart ?? destination.focus ?? tr?.start ?? 0)
  // 跳到某一问：已在当前窗口里就直接滚过去，否则从那一问起载入新窗口
  const jumpToPrompt = (index: number) => {
    cancelFindJump()
    partOffset.current = -1; restoreAnchor.current = null; restoreScroll.current = null
    const element = bodyRef.current?.querySelector<HTMLElement>(`[data-part-index="${index}"]`)
    if (element && canReusePrompt(Number(element.dataset.textOffset))) { element.scrollIntoView({ block: 'start' }); setViewPart(index); return }
    partOffset.current = 0
    setPageContext(''); restoreScroll.current = null; setViewPart(index)
    setDestination(previous => ({ at: index, before: false, focus: index, revision: previous.revision + 1 }))
  }
  position.current = { ...position.current, at: destination.at, before: destination.before }
  useEffect(() => () => {
    const value = position.current
    const anchor = isAnchorHidden(bodyRef.current, value.anchor) ? undefined : value.anchor
    readingPositions.set(session.key, anchor === undefined ? { ...value, anchor: undefined } : { ...value, at: anchor, before: false })
  }, [session.key])
  const openFind = useCallback(() => {
    if (!findOrigin.current) findOrigin.current = { ...position.current }
    // 与浏览器一致：正文里选中了文字时，Ctrl+F 直接拿它当关键词（单行、不过长才用）。
    const picked = window.getSelection()?.toString().trim() ?? ''
    if (picked && picked.length <= 80 && !/\n/.test(picked) && !document.activeElement?.closest('.ad-find')) setFindQuery(picked)
    setFindOpen(true)
    requestAnimationFrame(() => { findInput.current?.focus(); findInput.current?.select() })
  }, [])
  // 收起查找并回到查找前的阅读位置：最右的 ×、Esc、工具栏图标再点一次都走这里。
  // 查找条自己的 onKeyDown 也会拦 Esc，但焦点移到正文之后那一条就收不到了，所以
  // 这里在窗口级再兜一次。
  const closeFind = useCallback(() => {
    findJump.current = null; pendingPart.current = -1
    const origin = findOrigin.current
    setFindOpen(false)
    findOrigin.current = null
    requestAnimationFrame(() => bodyRef.current?.focus({ preventScroll: true }))
    if (origin) { partOffset.current = origin.textOffset ?? -1; restoreAnchor.current = origin; restoreScroll.current = origin.scroll; setDestination(previous => ({ at: origin.anchor ?? origin.at, before: origin.anchor === undefined ? origin.before : false, focus: null, revision: previous.revision + 1 })) }
  }, [])
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.isComposing || event.keyCode === 229 || document.querySelector('[role="dialog"][aria-modal="true"]')) return
      if (event.target instanceof Element && event.target.closest('input, textarea, select, [contenteditable="true"]') && event.target !== findInput.current) return
      // 查找条打开时 Esc 一律收起它；焦点在别的输入框里时不拦，让那个框自己处理。
      if (findOpen && event.key === 'Escape') { event.preventDefault(); closeFind(); return }
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'f') { event.preventDefault(); openFind() }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [openFind, closeFind, findOpen])
  useEffect(() => {
    let active = true
    setFindHits([]); setFindIndex(-1); setFindError('')
    if (!findOpen || !findQuery.trim()) { autoJumped.current = ''; setFindBusy(false); return }
    setFindBusy(true)
    const timer = setTimeout(() => {
      sessionService.SearchInAll(session.key, findQuery).then(hits => {
        if (!active) return
        const indexes = hits.map(hit => Number(hit.part.slice(hit.part.lastIndexOf('#') + 1))).filter(Number.isSafeInteger)
        findOffsets.current = hits.map(hit => hit.start)
        setFindHits(indexes)
        setFindSnippets(hits.map(hit => hit.snippet))
        // 输入即定位：关键词变了就跳到当前位置之后的第一处命中（没有就回到第一处）；
        // 仅因会话内容刷新而重查时不动阅读位置。
        if (pendingPart.current >= 0 && autoJumped.current === findQuery) {
          const at = indexes.indexOf(pendingPart.current)
          pendingPart.current = -1
          if (at >= 0) setFindIndex(at)
        } else if (indexes.length && autoJumped.current !== findQuery) {
          autoJumped.current = findQuery
          const from = viewPartRef.current
          const first = Math.max(0, indexes.findIndex(index => index >= from))
          findJump.current = { query: findQuery, part: indexes[first] }
          partOffset.current = hits[first].start
          setFindIndex(first); restoreScroll.current = null; restoreAnchor.current = null
          setDestination(previous => ({ at: indexes[first], before: false, focus: indexes[first], revision: previous.revision + 1 }))
        }
      }).catch(reason => { if (active) setFindError(String(reason)) }).finally(() => { if (active) setFindBusy(false) })
    }, 180)
    return () => { active = false; clearTimeout(timer) }
  }, [session.key, findQuery, findOpen, sourceVersion])
  // 把关键词在正文里标出来：全部命中淡色，当前这一处加深。
  useEffect(() => {
    const body = bodyRef.current
    if (!findOpen || !findQuery.trim() || !body || loading || !tr) { clearFindHighlight(); return }
    const version = request.current
    const intent = findJump.current
    let nextFrame = 0
    const frame = requestAnimationFrame(() => {
      if (version !== request.current || displayedDestination.current !== destination) return
      const currentPart = intent?.query === findQuery ? intent.part : findIndex >= 0 ? findHits[findIndex] ?? -1 : hitPart
      paintFindHighlight(body, findQuery, currentPart)
      // 折叠子组件先完成展开，再量 Range；请求与意图身份必须仍是当前这一轮。
      if (intent?.query === findQuery) nextFrame = requestAnimationFrame(() => {
        if (version !== request.current || displayedDestination.current !== destination || restoreScroll.current !== null) return
        consumeFindJump(findJump, intent, () => {
          const { first } = paintFindHighlight(body, findQuery, intent.part)
          if (first && scrollFindRange(body, first)) return true
          const part = body.querySelector<HTMLElement>(`[data-part-index="${intent.part}"]`)
          if (!part) return false
          part.scrollIntoView({ block: 'start' })
          return true
        })
      })
    })
    return () => { cancelAnimationFrame(frame); cancelAnimationFrame(nextFrame) }
  }, [findOpen, findQuery, findHits, findIndex, tr, loading, destination, hitPart])
  useEffect(() => clearFindHighlight, [])
  const moveFind = (step: number) => {
    if (!findHits.length) return
    const next = findIndex < 0 ? (step < 0 ? findHits.length - 1 : 0) : (findIndex + step + findHits.length) % findHits.length
    findJump.current = { query: findQuery, part: findHits[next] }
    partOffset.current = findOffsets.current[next] ?? -1
    setFindIndex(next); restoreScroll.current = null; restoreAnchor.current = null
    setDestination(previous => ({ at: findHits[next], before: false, focus: findHits[next], revision: previous.revision + 1 }))
  }
  // 清空关键词但不收起查找条：命中与计数归零，焦点留下继续输入
  const clearFind = () => {
    cancelFindJump()
    setFindQuery(''); setFindHits([]); setFindSnippets([]); setFindIndex(-1); setFindError('')
    requestAnimationFrame(() => findInput.current?.focus())
  }

  const runAction = async (action: () => Promise<void>) => {
    setActionBusy(true); setActionError('')
    try { await action() } catch (error) { setActionError(String(error).slice(0, 180)) }
    finally { setActionBusy(false) }
  }

  const load = useCallback(() => {
    const rawRefresh = refreshPosition(loadedVersion.current, sourceVersion, displayedDestination.current === destination, position.current)
    const refresh = rawRefresh && isAnchorHidden(bodyRef.current, rawRefresh.anchor) ? { ...rawRefresh, anchor: undefined } : rawRefresh
    if (refresh) {
      cancelFindJump()
      restoreAnchor.current = refresh
      restoreScroll.current = refresh.scroll
      if (refresh.anchor !== undefined) {
        loadedVersion.current = sourceVersion
        partOffset.current = refresh.textOffset ?? -1
        setDestination(previous => ({ at: refresh.anchor!, before: false, focus: null, revision: previous.revision + 1 }))
        return
      }
    }
    loadedVersion.current = sourceVersion
    const version=++request.current
    setLoading(true)
    setErr('')
    sessionService
      .TranscriptWindowAt(session.key,destination.at,destination.before,partOffset.current)
      .then(value=>{if(version===request.current){ displayedDestination.current=destination; setTr(value) }})
      .catch((e) => {if(version===request.current)setErr(String(e).slice(0, 300))})
      .finally(() => {if(version===request.current)setLoading(false)})
  }, [session.key, sourceVersion, destination.at, destination.before, destination.revision])

  useEffect(() => { load();return()=>{request.current++} }, [load])

  useEffect(() => {
    if (!tr || loading || err) return
    const version = request.current
    const frame = requestAnimationFrame(() => {
      if (version !== request.current || displayedDestination.current !== destination) return
      if(restoreScroll.current !== null && bodyRef.current) {
        findJump.current = null
        const anchor = restoreAnchor.current
        const element = anchor?.anchor === undefined ? null : bodyRef.current.querySelector<HTMLElement>(`[data-part-index="${anchor.anchor}"]`)
        if (element) bodyRef.current.scrollTop += element.getBoundingClientRect().top - bodyRef.current.getBoundingClientRect().top - (anchor?.offset ?? 0)
        else bodyRef.current.scrollTop=restoreScroll.current
        restoreScroll.current=null; restoreAnchor.current=null
      }
      else if(findJump.current) return
      else if(hitPart>=0)hitRef.current?.scrollIntoView({block:'start'})
      else if(destination.at<0&&latestRef.current)latestRef.current.scrollIntoView({block:'end'})
      else if(bodyRef.current)bodyRef.current.scrollTop=destination.at<0?bodyRef.current.scrollHeight:0
    })
    return () => cancelAnimationFrame(frame)
  }, [hitPart, destination.at, destination.revision, tr, loading, err])

  const copy = (text: string, tag: string) => {
    setActionError('')
    writeClipboard(text).then(() => {
      setCopied(tag)
      setTimeout(() => setCopied(''), 1500)
    }).catch(reason => setActionError(`复制失败：${String(reason)}`))
  }

  const exportMd = () => {
    pickOpenPath({
        CanChooseDirectories: true, CanChooseFiles: false, CanCreateDirectories: true,
        Title: '选择 Markdown 导出目录', ButtonText: '导出到此目录',
      }).then((dir) => {
        if (!dir || typeof dir !== 'string') return
        setExporting(true); setExportPath(''); setActionError('')
        notify?.('正在导出 Markdown…大会话需要几秒钟。')
        return sessionService.ExportMarkdown(session.key, dir).then(
          (p) => {
            const path = String(p)
            setExportPath(path)
            notify?.(`已导出 Markdown：${path}`, { tone: 'success', action: { label: '复制路径', run: () => { void writeClipboard(path) } } })
          },
          (reason) => { setActionError(`导出失败：${String(reason)}`); notify?.(`导出失败：${String(reason).slice(0, 160)}`, { tone: 'error' }) },
        ).finally(() => setExporting(false))
      }).catch(reason => setActionError(`导出失败：${String(reason)}`))
  }

  return (
    <div className={styles.wrap}>
      <div className={styles.head}>
        <div className={styles.headRow}>
          <Text title={session.title || '未命名会话'} className={styles.title} weight="semibold">{session.title || '未命名会话'}</Text>
          <div className={styles.headActions}>
            <Tooltip content={copied === 'title' ? '已复制标题' : '复制标题'} relationship="label">
              <Button
                appearance="subtle" size="small"
                icon={copied === 'title' ? <CheckmarkRegular /> : <CopyRegular />}
                onClick={() => copy(session.title, 'title')}
              />
            </Tooltip>
            <Tooltip content={exporting ? '正在导出…' : session.transcript ? '导出为 Markdown' : '该智能体的会话暂不可读，无法导出'} relationship="label">
              <Button size="small" appearance="subtle" icon={exporting ? <Spinner size="extra-tiny" /> : <ArrowDownloadRegular />} onClick={exportMd} disabled={!session.transcript || exporting} />
            </Tooltip>
            <Tooltip content={infoOpen ? '收起会话详情' : '展开会话详情'} relationship="label">
              <Button size="small" appearance="subtle" icon={<PanelRightRegular />} aria-expanded={infoOpen} aria-controls="session-details" onClick={onToggleInfo} />
            </Tooltip>
          </div>
        </div>
        <div className={styles.chips}>
          <span className="ad-reader-agent"><AgentMark agent={session.agent} size={14} />{m.label}</span>
          {session.project ? <span className="ad-reader-context" title={session.project}>{session.project}</span> : null}
          {session.account ? <span className="ad-reader-context" title={`账号：${session.account}`}>{session.account}</span> : null}
          <span className="ad-reader-count" title="消息按源记录统计；正文段还包括思考、工具与上下文，因此两者数量可能不同。">{session.messages} 条消息</span>
          <button className={styles.chipAdd} onClick={onOpenInfo} title="在会话信息中管理标签"><AddRegular fontSize={12} />{session.tags.length ? `${session.tags.length} 个标签` : '标签'}</button>
        </div>
      </div>

      <nav className="ad-reader-nav" aria-label="会话阅读导航">
        <Button size="small" appearance="subtle" icon={<ArrowUpRegular />} onClick={()=>navigate(0)} disabled={loading}>会话开头</Button>
        {prompts.length ? <>
          <Tooltip content="上一问" relationship="label"><Button size="small" appearance="subtle" icon={<ChevronLeftRegular />} aria-label="跳到上一问" disabled={loading||promptAt<=0} onClick={()=>jumpToPrompt(prompts[promptAt-1].index)} /></Tooltip>
          <span role="status" className="ad-reader-range" title={tr ? `当前窗口为第 ${tr.start+1}–${tr.start+tr.parts.length} 段，共 ${tr.total} 段（消息、思考、工具调用与结果各算一段）` : undefined}>{loading?'正在加载…':promptAt<0?`共 ${prompts.length} 问`:`第 ${promptAt+1} / ${prompts.length} 问`}</span>
          <Tooltip content="下一问" relationship="label"><Button size="small" appearance="subtle" icon={<ChevronRightRegular />} aria-label="跳到下一问" disabled={loading||promptAt>=prompts.length-1} onClick={()=>jumpToPrompt(prompts[promptAt+1].index)} /></Tooltip>
        </> : <>
          <Tooltip content="更早的内容" relationship="label"><Button size="small" appearance="subtle" icon={<ChevronLeftRegular />} aria-label="阅读更早内容" disabled={loading||!tr?.has_before} onClick={()=>navigate(tr?.start??0,true)} /></Tooltip>
          <span role="status" className="ad-reader-range" title="“段”是会话正文的一个片段：消息、思考、工具调用与结果各算一段">{loading?`正在加载…${tr?.total?`（${tr.total} 段）`:''}`:tr?.total?`第 ${tr.start+1}–${tr.start+tr.parts.length} 段，共 ${tr.total} 段`:'暂无正文'}</span>
          <Tooltip content="较新的内容" relationship="label"><Button size="small" appearance="subtle" icon={<ChevronRightRegular />} aria-label="阅读较新内容" disabled={loading||!tr?.has_after} onClick={()=>navigate((tr?.start??0)+(tr?.parts.length??0))} /></Tooltip>
        </>}
        <Tooltip content={findOpen ? '收起查找 (Esc)' : '查找当前会话 (Ctrl+F)'} relationship="label"><Button size="small" appearance={findOpen ? 'secondary' : 'subtle'} icon={<SearchRegular />} aria-label="查找当前会话" aria-pressed={findOpen} onClick={findOpen ? closeFind : openFind} /></Tooltip>
        {prompts.length > 1 ? <Tooltip content={preferences.promptRail ? '隐藏提问导航条' : '显示提问导航条：右侧每根刻度是一次提问，单击可跳转'} relationship="label">
          <Button size="small" appearance={preferences.promptRail ? 'secondary' : 'subtle'} icon={<TextBulletListLtrRegular />} aria-pressed={preferences.promptRail} aria-label="提问导航条" onClick={() => updatePreferences({ promptRail: !preferences.promptRail })} />
        </Tooltip> : null}
        <Button size="small" appearance={destination.at<0?'secondary':'subtle'} icon={<ArrowDownRegular />} onClick={()=>navigate(-1)} disabled={loading}>最新消息</Button>
      </nav>
      <div className="ad-reading-wrap">
      {findOpen ? <div className="ad-find" role="search" aria-label="会话内查找" onKeyDown={event => { if (event.key === 'Escape') { event.stopPropagation(); closeFind() } }}>
        <div className="ad-find-row">
          <SearchRegular className="ad-find-glyph" aria-hidden="true" />
          <input ref={findInput} className="ad-find-input" aria-label="查找当前会话" placeholder="查找当前会话…" value={findQuery} onChange={event => { cancelFindJump(); setFindQuery(event.target.value) }} onKeyDown={event => { if (event.nativeEvent.isComposing) return; if (event.key === 'Enter') { event.preventDefault(); moveFind(event.shiftKey ? -1 : 1) } }} />
          {findQuery ? <Tooltip content="清除关键词" relationship="label"><Button size="small" appearance="subtle" icon={<DismissCircleRegular />} aria-label="清除关键词" onClick={clearFind} /></Tooltip> : null}
          <span className="ad-find-count" role="status">{findBusy ? '正在查找…' : findError ? '查找失败' : !findQuery.trim() ? '' : !findHits.length ? '无匹配' : findIndex < 0 ? `${findHits.length} 段` : `${findIndex + 1} / ${findHits.length}`}</span>
          <Tooltip content="上一命中段 (Shift+Enter)" relationship="label"><Button size="small" appearance="subtle" icon={<ChevronUpRegular />} aria-label="上一处匹配" disabled={!findHits.length} onClick={() => moveFind(-1)} /></Tooltip>
          <Tooltip content="下一命中段 (Enter)" relationship="label"><Button size="small" appearance="subtle" icon={<ChevronDownRegular />} aria-label="下一处匹配" disabled={!findHits.length} onClick={() => moveFind(1)} /></Tooltip>
          <Tooltip content="收起查找，回到查找前的位置 (Esc)" relationship="label"><Button size="small" appearance="subtle" icon={<DismissRegular />} aria-label="收起查找" onClick={closeFind} /></Tooltip>
        </div>
        {findError ? <p className="ad-find-note" role="alert">{findError}</p> : findIndex >= 0 ? <p className="ad-find-note" role="status" title={`第 ${findHits[findIndex] + 1} 段：${findSnippets[findIndex]}`}>第 {findHits[findIndex] + 1} 段：{findSnippets[findIndex]}</p> : null}
      </div> : null}
      <div ref={bodyRef} tabIndex={-1} onScroll={event => {
        const body = event.currentTarget
        const top = body.getBoundingClientRect().top
        const elements = [...body.querySelectorAll<HTMLElement>('[data-part-index]')]
        const picked = selectVisibleAnchor(elements.map(element => ({
          partIndex: Number(element.dataset.partIndex),
          rectCount: element.getClientRects().length,
          bottom: element.getBoundingClientRect().bottom,
          folded: isPartFolded(element),
        })), top)
        const anchor = picked ? elements.find(element => Number(element.dataset.partIndex) === picked.partIndex) : undefined
        position.current = { ...position.current, scroll: body.scrollTop, anchor: picked?.partIndex, offset: anchor ? anchor.getBoundingClientRect().top - top : undefined, textOffset: anchor ? Number(anchor.dataset.textOffset) + 2000 : partOffset.current }
        if (picked) setViewPart(picked.partIndex)
      }} className={`ad-reading-body ${styles.body}`}>
        {pageContext && !loading ? <blockquote className="ad-page-context"><small>相邻窗口摘录 · 不计入当前段数</small>{pageContext}</blockquote> : null}
        {tr?.has_before && !loading ? <div className="ad-page-boundary"><Button size="small" onClick={() => navigate(tr.start, true)}>继续阅读更早内容</Button><span>当前从原始第 {tr.start + 1} 段开始；上一窗口紧接此处。</span></div> : null}
        {tr?.storage_warning ? <Text role="alert" size={200} block style={{ marginBottom: 12, color: tokens.colorPaletteRedForeground1 }}>{tr.storage_warning}</Text> : null}
        {tr?.retained ? <Text size={200} block style={{ marginBottom: 12, color: tokens.colorNeutralForeground3 }}>正在阅读 AgentDeck 永久保留的本地副本，上游原记录暂不可用。</Text> : null}
        {tr && !loading && hitPart >= 0 && (hitPart < tr.start || hitPart >= tr.start+tr.parts.length || tr.parts[hitPart-tr.start]?.cut) ? <Text size={200} block style={{ marginBottom: 12, color: tokens.colorNeutralForeground3 }}>本段尚有未加载内容，可使用段内前文、后文按钮继续阅读，也可导出完整 Markdown。</Text> : null}
        {tr?.cut ? <Text size={200} block style={{ marginBottom: 12, color: tokens.colorNeutralForeground3 }}>会话预览达到读取上限，部分内容未加载。</Text> : null}
        {loading ? (
          <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', gap: 8, padding: 24, color: tokens.colorNeutralForeground3 }}><Spinner size="tiny" /><Text size={200}>正在加载会话{session.messages ? `（约 ${session.messages} 条消息）` : ''}…</Text></div>
        ) : !session.transcript ? (
          // 这个智能体的会话本就不在可读范围内（后端的 transcript 标记与
          // HasTranscript 同源），不是读取失败：说清限制，也不给按了没用的「重试」。
          <Text size={300} style={{ color: tokens.colorNeutralForeground3, overflowWrap: 'anywhere' }}>
            AgentDeck 目前无法读取 {m.label} 的会话正文。会话的标题、项目、时间与收藏标记仍然可用。
          </Text>
        ) : err ? (
          <div className={styles.errRow}>
            <Text size={300} style={{ color: tokens.colorPaletteRedForeground1, overflowWrap: 'anywhere', minWidth: 0 }}>
              {err}
            </Text>
            <Button size="small" icon={<ArrowClockwiseRegular />} onClick={load} style={{ flexShrink: 0 }}>重试</Button>
          </div>
        ) : tr ? (
          transcriptGroups(tr.parts, tr.start).map(group => <ProcessGroup key={group.start} process={group.process} count={group.parts.length} summary={processSummary(group.parts)} reveal={revealPart >= group.start && revealPart < group.start + group.parts.length} revision={destination.revision} boundary={group.process && ((group.start === tr.start && tr.has_before) || (group.start + group.parts.length === tr.start + tr.parts.length && tr.has_after))}>
          {group.parts.map((p, offset) => {
            const partIndex=group.start+offset
            const i=partIndex-tr.start
            const hit = partIndex === hitPart
            const reveal = partIndex === revealPart
            const setHitRef = (el: HTMLElement | null) => { if (hit) hitRef.current = el; if(i===latestIndex)latestRef.current=el }
            const isUser = p.role === 'user'
            const folded = foldedContent(p)
            // 图片与同一说话人相邻的段落属于同一条消息：不再另起头像与署名行
            const prev = i > 0 ? tr.parts[i - 1] : undefined
            const cont = !folded && !!prev && prev.role === p.role && (p.kind === 'image' || prev.kind === 'image')
            const time = (p as { at?: string }).at
            return (
              <div key={partIndex} data-part-index={partIndex} data-text-offset={p.omitted_before} ref={setHitRef} className={mergeClasses('ad-message', cont && 'ad-message-cont', folded ? styles.processMsg : styles.msg, hit && styles.hit)}>
                  {!folded ? <div className={styles.avatarCol} style={cont ? { visibility: 'hidden' } : undefined}>
                    {isUser ? (
                      <span className={styles.userAvatar}><PersonRegular fontSize={15} /></span>
                    ) : p.role === 'tool' ? (
                      <span className={styles.userAvatar}><WrenchRegular fontSize={15} /></span>
                    ) : (
                      <AgentMark agent={session.agent} size={26} />
                    )}
                  </div> : null}
                  <div className={mergeClasses(styles.msgBody, !folded && isUser && styles.userMessage)}>
                    {!folded && !cont ? <div className={styles.msgHead}>
                      <span className={styles.roleName}>{isUser ? '你' : p.role === 'tool' ? '工具' : p.kind === 'card' ? '飞书卡片' : m.label}</span>
                      {time ? <span className={styles.msgTime}>{fmtTime(time)}</span> : null}
                      {p.model && !isUser ? <span className={styles.msgTime}>{p.model}</span> : null}
                      <button className={styles.msgCopy} onClick={() => copy(p.text, String(i))} title="复制此段">
                        {copied === String(i) ? <CheckmarkRegular fontSize={13} /> : <CopyRegular fontSize={13} />}
                      </button>
                    </div> : null}
                    {folded ? (
                      <ProcessContent content={folded} reveal={reveal} revealToken={destination.revision} cut={p.cut} styles={styles} meta={[p.role === 'tool' ? '工具' : m.label, time ? fmtTime(time) : '', p.model].filter(Boolean).join(' · ')}>
                        {folded.monospace ? <CodeArea raw={p.text} styles={styles} theme={theme} head="" scroll foldLong={false} /> : renderRichText(p.text, styles, theme, reveal, destination.revision)}
                      </ProcessContent>
                    ) : renderRichText(p.text, styles, theme, reveal, destination.revision)}
                    {p.omitted_before ? <div><Text size={200}>本段前 {p.omitted_before} 个字符未加载。</Text><Button size="small" onClick={() => { cancelFindJump(); partOffset.current = Math.max(0, p.omitted_before - 6000); restoreScroll.current = null; restoreAnchor.current = null; setDestination(previous => ({ at: partIndex, before: false, focus: partIndex, revision: previous.revision + 1 })) }}>读取本段前文</Button></div> : null}
                    {p.cut ? <Button size="small" onClick={() => { cancelFindJump(); partOffset.current = p.omitted_before + Array.from(p.text).length; restoreScroll.current = null; restoreAnchor.current = null; setDestination(previous => ({ at: partIndex, before: false, focus: partIndex, revision: previous.revision + 1 })) }}>读取本段后文</Button> : null}
                    {!folded && p.cut ? <Text size={200} style={{ color: tokens.colorNeutralForeground3 }}>此段还有 {p.cut} 个字符未加载</Text> : null}
                  </div>
                  {folded ? <button className={styles.msgCopy} style={{ marginTop: 9 }} onClick={() => copy(p.text, String(i))} title="复制原文" aria-label={`复制${folded.label}原文`}>
                    {copied === String(i) ? <CheckmarkRegular fontSize={13} /> : <CopyRegular fontSize={13} />}
                  </button> : null}
              </div>
            )
          })}</ProcessGroup>)
        ) : null}
        {tr?.has_after && !loading ? <div className="ad-page-boundary"><span>已读至原始第 {tr.start + tr.parts.length} 段；下一窗口紧接此处。</span><Button size="small" onClick={() => navigate(tr.start + tr.parts.length)}>继续阅读后续内容</Button></div> : null}
      </div>
      {tr && prompts.length > 1 && preferences.promptRail ? <PromptRail prompts={prompts} total={tr.total} current={promptAt} onJump={jumpToPrompt} /> : null}
      </div>

      {exportPath ? <div role="status" style={{ padding: '8px 24px', fontSize: 12, overflowWrap: 'anywhere' }}>Markdown 已保存：{exportPath} <Button size="small" onClick={() => copy(exportPath, 'export')}>{copied === 'export' ? '已复制路径' : '复制路径'}</Button></div> : null}
      {actionError ? <div role="alert" style={{ padding: '8px 24px', color: tokens.colorPaletteRedForeground1, fontSize: 12 }}>{actionError}</div> : null}
      <div className={`ad-message-actions ${styles.bottom}`}>
        {session.resume && !tr?.retained ? (
          <>
            <Menu positioning="above-start">
              <MenuTrigger disableButtonEnhancement>
                {(triggerProps) => <Tooltip content={`在 ${m.label} 终端中继续此会话；右侧箭头可换一个目录继续`} relationship="label">
                  <SplitButton size="small" appearance="primary" disabled={actionBusy} icon={<OpenRegular />}
                    menuButton={triggerProps} aria-label="继续会话选项"
                    primaryActionButton={{ onClick: () => void runAction(async () => { await resumeWithLocation(session.key, 'resume') }) }}>{actionBusy ? '正在打开…' : '继续会话'}</SplitButton>
                </Tooltip>}
              </MenuTrigger>
              <MenuPopover><MenuList>
                <MenuItem icon={<FolderArrowRightRegular />} disabled={session.source === 'wsl'} onClick={() => void runAction(async () => { await resumeInOtherDirectory(session.key, session.cwd) })}>在其他目录继续…</MenuItem>
              </MenuList></MenuPopover>
            </Menu>
            <Button size="small" appearance="subtle" icon={<CopyRegular />} disabled={actionBusy}
              onClick={() => void runAction(async () => { await resumeWithLocation(session.key, 'copy') })}>复制恢复命令</Button>
          </>
        ) : session.agent === 'claude' && session.source === 'retained' ? (
          <Tooltip content="Claude Code 已删除此会话的原始记录。可以使用 AgentDeck 保留的副本重建后继续，或新建会话并附带历史记录" relationship="description">
            <Button size="small" appearance="primary" icon={<OpenRegular />} onClick={() => openRebuild({ key: session.key, title: session.title, cwd: session.cwd })}>继续会话…</Button>
          </Tooltip>
        ) : (
          <Text size={200} style={{ color: tokens.colorNeutralForeground3 }}>此记录支持阅读、搜索与导出</Text>
        )}
        <Button size="small" appearance="subtle" icon={<ArrowDownloadRegular />} onClick={exportMd} disabled={!session.transcript}>导出 Markdown</Button>
      </div>
    </div>
  )
}

// Markdown/GFM 排版，代码块保留行号、高亮、复制和按需展开。

type Styles = ReturnType<typeof useStyles>

function ProcessGroup({ process, count, summary, reveal, revision, boundary, children }: { process: boolean; count: number; summary: string; reveal: boolean; revision: number; boundary: boolean; children: ReactNode }) {
  const { preferences } = usePreferences()
  const [open, setOpen] = useState(reveal || !preferences.foldProcesses)
  useEffect(() => { if (reveal) setOpen(true) }, [reveal, revision])
  useEffect(() => setOpen(reveal || !preferences.foldProcesses), [preferences.foldProcesses])
  if (!process) return <>{children}</>
  return <details className="ad-process-group" open={open} onToggle={event => setOpen(event.currentTarget.open)}>
    <summary>过程记录 · {count} 段 · {summary}{boundary ? ' · 可能承接相邻窗口' : ''}</summary>
    {boundary ? <p className="ad-source-note">相邻窗口可能还有过程记录；此分组仅表示连续段落。</p> : null}
    {children}
  </details>
}

function ProcessContent({ content, reveal, revealToken, cut, styles, meta, children }: { content: FoldedContent; reveal: boolean; revealToken: number; cut?: number; styles: Styles; meta: string; children: ReactNode }) {
  const {preferences}=usePreferences()
  const [expanded, setExpanded] = useState(reveal||!preferences.foldProcesses)
  useEffect(()=>setExpanded(reveal||!preferences.foldProcesses),[preferences.foldProcesses])
  useEffect(() => { if (reveal) setExpanded(true) }, [reveal, revealToken])
  return <details className={mergeClasses('ad-part-fold', styles.fold)} open={expanded} onToggle={event => setExpanded(event.currentTarget.open)}>
    <summary className={styles.foldSummary} title={`${content.label} · ${meta}`}>
      <ChevronRightRegular className="ad-fold-chevron" />
      <span className={styles.foldLabel}>{content.label}</span>
      <span className={styles.foldPreview}>{content.preview}</span>
      <span className={styles.foldCount}>{content.lines} 行{cut ? ' · 已截断' : ''}</span>
    </summary>
    {expanded ? <div className={styles.foldBody}>{children}{cut ? <Text size={200} block>此段还有 {cut} 个字符未加载</Text> : null}</div> : null}
  </details>
}

type MarkdownSettings = { styles: Styles; theme: 'light' | 'dark'; reveal: boolean; revealToken: number; openLink: (url: string) => void }
const MarkdownContext = createContext<MarkdownSettings | null>(null)
const markdownPlugins = [remarkGfm]

function MarkdownCode({ className, children }: ComponentProps<'code'>) {
  const context = useContext(MarkdownContext)
  const raw = String(children ?? '')
  return context && (className?.startsWith('language-') || raw.endsWith('\n')) ? (
    <CodeArea raw={markdownCodeText(raw)} styles={context.styles} theme={context.theme} head={className?.replace(/^language-/, '') || ''} reveal={context.reveal} revealToken={context.revealToken} />
  ) : <code>{children}</code>
}
function MarkdownLink({ href, children }: ComponentProps<'a'>) {
  const context = useContext(MarkdownContext)
  if (href?.startsWith('#')) return <a href={href}>{children}</a>
  if (!href || !/^https?:\/\//i.test(href)) return <span>{children}</span>
  return <a href={href} title={href} onClick={event => { event.preventDefault(); context?.openLink(href) }}>{children}</a>
}
// 已导入的 ChatGPT 图片：只认 /_chatgpt/<账号>/<内容哈希>.<扩展名> 这一种本地地址，
// 由桌面端的资源中间件提供；其余图片（尤其是远程地址）一律不加载，只显示占位。
const localImage = /^\/_chatgpt\/[0-9a-f]{64}\/[0-9a-f]{64}\.(png|jpg|gif|webp)$/
function MarkdownImage({ src, alt }: ComponentProps<'img'>) {
  if (typeof src === 'string' && localImage.test(src)) return <img className="ad-md-local-image" src={src} alt={alt || '图片'} loading="lazy" decoding="async" />
  return <span className="ad-md-image">图片：{alt || '附件'}{typeof src === 'string' && /^https?:\/\//i.test(src) ? <> · <MarkdownLink href={src}>查看图片</MarkdownLink></> : null}</span>
}
const markdownComponents: Components = {
  pre: ({ children }) => <div className="ad-md-code">{children}</div>,
  code: MarkdownCode,
  a: MarkdownLink,
  img: MarkdownImage,
  table: ({ children }) => <div className="ad-md-table" tabIndex={0} role="region" aria-label="表格，可横向滚动"><table>{children}</table></div>,
}
function MarkdownContent({ text, styles, theme, reveal, revealToken }: { text: string; styles: Styles; theme: 'light' | 'dark'; reveal: boolean; revealToken: number }) {
  const [error, setError] = useState('')
  useEffect(() => setError(''), [text])
  const rendered = useMemo(() => <Markdown remarkPlugins={markdownPlugins} components={markdownComponents}>{text}</Markdown>, [text])
  return <MarkdownContext.Provider value={{ styles, theme, reveal, revealToken, openLink: url => { void openExternal(url).catch(reason => setError(`链接打开失败：${String(reason).slice(0, 160)}`)) } }}>
    <div className="ad-markdown">{rendered}</div>
    {error ? <Text size={200} role="alert" style={{ color: tokens.colorPaletteRedForeground1 }}>{error}</Text> : null}
  </MarkdownContext.Provider>
}
function renderRichText(text: string, styles: Styles, theme: 'light' | 'dark', reveal = false, revealToken = 0) {
  return <MarkdownContent text={text} styles={styles} theme={theme} reveal={reveal} revealToken={revealToken} />
}

// 设置预览复用正文相同的 Markdown、过程折叠和代码渲染器。
export function ReadingPreview() {
  const styles = useStyles()
  const theme = useTheme()
  const sample = '### 会话阅读预览\n\n正文采用当前字号、行距与阅读宽度。支持 **重点标记** 和路径 `src/session.ts`。\n\n```ts\nconst session = { title: "示例会话" }\nconsole.log(session.title)\n```'
  const process = { role: 'assistant', kind: 'thinking', text: '核对会话来源，再读取正文。' }
  return <div className="ad-preview-document" style={{ maxWidth: 'var(--ad-reader-width)' }}>
    {renderRichText(sample, styles, theme)}
    <ProcessGroup process count={1} summary="思考过程 1" reveal={false} revision={0} boundary={false}>
      <ProcessContent content={foldedContent(process)!} reveal={false} revealToken={0} styles={styles} meta="示例">{renderRichText(process.text, styles, theme)}</ProcessContent>
    </ProcessGroup>
  </div>
}

// CodeArea:等宽代码区(标题栏 + 语言徽标 + 行号槽 + 关键字/字符串/注释/数字着色 + 复制)。
// head 显式给空串表示"无标题"(工具输出),此时标题栏只显示占位标签与复制。
function CodeArea({ raw, styles, theme, head, scroll, reveal = false, revealToken = 0, foldLong = true }: {
  raw: string
  styles: Styles
  theme: 'light' | 'dark'
  head?: string
  scroll?: boolean
  reveal?: boolean
  revealToken?: number
  foldLong?: boolean
}) {
  const [copied, setCopied] = useState(false)
  const [copyError, setCopyError] = useState('')

  const title = head ?? ''
  const body = raw
  // 围栏头为语言名时显示徽标，文件路径则显示文件名。
  let lang = ''
  let name = title
  if (title) {
    const lower = title.toLowerCase()
    const ext = lower.includes('.') ? lower.slice(lower.lastIndexOf('.') + 1) : ''
    if (!lower.includes('.') && !lower.includes('/') && LANG_ALIAS[lower]) {
      lang = LANG_ALIAS[lower]
      name = ''
    } else {
      lang = LANG_ALIAS[ext] ?? ''
    }
  }
  const lines = body.split('\n')
  const bodyId = useId()
  const long = foldLong && isLongCode(body)
  const [expanded, setExpanded] = useState(reveal)
  const [fullHeight, setFullHeight] = useState(false)
  useEffect(() => { if (reveal) setExpanded(true) }, [reveal, revealToken])
  const shown = true
  const previewLines = long && !expanded ? lines.slice(0, 12) : lines

  const copy = () => {
    setCopyError('')
    writeClipboard(body).then(() => {
      setCopied(true)
      setTimeout(() => setCopied(false), 1500)
    }).catch(reason => setCopyError(`复制失败：${String(reason)}`))
  }

  return (
    <div className={styles.codeBlock}>
      <div className={styles.codeHead} data-find-ignore>
        {lang ? <span className={styles.langBadge}>{lang}</span> : null}
        {name ? <span className={styles.codeName} title={name}>{name}</span> : <Text size={200} style={{ color: tokens.colorNeutralForeground3 }}>{head === '' ? '原始内容' : '代码'}</Text>}
        <span className={styles.foldCount}>{lines.length} 行</span>
        {long ? <button className={styles.codeToggle} aria-expanded={expanded} aria-controls={bodyId} onClick={() => setExpanded(value => !value)}>{expanded ? '收起为预览' : '展开完整代码'}</button> : null}
        {long && expanded ? <button className={styles.codeToggle} onClick={() => setFullHeight(value => !value)}>{fullHeight ? '限高阅读' : '全部展开'}</button> : null}
        <button className={styles.codeCopy} onClick={copy}>
          {copied ? <CheckmarkRegular fontSize={12} /> : <CopyRegular fontSize={12} />}
          {copied ? '已复制' : '复制'}
        </button>
      </div>
      <div id={bodyId} hidden={!shown}>{shown ? <div className={styles.codeBody} style={(scroll || (long && expanded && !fullHeight)) ? { maxHeight: 360, overflowY: 'auto' } : undefined}>
        <div className={styles.gutter} data-find-ignore>
          {previewLines.map((_, i) => <div key={i}>{i + 1}</div>)}
        </div>
        <div className={styles.codeText} data-find-code>
          {previewLines.map((l, i) => <div key={i} data-code-line>{l ? highlight(l, theme) : ' '}</div>)}
        </div>
      </div> : null}</div>
      {copyError ? <Text role="alert" size={200} style={{ color: tokens.colorPaletteRedForeground1 }}>{copyError}</Text> : null}
      {long && !expanded ? <div className="ad-source-note">显示前 12 / {lines.length} 行；复制包含完整已加载代码。</div> : null}
    </div>
  )
}

// 语言/扩展名 → 标题栏徽标文字(概念图里的 [JS] / [GO] 小色块)。
const LANG_ALIAS: Record<string, string> = {
  js: 'JS', mjs: 'JS', cjs: 'JS', javascript: 'JS',
  jsx: 'JSX', ts: 'TS', tsx: 'TSX', typescript: 'TS',
  go: 'GO', py: 'PY', python: 'PY', rb: 'RB', rs: 'RS', java: 'JAVA',
  kt: 'KT', swift: 'SWIFT', cs: 'C#', cpp: 'C++', cc: 'C++', c: 'C', h: 'C',
  sh: 'SH', bash: 'SH', zsh: 'SH', shell: 'SH', ps1: 'PS', powershell: 'PS',
  json: 'JSON', jsonc: 'JSON', yml: 'YAML', yaml: 'YAML', toml: 'TOML', ini: 'INI',
  md: 'MD', markdown: 'MD', sql: 'SQL', html: 'HTML', htm: 'HTML', css: 'CSS',
  scss: 'SCSS', xml: 'XML', diff: 'DIFF', patch: 'DIFF', txt: 'TXT', text: 'TXT',
}
