import { useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Alert, App as AntApp, Button, Card, Drawer, Empty, Flex, Input, InputNumber, Modal,
  Popconfirm, Progress, Select, Space, Spin, Statistic, Switch, Table, Tabs, Tag, Typography,
} from 'antd'
import {
  ApartmentOutlined, BookOutlined, CloudDownloadOutlined, CloudServerOutlined,
  DeleteOutlined, EditOutlined, ExportOutlined, FilePdfOutlined, FolderOpenOutlined,
  PlusOutlined, ReadOutlined, ReloadOutlined, UploadOutlined,
} from '@ant-design/icons'
import { api, type Textbook, type TextbookCatalogEntry } from './api/client'
import { useAuth } from './auth'
import {
  buildPdfViewerSrc,
  cacheStatusMeta,
  computeReadingPercent,
  formatBytes,
  formatReadingProgressLabel,
  stageColor,
  TEXTBOOK_STAGES,
  validateUploadPdfInput,
} from './textbooksModel'

export default function TextbooksPage() {
  const { activeUser } = useAuth()
  return <TextbooksWorkspace key={activeUser?.id} />
}

function TextbooksWorkspace() {
  const { activeUser, canWrite } = useAuth()
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const { message } = AntApp.useApp()

  const [activeTab, setActiveTab] = useState<'shelf' | 'catalog'>('shelf')

  // Shelf filters
  const [shelfStage, setShelfStage] = useState<string>('')
  const [shelfSubject, setShelfSubject] = useState<string>('')
  const [shelfKeyword, setShelfKeyword] = useState<string>('')
  const [shelfCachedOnly, setShelfCachedOnly] = useState<boolean>(false)
  const [shelfPage, setShelfPage] = useState<number>(1)

  // Catalog filters
  const [catStage, setCatStage] = useState<string>('')
  const [catSubject, setCatSubject] = useState<string>('')
  const [catEdition, setCatEdition] = useState<string>('')
  const [catKeyword, setCatKeyword] = useState<string>('')
  const [catCachedOnly, setCatCachedOnly] = useState<boolean>(false)
  const [catPage, setCatPage] = useState<number>(1)
  const [busyPath, setBusyPath] = useState<string>('')
  const [busyBookId, setBusyBookId] = useState<number | null>(null)

  // Reader drawer state
  const [readerBook, setReaderBook] = useState<Textbook | null>(null)
  const [readerOpen, setReaderOpen] = useState<boolean>(false)
  const [readerBlobUrl, setReaderBlobUrl] = useState<string>('')
  const [readerLoading, setReaderLoading] = useState<boolean>(false)
  const [readerError, setReaderError] = useState<string>('')
  const [viewerPage, setViewerPage] = useState<number>(1)
  const [editCurrentPage, setEditCurrentPage] = useState<number>(1)
  const [editTotalPages, setEditTotalPages] = useState<number>(0)
  const [editNotes, setEditNotes] = useState<string>('')
  const [editDomainId, setEditDomainId] = useState<number | undefined>(undefined)
  const [studyMinutes, setStudyMinutes] = useState<number>(25)
  const [studySummary, setStudySummary] = useState<string>('')
  const readerUrlRef = useRef<string>('')

  // Modals: Upload local PDF / Quick Edit / Log Study
  const [uploadOpen, setUploadOpen] = useState<boolean>(false)
  const [uploadFile, setUploadFile] = useState<File | null>(null)
  const [uploadTitle, setUploadTitle] = useState<string>('')
  const [uploadStage, setUploadStage] = useState<string>('自定义')
  const [uploadSubject, setUploadSubject] = useState<string>('综合')
  const [uploadEdition, setUploadEdition] = useState<string>('')
  const [uploadGrade, setUploadGrade] = useState<string>('')
  const [uploadDomainId, setUploadDomainId] = useState<number | undefined>(undefined)
  const [uploadTags, setUploadTags] = useState<string>('')
  const [uploadNotes, setUploadNotes] = useState<string>('')

  const [editModalBook, setEditModalBook] = useState<Textbook | null>(null)
  const [modalTitle, setModalTitle] = useState<string>('')
  const [modalEdition, setModalEdition] = useState<string>('')
  const [modalGrade, setModalGrade] = useState<string>('')
  const [modalDomainId, setModalDomainId] = useState<number | undefined>(undefined)
  const [modalTags, setModalTags] = useState<string>('')

  const [logModalBook, setLogModalBook] = useState<Textbook | null>(null)
  const [modalLogMinutes, setModalLogMinutes] = useState<number>(30)
  const [modalLogSummary, setModalLogSummary] = useState<string>('')

  const domainsQuery = useQuery({
    queryKey: ['domains', activeUser?.id],
    queryFn: api.domains,
  })

  const shelfQuery = useQuery({
    queryKey: ['textbooks', activeUser?.id, shelfStage, shelfSubject, shelfKeyword, shelfCachedOnly, shelfPage],
    queryFn: () => api.textbooks({
      stage: shelfStage || undefined,
      subject: shelfSubject || undefined,
      q: shelfKeyword.trim() || undefined,
      cached_only: shelfCachedOnly || undefined,
      page: shelfPage,
      page_size: 24,
    }),
  })

  const catalogQuery = useQuery({
    queryKey: ['textbook-catalog', activeUser?.id, catStage, catSubject, catEdition, catKeyword, catCachedOnly, catPage],
    queryFn: () => api.textbookCatalog({
      stage: catStage || undefined,
      subject: catSubject || undefined,
      edition: catEdition || undefined,
      q: catKeyword.trim() || undefined,
      cached_only: catCachedOnly || undefined,
      page: catPage,
      page_size: 20,
    }),
  })

  const invalidateAll = () => {
    void queryClient.invalidateQueries({ queryKey: ['textbooks'] })
    void queryClient.invalidateQueries({ queryKey: ['textbook-catalog'] })
  }

  const revokeReaderBlob = () => {
    if (readerUrlRef.current) {
      URL.revokeObjectURL(readerUrlRef.current)
      readerUrlRef.current = ''
    }
    setReaderBlobUrl('')
  }

  useEffect(() => () => {
    if (readerUrlRef.current) {
      URL.revokeObjectURL(readerUrlRef.current)
    }
  }, [])

  const loadPdfIntoReader = async (book: Textbook, signal?: AbortSignal) => {
    setReaderLoading(true)
    setReaderError('')
    try {
      const blob = await api.textbookFileBlob(book.id, signal)
      if (signal?.aborted) return
      const nextUrl = URL.createObjectURL(blob)
      if (readerUrlRef.current) {
        URL.revokeObjectURL(readerUrlRef.current)
      }
      readerUrlRef.current = nextUrl
      setReaderBlobUrl(nextUrl)
    } catch (err) {
      if (signal?.aborted) return
      setReaderError(err instanceof Error ? err.message : 'PDF 加载失败，请确认已完成本地缓存')
    } finally {
      if (!signal?.aborted) setReaderLoading(false)
    }
  }

  const openReaderForBook = (book: Textbook) => {
    setReaderBook(book)
    setViewerPage(Math.max(1, book.current_page || 1))
    setEditCurrentPage(Math.max(1, book.current_page || 1))
    setEditTotalPages(book.total_pages || 0)
    setEditNotes(book.notes || '')
    setEditDomainId(book.linked_domain_id ?? undefined)
    setStudySummary('')
    setReaderOpen(true)
  }

  useEffect(() => {
    if (!readerOpen || !readerBook) return
    const controller = new AbortController()
    void loadPdfIntoReader(readerBook, controller.signal)
    return () => controller.abort()
  }, [readerOpen, readerBook?.id])

  const syncCatalog = useMutation({
    mutationFn: api.syncTextbookCatalog,
    onSuccess: (res) => {
      message.success(`目录索引已更新：共 ${res.total_books} 本教材（含 ${res.split_books} 本分片大书）`)
      void queryClient.invalidateQueries({ queryKey: ['textbook-catalog'] })
    },
    onError: (err: Error) => message.error(err.message),
  })

  const importBook = useMutation({
    mutationFn: (vars: { source_path: string; download_now: boolean }) => api.importTextbook(vars),
    onMutate: (vars) => setBusyPath(vars.source_path),
    onSettled: () => setBusyPath(''),
    onSuccess: (book, vars) => {
      invalidateAll()
      message.success(
        vars.download_now
          ? `已缓存并加入书架：《${book.title}》（${formatBytes(book.file_size_bytes)}）`
          : `已加入书架：《${book.title}》，后续可按需下载`,
      )
      if (vars.download_now) {
        setActiveTab('shelf')
      }
    },
    onError: (err: Error) => message.error(err.message),
  })

  const downloadCache = useMutation({
    mutationFn: (id: number) => api.downloadTextbookCache(id),
    onMutate: (id) => setBusyBookId(id),
    onSettled: () => setBusyBookId(null),
    onSuccess: (updated) => {
      invalidateAll()
      if (readerBook?.id === updated.id) {
        setReaderBook(updated)
      }
      message.success(`本地缓存就绪：《${updated.title}》`)
    },
    onError: (err: Error) => message.error(err.message),
  })

  const evictCache = useMutation({
    mutationFn: (id: number) => api.evictTextbookCache(id),
    onMutate: (id) => setBusyBookId(id),
    onSettled: () => setBusyBookId(null),
    onSuccess: (updated) => {
      invalidateAll()
      if (readerBook?.id === updated.id) {
        setReaderBook(updated)
        revokeReaderBlob()
      }
      message.success(`已释放本地缓存（保留页码与笔记）：《${updated.title}》`)
    },
    onError: (err: Error) => message.error(err.message),
  })

  const deleteBook = useMutation({
    mutationFn: (vars: { id: number; deleteFile: boolean }) => api.deleteTextbook(vars.id, vars.deleteFile),
    onSuccess: (_res, vars) => {
      invalidateAll()
      if (readerBook?.id === vars.id) {
        setReaderOpen(false)
        setReaderBook(null)
        revokeReaderBlob()
      }
      message.success('已从教材书架移除')
    },
    onError: (err: Error) => message.error(err.message),
  })

  const uploadMutation = useMutation({
    mutationFn: (formData: FormData) => api.uploadTextbook(formData),
    onSuccess: (book) => {
      invalidateAll()
      setUploadOpen(false)
      setUploadFile(null)
      setUploadTitle('')
      setUploadEdition('')
      setUploadGrade('')
      setUploadTags('')
      setUploadNotes('')
      message.success(`已上传并加入书架：《${book.title}》`)
      openReaderForBook(book)
    },
    onError: (err: Error) => message.error(err.message),
  })

  const updateMutation = useMutation({
    mutationFn: (vars: { id: number; body: Parameters<typeof api.updateTextbook>[1] }) => api.updateTextbook(vars.id, vars.body),
    onSuccess: (updated) => {
      invalidateAll()
      if (readerBook?.id === updated.id) {
        setReaderBook(updated)
        setViewerPage(updated.current_page)
        setEditCurrentPage(updated.current_page)
        setEditTotalPages(updated.total_pages)
      }
      setEditModalBook(null)
      message.success('已保存教材信息与阅读进度')
    },
    onError: (err: Error) => message.error(err.message),
  })

  const logStudyMutation = useMutation({
    mutationFn: (vars: { id: number; duration_minutes: number; summary: string; current_page?: number; total_pages?: number }) =>
      api.logTextbookStudy(vars.id, {
        duration_minutes: vars.duration_minutes,
        summary: vars.summary,
        current_page: vars.current_page,
        total_pages: vars.total_pages,
      }),
    onSuccess: () => {
      invalidateAll()
      void queryClient.invalidateQueries({ queryKey: ['logs'] })
      void queryClient.invalidateQueries({ queryKey: ['overview'] })
      setLogModalBook(null)
      setStudySummary('')
      setModalLogSummary('')
      message.success('已记入学习记录与热力图统计')
    },
    onError: (err: Error) => message.error(err.message),
  })

  const handleOpenOrDownload = async (book: Textbook) => {
    if (book.is_cached) {
      openReaderForBook(book)
      return
    }
    if (!canWrite || book.source_type !== 'chinatextbook') {
      message.warning('该教材尚未缓存到本地')
      return
    }
    try {
      const updated = await downloadCache.mutateAsync(book.id)
      openReaderForBook(updated)
    } catch {
      // handled in mutation onError
    }
  }

  const handleUploadSubmit = () => {
    const fileErr = validateUploadPdfInput(uploadFile)
    if (fileErr) {
      message.error(fileErr)
      return
    }
    const fd = new FormData()
    fd.append('file', uploadFile!)
    if (uploadTitle.trim()) fd.append('title', uploadTitle.trim())
    if (uploadStage.trim()) fd.append('stage', uploadStage.trim())
    if (uploadSubject.trim()) fd.append('subject', uploadSubject.trim())
    if (uploadEdition.trim()) fd.append('edition', uploadEdition.trim())
    if (uploadGrade.trim()) fd.append('grade', uploadGrade.trim())
    if (uploadTags.trim()) fd.append('tags', uploadTags.trim())
    if (uploadNotes.trim()) fd.append('notes', uploadNotes.trim())
    if (uploadDomainId) fd.append('linked_domain_id', String(uploadDomainId))
    uploadMutation.mutate(fd)
  }

  const shelfBooks = shelfQuery.data?.items || []
  const shelfStats = useMemo(() => {
    let cachedCount = 0
    let cachedBytes = 0
    let latestTitle = '暂无'
    let latestTs = 0
    for (const b of shelfBooks) {
      if (b.is_cached) {
        cachedCount++
        cachedBytes += b.file_size_bytes
      }
      if (b.last_read_at) {
        const ts = Date.parse(b.last_read_at)
        if (ts > latestTs) {
          latestTs = ts
          latestTitle = b.title
        }
      }
    }
    return { total: shelfQuery.data?.total ?? shelfBooks.length, cachedCount, cachedBytes, latestTitle }
  }, [shelfBooks, shelfQuery.data?.total])

  const shelfSubjects = useMemo(() => {
    const s = new Set<string>()
    for (const b of shelfBooks) {
      if (b.subject) s.add(b.subject)
    }
    return [...s]
  }, [shelfBooks])

  const domainOptions = useMemo(
    () => (domainsQuery.data || []).map(d => ({ value: d.id, label: d.name })),
    [domainsQuery.data],
  )

  const handleOpenEntryFromCatalog = async (entry: TextbookCatalogEntry) => {
    if (entry.shelf_book_id) {
      try {
        const book = await api.textbook(entry.shelf_book_id)
        await handleOpenOrDownload(book)
      } catch (err) {
        message.error(err instanceof Error ? err.message : '打开教材失败')
      }
      return
    }
    if (!canWrite) return
    const created = await importBook.mutateAsync({ source_path: entry.source_path, download_now: true })
    openReaderForBook(created)
  }

  return (
    <>
      <div className="page-title">
        <div>
          <Typography.Title level={2}>中国教材与教程库</Typography.Title>
          <Typography.Paragraph>
            集成 TapXWorld/ChinaTextbook（小学、五四制、初中、高中、大学及习题），零全量拉取，支持按需缓存、分片自动合并、内置阅读与学习档案联动。
          </Typography.Paragraph>
        </div>
        <Space wrap>
          {canWrite && (
            <Button type="primary" icon={<UploadOutlined />} onClick={() => setUploadOpen(true)}>
              上传本地 PDF
            </Button>
          )}
          <Button
            icon={<CloudServerOutlined />}
            onClick={() => setActiveTab(activeTab === 'shelf' ? 'catalog' : 'shelf')}
          >
            {activeTab === 'shelf' ? '浏览 ChinaTextbook 目录' : '返回我的书架'}
          </Button>
        </Space>
      </div>

      {!canWrite && (
        <Alert
          type="info"
          showIcon
          style={{ marginBottom: 16 }}
          title="当前为陪伴只读视角，可在线浏览与阅读已缓存 PDF 教材，不能下载、修改或删除。"
        />
      )}

      <Tabs
        activeKey={activeTab}
        onChange={key => setActiveTab(key as 'shelf' | 'catalog')}
        items={[
          {
            key: 'shelf',
            label: (
              <Space size={6}>
                <BookOutlined />
                <span>我的教材书架 ({shelfQuery.data?.total ?? 0})</span>
              </Space>
            ),
            children: (
              <>
                <div className="metric-grid">
                  <Statistic title="书架教材" value={shelfStats.total} suffix="本" />
                  <Statistic title="本页已缓存" value={shelfStats.cachedCount} suffix="本" />
                  <Statistic title="本页缓存占用" value={formatBytes(shelfStats.cachedBytes)} />
                  <Statistic title="最近阅读" value={shelfStats.latestTitle} />
                </div>

                <Card size="small" style={{ marginBottom: 16 }}>
                  <Flex wrap gap="small" align="center" justify="space-between">
                    <Space wrap>
                      <Select
                        allowClear
                        aria-label="按学段筛选书架"
                        placeholder="全部学段"
                        style={{ minWidth: 160 }}
                        value={shelfStage || undefined}
                        onChange={(v) => { setShelfStage(v || ''); setShelfPage(1) }}
                        options={TEXTBOOK_STAGES.map(s => ({ value: s, label: s }))}
                      />
                      <Select
                        allowClear
                        aria-label="按学科筛选书架"
                        placeholder="全部学科"
                        style={{ minWidth: 140 }}
                        value={shelfSubject || undefined}
                        onChange={(v) => { setShelfSubject(v || ''); setShelfPage(1) }}
                        options={shelfSubjects.map(s => ({ value: s, label: s }))}
                      />
                      <Input.Search
                        allowClear
                        aria-label="搜索书架教材"
                        placeholder="搜索教材名称、版本、年级或标签"
                        style={{ width: 240 }}
                        value={shelfKeyword}
                        onChange={(e) => { setShelfKeyword(e.target.value); setShelfPage(1) }}
                      />
                    </Space>
                    <Space>
                      <Typography.Text type="secondary">仅看已本地缓存</Typography.Text>
                      <Switch checked={shelfCachedOnly} onChange={(v) => { setShelfCachedOnly(v); setShelfPage(1) }} />
                    </Space>
                  </Flex>
                </Card>

                {shelfQuery.isPending ? (
                  <div className="knowledge-loading"><Spin /></div>
                ) : shelfQuery.isError ? (
                  <Alert type="error" title="书架读取失败" action={<Button onClick={() => void shelfQuery.refetch()}>重试</Button>} />
                ) : shelfBooks.length === 0 ? (
                  <Card>
                    <Empty description="书架还没有教材，可以按需从 ChinaTextbook 目录导入或上传本地 PDF">
                      <Space>
                        <Button type="primary" icon={<CloudDownloadOutlined />} onClick={() => setActiveTab('catalog')}>
                          去 ChinaTextbook 目录挑选教材
                        </Button>
                        {canWrite && (
                          <Button icon={<UploadOutlined />} onClick={() => setUploadOpen(true)}>
                            上传本地 PDF
                          </Button>
                        )}
                      </Space>
                    </Empty>
                  </Card>
                ) : (
                  <div className="textbook-grid">
                    {shelfBooks.map((book) => {
                      const cacheMeta = cacheStatusMeta(book.cache_status)
                      const pct = computeReadingPercent(book.current_page, book.total_pages)
                      const isDownloading = busyBookId === book.id
                      return (
                        <Card key={book.id} className="textbook-card" size="small">
                          <Flex vertical gap={10}>
                            <Flex justify="space-between" align="flex-start" gap={8}>
                              <Space size={4} wrap>
                                <Tag color={stageColor(book.stage)}>{book.stage}</Tag>
                                <Tag>{book.subject}</Tag>
                                {book.part_count > 1 && <Tag color="orange">{book.part_count} 分片已合并</Tag>}
                              </Space>
                              <Tag color={cacheMeta.color}>{cacheMeta.label}</Tag>
                            </Flex>

                            <div>
                              <Typography.Title level={5} style={{ margin: 0 }}>{book.title}</Typography.Title>
                              <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                                {[book.edition, book.grade, book.file_size_bytes > 0 ? formatBytes(book.file_size_bytes) : '']
                                  .filter(Boolean)
                                  .join(' · ') || '本地教材'}
                              </Typography.Text>
                            </div>

                            <div>
                              <Flex justify="space-between" style={{ fontSize: 12, marginBottom: 4 }}>
                                <span>{formatReadingProgressLabel(book.current_page, book.total_pages)}</span>
                                {book.total_pages > 0 && <span>{pct}%</span>}
                              </Flex>
                              {book.total_pages > 0 && <Progress percent={pct} size="small" showInfo={false} />}
                            </div>

                            {(book.linked_domain_name || book.tags.length > 0) && (
                              <Space size={[4, 4]} wrap>
                                {book.linked_domain_name && (
                                  <Tag
                                    color="teal"
                                    icon={<ApartmentOutlined />}
                                    style={{ cursor: 'pointer' }}
                                    onClick={() => navigate('/graph')}
                                  >
                                    {book.linked_domain_name}
                                  </Tag>
                                )}
                                {book.tags.map(tag => <Tag key={tag}>{tag}</Tag>)}
                              </Space>
                            )}

                            {book.notes && (
                              <Typography.Paragraph type="secondary" ellipsis={{ rows: 2 }} style={{ margin: 0, fontSize: 12 }}>
                                笔记：{book.notes}
                              </Typography.Paragraph>
                            )}

                            <Flex wrap gap={6} justify="space-between" align="center" style={{ paddingTop: 4, borderTop: '1px solid #f1f5f7' }}>
                              <Space size={6} wrap>
                                {book.is_cached ? (
                                  <Button type="primary" size="small" icon={<ReadOutlined />} onClick={() => openReaderForBook(book)}>
                                    打开阅读
                                  </Button>
                                ) : (
                                  canWrite && book.source_type === 'chinatextbook' && (
                                    <Button
                                      type="primary"
                                      size="small"
                                      icon={<CloudDownloadOutlined />}
                                      loading={isDownloading}
                                      onClick={() => void handleOpenOrDownload(book)}
                                    >
                                      按需下载阅读
                                    </Button>
                                  )
                                )}
                                {canWrite && (
                                  <Button
                                    size="small"
                                    icon={<PlusOutlined />}
                                    onClick={() => {
                                      setLogModalBook(book)
                                      setModalLogMinutes(30)
                                      setModalLogSummary('')
                                    }}
                                  >
                                    记学习
                                  </Button>
                                )}
                              </Space>

                              {canWrite && (
                                <Space size={2}>
                                  <Button
                                    size="small"
                                    type="text"
                                    aria-label="编辑教材信息"
                                    icon={<EditOutlined />}
                                    onClick={() => {
                                      setEditModalBook(book)
                                      setModalTitle(book.title)
                                      setModalEdition(book.edition)
                                      setModalGrade(book.grade)
                                      setModalDomainId(book.linked_domain_id ?? undefined)
                                      setModalTags(book.tags.join(', '))
                                    }}
                                  />
                                  {book.source_type === 'chinatextbook' && book.is_cached && (
                                    <Popconfirm
                                      title="释放本地 PDF 缓存？"
                                      description="释放后可节省磁盘空间，您的页码书签与读书笔记会保留，随时可再次按需下载。"
                                      onConfirm={() => evictCache.mutate(book.id)}
                                    >
                                      <Button size="small" type="text" loading={isDownloading}>释放缓存</Button>
                                    </Popconfirm>
                                  )}
                                  <Popconfirm
                                    title="从书架移除该教材？"
                                    description={book.source_type === 'upload' ? '将同步清理上传的本地 PDF 文件。' : '仅从当前书架移除（若无其他成员使用将清理缓存）。'}
                                    onConfirm={() => deleteBook.mutate({ id: book.id, deleteFile: true })}
                                  >
                                    <Button size="small" type="text" danger aria-label="移除教材" icon={<DeleteOutlined />} />
                                  </Popconfirm>
                                </Space>
                              )}
                            </Flex>
                          </Flex>
                        </Card>
                      )
                    })}
                  </div>
                )}
              </>
            ),
          },
          {
            key: 'catalog',
            label: (
              <Space size={6}>
                <FolderOpenOutlined />
                <span>ChinaTextbook 目录库（按需导入）</span>
              </Space>
            ),
            children: (
              <>
                <Alert
                  type="info"
                  showIcon
                  style={{ marginBottom: 16 }}
                  title="开源教材按需导入说明（TapXWorld/ChinaTextbook）"
                  description="该开源项目汇总了全国小学、五四制、初中、高中与大学教材（全仓约 43.4 GB）。系统仅同步约 150 KB 目录结构到 data/vendor/TapXWorld/ChinaTextbook/，仅在您点击导入或阅读时按需下载单本 PDF，并自动拼接 50MB+ 大书的 .pdf.1/.pdf.2 分片。"
                  action={
                    canWrite ? (
                      <Button
                        size="small"
                        type="primary"
                        icon={<ReloadOutlined />}
                        loading={syncCatalog.isPending}
                        onClick={() => syncCatalog.mutate()}
                      >
                        刷新目录索引
                      </Button>
                    ) : undefined
                  }
                />

                {catalogQuery.data && !catalogQuery.data.index_ready ? (
                  <Card>
                    <Empty
                      description={
                        <Space direction="vertical" size={6}>
                          <span>尚未拉取 ChinaTextbook 轻量目录索引（仅约 150 KB，不下载任何 PDF）</span>
                          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                            您也可以在本地终端运行 <code>./manager vendor-datasets</code> 同步零体积 Git 元数据索引
                          </Typography.Text>
                        </Space>
                      }
                    >
                      {canWrite && (
                        <Button
                          type="primary"
                          icon={<ReloadOutlined />}
                          loading={syncCatalog.isPending}
                          onClick={() => syncCatalog.mutate()}
                        >
                          立即同步 ChinaTextbook 目录索引
                        </Button>
                      )}
                    </Empty>
                  </Card>
                ) : (
                  <>
                    {catalogQuery.data && (
                      <Card size="small" style={{ marginBottom: 16 }}>
                        <Flex wrap gap="small" justify="space-between" align="center" style={{ marginBottom: 12 }}>
                          <Space wrap>
                            <Tag color="teal">已收录 {catalogQuery.data.total_books} 本 PDF 教材</Tag>
                            <Tag color="orange">含 {catalogQuery.data.split_books} 本自动合并分片教材</Tag>
                            <Tag color="success">本地已缓存 {catalogQuery.data.cached_books} 本</Tag>
                            {catalogQuery.data.updated_at && (
                              <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                                索引来源：{catalogQuery.data.index_source} · 更新于 {new Date(catalogQuery.data.updated_at).toLocaleString()}
                              </Typography.Text>
                            )}
                          </Space>
                        </Flex>
                        <Flex wrap gap="small" align="center" justify="space-between">
                          <Space wrap>
                            <Select
                              allowClear
                              aria-label="选择学段"
                              placeholder="全部学段"
                              style={{ minWidth: 160 }}
                              value={catStage || undefined}
                              onChange={(v) => {
                                setCatStage(v || '')
                                setCatSubject('')
                                setCatEdition('')
                                setCatPage(1)
                              }}
                              options={catalogQuery.data.stages.map(s => ({ value: s, label: s }))}
                            />
                            <Select
                              allowClear
                              aria-label="选择学科"
                              placeholder="全部学科"
                              style={{ minWidth: 150 }}
                              value={catSubject || undefined}
                              onChange={(v) => {
                                setCatSubject(v || '')
                                setCatEdition('')
                                setCatPage(1)
                              }}
                              options={catalogQuery.data.subjects.map(s => ({ value: s, label: s }))}
                            />
                            <Select
                              allowClear
                              showSearch
                              aria-label="选择教材版本"
                              placeholder="全部版本 / 系列"
                              style={{ minWidth: 200 }}
                              value={catEdition || undefined}
                              onChange={(v) => {
                                setCatEdition(v || '')
                                setCatPage(1)
                              }}
                              options={catalogQuery.data.editions.map(s => ({ value: s, label: s }))}
                            />
                            <Input.Search
                              allowClear
                              aria-label="搜索教材书名"
                              placeholder="搜索教材名称（如 人教版、七年级、高等数学）"
                              style={{ width: 260 }}
                              value={catKeyword}
                              onChange={(e) => {
                                setCatKeyword(e.target.value)
                                setCatPage(1)
                              }}
                            />
                          </Space>
                          <Space>
                            <Typography.Text type="secondary">仅看本地已缓存</Typography.Text>
                            <Switch checked={catCachedOnly} onChange={(v) => { setCatCachedOnly(v); setCatPage(1) }} />
                          </Space>
                        </Flex>
                      </Card>
                    )}

                    <Card className="table-panel" size="small">
                      <Table<TextbookCatalogEntry>
                        rowKey="source_path"
                        loading={catalogQuery.isPending}
                        dataSource={catalogQuery.data?.items || []}
                        pagination={{
                          current: catPage,
                          pageSize: 20,
                          total: catalogQuery.data?.total || 0,
                          showSizeChanger: false,
                          onChange: (p) => setCatPage(p),
                        }}
                        columns={[
                          {
                            title: '教材名称与仓库路径',
                            key: 'title',
                            render: (_v, row) => (
                              <div>
                                <Typography.Text strong>{row.title}</Typography.Text>
                                <Typography.Text type="secondary" className="table-subline" style={{ fontSize: 12 }}>
                                  {row.source_path}
                                </Typography.Text>
                              </div>
                            ),
                          },
                          {
                            title: '学段 / 学科',
                            key: 'stage',
                            width: 190,
                            render: (_v, row) => (
                              <Space size={4} wrap>
                                <Tag color={stageColor(row.stage)}>{row.stage}</Tag>
                                <Tag>{row.subject}</Tag>
                              </Space>
                            ),
                          },
                          {
                            title: '版本与年级',
                            key: 'edition',
                            width: 220,
                            render: (_v, row) => (
                              <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                                {[row.edition, row.grade].filter(Boolean).join(' · ') || '—'}
                              </Typography.Text>
                            ),
                          },
                          {
                            title: '体积与分片',
                            key: 'size',
                            width: 150,
                            render: (_v, row) => (
                              <Space size={4} wrap>
                                <span>{row.size_bytes > 0 ? formatBytes(row.size_bytes) : '按需获取'}</span>
                                {row.is_split && <Tag color="orange">{row.part_count} 分片</Tag>}
                              </Space>
                            ),
                          },
                          {
                            title: '操作',
                            key: 'actions',
                            width: 240,
                            render: (_v, row) => {
                              const loading = busyPath === row.source_path
                              if (row.in_shelf) {
                                return (
                                  <Space size={6}>
                                    <Tag color={row.local_cached ? 'success' : 'processing'}>
                                      {row.local_cached ? '已缓存 · 在书架' : '已在书架'}
                                    </Tag>
                                    <Button
                                      size="small"
                                      type="primary"
                                      icon={<ReadOutlined />}
                                      loading={loading}
                                      onClick={() => void handleOpenEntryFromCatalog(row)}
                                    >
                                      {row.local_cached ? '打开阅读' : '下载并阅读'}
                                    </Button>
                                  </Space>
                                )
                              }
                              if (!canWrite) {
                                return <Tag>只读</Tag>
                              }
                              return (
                                <Space size={6}>
                                  <Button
                                    size="small"
                                    type="primary"
                                    icon={<CloudDownloadOutlined />}
                                    loading={loading}
                                    onClick={() => importBook.mutate({ source_path: row.source_path, download_now: true })}
                                  >
                                    {row.local_cached ? '秒速导入' : '下载导入'}
                                  </Button>
                                  <Button
                                    size="small"
                                    loading={loading}
                                    onClick={() => importBook.mutate({ source_path: row.source_path, download_now: false })}
                                  >
                                    仅收藏
                                  </Button>
                                </Space>
                              )
                            },
                          },
                        ]}
                      />
                    </Card>
                  </>
                )}
              </>
            ),
          },
        ]}
      />

      {/* 内置 PDF 阅读器与学习面板抽屉 */}
      <Drawer
        title={
          readerBook ? (
            <Space wrap>
              <FilePdfOutlined style={{ color: '#0f766e' }} />
              <span>{readerBook.title}</span>
              <Tag color={stageColor(readerBook.stage)}>{readerBook.stage}</Tag>
              <Tag>{readerBook.subject}</Tag>
            </Space>
          ) : '教材阅读'
        }
        open={readerOpen}
        width="min(1280px, 96vw)"
        onClose={() => {
          setReaderOpen(false)
          revokeReaderBlob()
        }}
        destroyOnHidden
      >
        {readerBook && (
          <div className="textbook-reader-layout">
            <div className="textbook-reader-pane">
              <div className="textbook-reader-toolbar">
                <Space wrap size={8}>
                  <span>跳转到第</span>
                  <InputNumber
                    min={1}
                    max={readerBook.total_pages > 0 ? readerBook.total_pages : 50000}
                    size="small"
                    value={viewerPage}
                    onChange={(val) => setViewerPage(Math.max(1, val || 1))}
                    aria-label="跳转到页码"
                  />
                  <span>页</span>
                  {canWrite && (
                    <Button
                      size="small"
                      type="primary"
                      loading={updateMutation.isPending}
                      onClick={() => {
                        setEditCurrentPage(viewerPage)
                        updateMutation.mutate({
                          id: readerBook.id,
                          body: { current_page: viewerPage, total_pages: editTotalPages, mark_read: true },
                        })
                      }}
                    >
                      保存书签位置
                    </Button>
                  )}
                </Space>
                <Space wrap size={8}>
                  {readerBlobUrl && (
                    <>
                      <Button
                        size="small"
                        icon={<ExportOutlined />}
                        href={buildPdfViewerSrc(readerBlobUrl, viewerPage)}
                        target="_blank"
                        rel="noopener noreferrer"
                      >
                        新窗口全屏打开
                      </Button>
                      <Button
                        size="small"
                        icon={<CloudDownloadOutlined />}
                        href={readerBlobUrl}
                        download={`${readerBook.title}.pdf`}
                      >
                        另存本地
                      </Button>
                    </>
                  )}
                </Space>
              </div>

              {readerLoading ? (
                <div className="knowledge-loading">
                  <Spin description="正在安全加载 PDF 教材…" />
                </div>
              ) : readerError ? (
                <div style={{ padding: 24 }}>
                  <Alert
                    type="error"
                    showIcon
                    title={readerError}
                    action={
                      <Button size="small" onClick={() => void loadPdfIntoReader(readerBook)}>
                        重试加载
                      </Button>
                    }
                  />
                </div>
              ) : readerBlobUrl ? (
                <iframe
                  key={`${readerBlobUrl}-${viewerPage}`}
                  title={readerBook.title}
                  className="textbook-reader-frame"
                  src={buildPdfViewerSrc(readerBlobUrl, viewerPage)}
                />
              ) : (
                <Empty description="暂无可预览的本地 PDF 缓存" />
              )}
            </div>

            <div className="textbook-reader-sidebar">
              <Card size="small" title="阅读进度书签">
                <Flex vertical gap={10}>
                  <Flex gap={8} align="center">
                    <span>当前页：</span>
                    <InputNumber
                      min={1}
                      max={50000}
                      disabled={!canWrite}
                      value={editCurrentPage}
                      onChange={(v) => setEditCurrentPage(Math.max(1, v || 1))}
                    />
                    <span>总页数：</span>
                    <InputNumber
                      min={0}
                      max={50000}
                      disabled={!canWrite}
                      value={editTotalPages}
                      onChange={(v) => setEditTotalPages(Math.max(0, v || 0))}
                    />
                  </Flex>
                  {editTotalPages > 0 && (
                    <Progress percent={computeReadingPercent(editCurrentPage, editTotalPages)} size="small" />
                  )}
                  {canWrite && (
                    <Button
                      size="small"
                      type="primary"
                      loading={updateMutation.isPending}
                      onClick={() => {
                        setViewerPage(editCurrentPage)
                        updateMutation.mutate({
                          id: readerBook.id,
                          body: { current_page: editCurrentPage, total_pages: editTotalPages, mark_read: true },
                        })
                      }}
                    >
                      保存页码并定位
                    </Button>
                  )}
                </Flex>
              </Card>

              <Card size="small" title="知识图谱与读书笔记">
                <Flex vertical gap={10}>
                  <Select
                    allowClear
                    disabled={!canWrite}
                    placeholder="关联到知识图谱领域（可选）"
                    value={editDomainId}
                    onChange={(v) => setEditDomainId(v)}
                    options={domainOptions}
                  />
                  {editDomainId && (
                    <Button size="small" icon={<ApartmentOutlined />} onClick={() => navigate('/graph')}>
                      前往知识图谱工作台
                    </Button>
                  )}
                  <Input.TextArea
                    rows={5}
                    disabled={!canWrite}
                    placeholder="记录本章公式、重点例题页码或辅导心得..."
                    value={editNotes}
                    onChange={(e) => setEditNotes(e.target.value)}
                  />
                  {canWrite && (
                    <Button
                      size="small"
                      loading={updateMutation.isPending}
                      onClick={() => updateMutation.mutate({
                        id: readerBook.id,
                        body: {
                          notes: editNotes,
                          linked_domain_id: editDomainId,
                          clear_linked_domain: !editDomainId,
                        },
                      })}
                    >
                      保存笔记与领域关联
                    </Button>
                  )}
                </Flex>
              </Card>

              {canWrite && (
                <Card size="small" title="记入学习记录">
                  <Flex vertical gap={10}>
                    <Flex align="center" gap={8}>
                      <span>本次阅读：</span>
                      <InputNumber min={1} max={600} value={studyMinutes} onChange={(v) => setStudyMinutes(v || 25)} />
                      <span>分钟</span>
                    </Flex>
                    <Input.TextArea
                      rows={3}
                      placeholder="本次读了哪一章？收获了什么？（可选）"
                      value={studySummary}
                      onChange={(e) => setStudySummary(e.target.value)}
                    />
                    <Button
                      type="primary"
                      icon={<PlusOutlined />}
                      loading={logStudyMutation.isPending}
                      onClick={() => logStudyMutation.mutate({
                        id: readerBook.id,
                        duration_minutes: studyMinutes,
                        summary: studySummary,
                        current_page: editCurrentPage,
                        total_pages: editTotalPages,
                      })}
                    >
                      一键记入学习记录
                    </Button>
                  </Flex>
                </Card>
              )}
            </div>
          </div>
        )}
      </Drawer>

      {/* 上传本地 PDF Modal */}
      <Modal
        title="上传本地 PDF 教材"
        open={uploadOpen}
        onCancel={() => setUploadOpen(false)}
        onOk={handleUploadSubmit}
        confirmLoading={uploadMutation.isPending}
        okText="上传并打开阅读"
      >
        <Flex vertical gap={12}>
          <div>
            <Typography.Text strong>选择 PDF 文件（最大 100 MiB）</Typography.Text>
            <input
              type="file"
              accept="application/pdf,.pdf"
              style={{ display: 'block', marginTop: 6 }}
              onChange={(e) => {
                const file = e.target.files?.[0] || null
                setUploadFile(file)
                if (file && !uploadTitle) {
                  setUploadTitle(file.name.replace(/\.pdf$/i, ''))
                }
              }}
            />
          </div>
          <Input placeholder="教材名称（默认取文件名）" value={uploadTitle} onChange={(e) => setUploadTitle(e.target.value)} />
          <Flex gap={8}>
            <Select
              style={{ flex: 1 }}
              value={uploadStage}
              onChange={setUploadStage}
              options={TEXTBOOK_STAGES.map(s => ({ value: s, label: s }))}
            />
            <Input style={{ flex: 1 }} placeholder="学科（如 数学 / 语文）" value={uploadSubject} onChange={(e) => setUploadSubject(e.target.value)} />
          </Flex>
          <Flex gap={8}>
            <Input style={{ flex: 1 }} placeholder="版本/出版社（可选）" value={uploadEdition} onChange={(e) => setUploadEdition(e.target.value)} />
            <Input style={{ flex: 1 }} placeholder="年级/分册（可选）" value={uploadGrade} onChange={(e) => setUploadGrade(e.target.value)} />
          </Flex>
          <Select
            allowClear
            placeholder="关联知识图谱领域（可选）"
            value={uploadDomainId}
            onChange={setUploadDomainId}
            options={domainOptions}
          />
          <Input placeholder="标签（逗号分隔，如 校本教材,复习用）" value={uploadTags} onChange={(e) => setUploadTags(e.target.value)} />
          <Input.TextArea rows={2} placeholder="初始备注（可选）" value={uploadNotes} onChange={(e) => setUploadNotes(e.target.value)} />
        </Flex>
      </Modal>

      {/* 编辑教材元数据 Modal */}
      <Modal
        title="编辑教材信息"
        open={Boolean(editModalBook)}
        onCancel={() => setEditModalBook(null)}
        onOk={() => {
          if (!editModalBook) return
          updateMutation.mutate({
            id: editModalBook.id,
            body: {
              title: modalTitle,
              edition: modalEdition,
              grade: modalGrade,
              tags: modalTags.split(/[,，]/).map(s => s.trim()).filter(Boolean),
              linked_domain_id: modalDomainId,
              clear_linked_domain: !modalDomainId,
            },
          })
        }}
        confirmLoading={updateMutation.isPending}
      >
        <Flex vertical gap={12}>
          <Input placeholder="教材名称" value={modalTitle} onChange={(e) => setModalTitle(e.target.value)} />
          <Input placeholder="版本 / 出版社" value={modalEdition} onChange={(e) => setModalEdition(e.target.value)} />
          <Input placeholder="年级 / 分册" value={modalGrade} onChange={(e) => setModalGrade(e.target.value)} />
          <Select
            allowClear
            placeholder="关联知识领域（可选）"
            value={modalDomainId}
            onChange={setModalDomainId}
            options={domainOptions}
          />
          <Input placeholder="标签（逗号分隔）" value={modalTags} onChange={(e) => setModalTags(e.target.value)} />
        </Flex>
      </Modal>

      {/* 快速记入学习记录 Modal */}
      <Modal
        title={logModalBook ? `记入学习记录：《${logModalBook.title}》` : '记入学习记录'}
        open={Boolean(logModalBook)}
        onCancel={() => setLogModalBook(null)}
        onOk={() => {
          if (!logModalBook) return
          logStudyMutation.mutate({
            id: logModalBook.id,
            duration_minutes: modalLogMinutes,
            summary: modalLogSummary,
          })
        }}
        confirmLoading={logStudyMutation.isPending}
      >
        <Flex vertical gap={12}>
          <Flex align="center" gap={8}>
            <span>阅读时长：</span>
            <InputNumber min={1} max={600} value={modalLogMinutes} onChange={(v) => setModalLogMinutes(v || 30)} />
            <span>分钟</span>
          </Flex>
          <Input.TextArea
            rows={4}
            placeholder="输入本次阅读的章节、完成习题或心得体会..."
            value={modalLogSummary}
            onChange={(e) => setModalLogSummary(e.target.value)}
          />
        </Flex>
      </Modal>
    </>
  )
}
