import { useMemo, useState } from 'react'
import {
  Alert, Button, Card, Col, Empty, Flex, Form, Input, InputNumber,
  Modal, Popconfirm, Progress, Row, Segmented, Select, Space, Tabs, Tag, Typography,
} from 'antd'
import {
  BookOutlined, CheckOutlined, CloudDownloadOutlined, DeleteOutlined,
  EditOutlined, FileAddOutlined, GithubOutlined, PlayCircleOutlined, PlusOutlined,
} from '@ant-design/icons'
import type {
  LanguageCatalogBook, LanguageDatasetPreset, LanguageVendorCatalog, LanguageVocabBook,
} from './api/client'
import { filterVendorFiles, normalizeTagsInput, parsePastedVocabPreview, suggestVendorTags } from './vocab-book'

const { Title, Paragraph, Text } = Typography

const sourceMeta: Record<string, { label: string; color: string }> = {
  builtin: { label: '官方精选', color: 'geekblue' },
  vendor: { label: '本地 Vendor', color: 'green' },
  github: { label: 'GitHub 词库', color: 'purple' },
  file: { label: '文件导入', color: 'cyan' },
  custom: { label: '自定义', color: 'teal' },
}

const categoryLabels: Record<string, string> = {
  all: '全部词书',
  exam: '考试备考 (四六级·托福·雅思)',
  work: '工作与职场应用',
  foundation: '基础与日常交际',
}

const coverColors = [
  { value: '#0f766e', label: '松石青 (#0f766e)' },
  { value: '#2563eb', label: '学院蓝 (#2563eb)' },
  { value: '#0284c7', label: '晴空蓝 (#0284c7)' },
  { value: '#7c3aed', label: '学术紫 (#7c3aed)' },
  { value: '#db2777', label: '珊瑚红 (#db2777)' },
  { value: '#ea580c', label: '暖阳橙 (#ea580c)' },
  { value: '#4f46e5', label: '靛青蓝 (#4f46e5)' },
]

export interface VocabBooksShelfProps {
  books: LanguageVocabBook[]
  totalVocab: number
  masteredVocab: number
  dueVocab: number
  selectedBookId?: number
  canWrite: boolean
  onSelectBook: (bookId?: number) => void
  onStartStudy: (bookId?: number) => void
  onOpenLibrary: () => void
  onCreateBook: () => void
  onEditBook: (book: LanguageVocabBook) => void
  onDeleteBook: (bookId: number) => void
}

export function VocabBooksShelf({
  books,
  totalVocab,
  masteredVocab,
  dueVocab,
  selectedBookId,
  canWrite,
  onSelectBook,
  onStartStudy,
  onOpenLibrary,
  onCreateBook,
  onEditBook,
  onDeleteBook,
}: VocabBooksShelfProps) {
  const totalPct = totalVocab > 0 ? Math.round((masteredVocab / totalVocab) * 100) : 0

  return (
    <div className="vocab-shelf">
      <Flex justify="space-between" align="center" wrap="wrap" gap={12} style={{ marginBottom: 14 }}>
        <div>
          <Title level={5} style={{ margin: 0 }}>
            单词本书架
          </Title>
          <Text type="secondary">
            支持四级、六级、托福、雅思、工作、俄语词频本与自定义单词本；同一单词跨词书实时共享掌握进度
          </Text>
        </div>
        <Space wrap>
          <Button type="primary" icon={<PlayCircleOutlined />} onClick={() => onStartStudy(selectedBookId)}>
            {selectedBookId ? '开始背当前词本' : '开始闪卡背词'}
          </Button>
          {canWrite && (
            <>
              <Button icon={<CloudDownloadOutlined />} onClick={onOpenLibrary}>
                词书库与开源词表导入
              </Button>
              <Button icon={<PlusOutlined />} onClick={onCreateBook}>
                新建自定义单词本
              </Button>
            </>
          )}
        </Space>
      </Flex>

      <div className="vocab-book-grid">
        <div
          className={`vocab-book-card ${selectedBookId === undefined ? 'active' : ''}`}
          style={{ borderLeftColor: '#0f766e' }}
        >
          <Flex justify="space-between" align="flex-start" gap={8}>
            <button
              type="button"
              className="vocab-book-select"
              onClick={() => onSelectBook(undefined)}
            >
              <Space size={6} wrap>
                <BookOutlined />
                <strong>全部词库</strong>
                <Tag color="teal">总汇</Tag>
              </Space>
              <small>本语种全部已收录单词汇总</small>
            </button>
            <Button size="small" type="link" onClick={() => onStartStudy(undefined)}>
              闪卡背诵
            </Button>
          </Flex>
          <Progress percent={totalPct} size="small" strokeColor="#0f766e" style={{ margin: '10px 0 6px' }} />
          <Flex justify="space-between" align="center">
            <small>已掌握 {masteredVocab} / {totalVocab} 词</small>
            <Tag color={dueVocab > 0 ? 'orange' : 'default'} style={{ marginInlineEnd: 0 }}>
              待复习 {dueVocab}
            </Tag>
          </Flex>
        </div>

        {books.map((book) => {
          const meta = sourceMeta[book.source_type] || sourceMeta.custom
          const active = selectedBookId === book.id
          return (
            <div
              key={book.id}
              className={`vocab-book-card ${active ? 'active' : ''}`}
              style={{ borderLeftColor: book.cover_color || '#0284c7' }}
            >
              <Flex justify="space-between" align="flex-start" gap={6}>
                <button
                  type="button"
                  className="vocab-book-select"
                  onClick={() => onSelectBook(active ? undefined : book.id)}
                >
                  <Space size={6} wrap>
                    <strong>{book.name}</strong>
                    <Tag color={meta.color}>{meta.label}</Tag>
                  </Space>
                  {book.description && <small>{book.description}</small>}
                </button>
                <Space size={2}>
                  <Button
                    size="small"
                    type="link"
                    aria-label={`背诵单词本 ${book.name}`}
                    onClick={() => onStartStudy(book.id)}
                  >
                    开背
                  </Button>
                  {canWrite && (
                    <>
                      <Button
                        size="small"
                        type="text"
                        icon={<EditOutlined />}
                        aria-label={`编辑单词本 ${book.name}`}
                        onClick={() => onEditBook(book)}
                      />
                      <Popconfirm
                        title={`从书架移除《${book.name}》？`}
                        description="仅移除该单词本关联，已背单词的熟练度仍保留在总词库中。"
                        onConfirm={() => onDeleteBook(book.id)}
                      >
                        <Button
                          size="small"
                          danger
                          type="text"
                          icon={<DeleteOutlined />}
                          aria-label={`移除单词本 ${book.name}`}
                        />
                      </Popconfirm>
                    </>
                  )}
                </Space>
              </Flex>

              {book.tags.length > 0 && (
                <Space size={4} wrap style={{ marginTop: 6 }}>
                  {book.tags.map((tg) => (
                    <Tag key={tg} style={{ fontSize: 11 }}>{tg}</Tag>
                  ))}
                </Space>
              )}

              <Progress
                percent={Math.round(book.progress_pct)}
                size="small"
                strokeColor={book.cover_color || '#0284c7'}
                style={{ margin: '10px 0 6px' }}
              />
              <Flex justify="space-between" align="center" wrap="wrap" gap={4}>
                <small>
                  掌握 {book.mastered_count} / {book.total_count} · 每日目标 {book.daily_goal}
                </small>
                <Tag color={book.due_count > 0 ? 'orange' : 'green'} style={{ marginInlineEnd: 0 }}>
                  {book.due_count > 0 ? `待复习 ${book.due_count}` : '今日已清'}
                </Tag>
              </Flex>
            </div>
          )
        })}
      </div>
    </div>
  )
}

export interface VocabBookFormModalProps {
  open: boolean
  editing?: LanguageVocabBook
  existingTags: string[]
  loading: boolean
  onCancel: () => void
  onSubmit: (values: Record<string, unknown>) => void
}

export function VocabBookFormModal({
  open,
  editing,
  existingTags,
  loading,
  onCancel,
  onSubmit,
}: VocabBookFormModalProps) {
  const [form] = Form.useForm()

  return (
    <Modal
      title={editing ? `编辑单词本：${editing.name}` : '新建自定义单词本'}
      open={open}
      destroyOnHidden
      onCancel={onCancel}
      onOk={() => form.submit()}
      confirmLoading={loading}
      afterOpenChange={(visible) => {
        if (visible) {
          if (editing) {
            form.setFieldsValue({
              name: editing.name,
              description: editing.description,
              cover_color: editing.cover_color || '#0f766e',
              daily_goal: editing.daily_goal || 20,
              tags: editing.tags || [],
            })
          } else {
            form.resetFields()
            form.setFieldsValue({ cover_color: '#0f766e', daily_goal: 20, tags: [] })
          }
        }
      }}
    >
      <Form
        form={form}
        layout="vertical"
        onFinish={(values) =>
          onSubmit({
            ...values,
            tags: normalizeTagsInput(values.tags || []),
          })
        }
      >
        <Form.Item name="name" label="单词本名称" rules={[{ required: true, message: '请输入单词本名称' }]}>
          <Input maxLength={96} placeholder="如：六级阅读高频错词本 / Q4 工作会议表达 / 俄语动词变位突破" />
        </Form.Item>
        <Row gutter={12}>
          <Col span={14}>
            <Form.Item name="cover_color" label="书脊主题色">
              <Select options={coverColors} />
            </Form.Item>
          </Col>
          <Col span={10}>
            <Form.Item name="daily_goal" label="每轮背词目标">
              <InputNumber min={5} max={200} style={{ width: '100%' }} suffix="词" />
            </Form.Item>
          </Col>
        </Row>
        <Form.Item name="tags" label="自定义单词本标签">
          <Select
            mode="tags"
            placeholder="输入标签回车添加，如：考试冲刺、工作、高频"
            options={existingTags.map((t) => ({ value: t, label: t }))}
          />
        </Form.Item>
        <Form.Item name="description" label="简介备注">
          <Input.TextArea rows={2} maxLength={512} placeholder="记录词书用途或复习计划" />
        </Form.Item>
      </Form>
    </Modal>
  )
}

export interface VocabCatalogAndImportModalProps {
  open: boolean
  languageCode: string
  catalogBooks: LanguageCatalogBook[]
  datasetPresets: LanguageDatasetPreset[]
  vendorCatalogs: LanguageVendorCatalog[]
  userBooks: LanguageVocabBook[]
  existingTags: string[]
  subscribingCode?: string
  importingFile: boolean
  importingRemote: boolean
  importingVendor: boolean
  importingPaste: boolean
  onClose: () => void
  onSubscribeCatalog: (code: string) => void
  onUploadFile: (formData: FormData) => void
  onImportRemote: (payload: Record<string, unknown>) => void
  onImportVendor: (payload: Record<string, unknown>) => void
  onImportPaste: (payload: Record<string, unknown>) => void
}

export function VocabCatalogAndImportModal({
  open,
  languageCode,
  catalogBooks,
  datasetPresets,
  vendorCatalogs,
  userBooks,
  existingTags,
  subscribingCode,
  importingFile,
  importingRemote,
  importingVendor,
  importingPaste,
  onClose,
  onSubscribeCatalog,
  onUploadFile,
  onImportRemote,
  onImportVendor,
  onImportPaste,
}: VocabCatalogAndImportModalProps) {
  const [catFilter, setCatFilter] = useState<string>('all')
  const [selectedFile, setSelectedFile] = useState<File | null>(null)
  const [vendorGroup, setVendorGroup] = useState<string>()
  const [vendorKeyword, setVendorKeyword] = useState<string>('')
  const [fileForm] = Form.useForm()
  const [vendorForm] = Form.useForm()
  const [remoteForm] = Form.useForm()
  const [pasteForm] = Form.useForm()
  const [pasteRaw, setPasteRaw] = useState('')

  const filteredCatalog = useMemo(
    () => catalogBooks.filter((b) => catFilter === 'all' || b.category === catFilter),
    [catalogBooks, catFilter],
  )

  const installedVendorRepos = useMemo(
    () => vendorCatalogs.filter((c) => c.installed && c.files.length > 0),
    [vendorCatalogs],
  )

  const flatVendorEntries = useMemo(
    () =>
      installedVendorRepos.flatMap((cat) =>
        cat.files.map((f) => ({
          ...f,
          repo: cat.repo,
          value: `${cat.repo}::${f.relative_path}`,
        })),
      ),
    [installedVendorRepos],
  )

  const vendorGroupOptions = useMemo(() => {
    const counts = new Map<string, number>()
    for (const item of flatVendorEntries) {
      counts.set(item.group, (counts.get(item.group) || 0) + 1)
    }
    return Array.from(counts.entries()).map(([group, count]) => ({
      value: group,
      label: `${group} (${count})`,
    }))
  }, [flatVendorEntries])

  const filteredVendorEntries = useMemo(() => {
    const filtered = filterVendorFiles(flatVendorEntries, vendorGroup, vendorKeyword)
    return filtered as typeof flatVendorEntries
  }, [flatVendorEntries, vendorGroup, vendorKeyword])

  const pastePreview = useMemo(() => parsePastedVocabPreview(pasteRaw), [pasteRaw])

  const bookOptions = useMemo(
    () => userBooks.map((b) => ({ value: b.id, label: `${b.name} (${b.total_count} 词)` })),
    [userBooks],
  )

  const tagOptions = useMemo(
    () => existingTags.map((t) => ({ value: t, label: t })),
    [existingTags],
  )

  const applyPresetToRemoteForm = (preset: LanguageDatasetPreset) => {
    remoteForm.setFieldsValue({
      source_url: preset.source_url,
      book_name: preset.book_name,
      limit: preset.default_limit,
      offset: 0,
      default_tags: preset.default_tags,
    })
  }

  return (
    <Modal
      title="词书库与开源词表导入中心"
      open={open}
      onCancel={onClose}
      footer={null}
      width={880}
      destroyOnHidden
    >
      <Tabs
        items={[
          {
            key: 'catalog',
            label: `内置精选词书 (${catalogBooks.length})`,
            children: (
              <>
                <Flex justify="space-between" align="center" wrap="wrap" gap={8} style={{ marginBottom: 14 }}>
                  <Segmented
                    value={catFilter}
                    options={Object.entries(categoryLabels).map(([value, label]) => ({ value, label }))}
                    onChange={(v) => setCatFilter(String(v))}
                  />
                  <Text type="secondary">离线内置精选核心高频词，带双语例句，一键加入书架</Text>
                </Flex>
                {filteredCatalog.length === 0 ? (
                  <Empty description="当前语种暂无内置精选词书，可使用右侧“开源词库导入”或“文本粘贴导入”创建任意词书" />
                ) : (
                  <Row gutter={[14, 14]}>
                    {filteredCatalog.map((cb) => (
                      <Col xs={24} md={12} key={cb.code}>
                        <Card
                          size="small"
                          title={
                            <Space wrap size={6}>
                              <span className="color-dot" style={{ background: cb.cover_color }} />
                              <span>{cb.name}</span>
                            </Space>
                          }
                          extra={<Tag color="blue">{cb.level} · {cb.word_count} 词</Tag>}
                        >
                          <Paragraph type="secondary" style={{ marginBottom: 8, minHeight: 40 }}>
                            {cb.description}
                          </Paragraph>
                          <Space size={4} wrap style={{ marginBottom: 10 }}>
                            {cb.sample_terms.map((term) => (
                              <Tag key={term}><span lang={cb.language_code}>{term}</span></Tag>
                            ))}
                          </Space>
                          <Flex justify="space-between" align="center">
                            <Space size={4} wrap>
                              {cb.default_tags.map((tg) => (
                                <Tag key={tg} color="cyan">{tg}</Tag>
                              ))}
                            </Space>
                            <Button
                              type={cb.subscribed ? 'default' : 'primary'}
                              size="small"
                              icon={cb.subscribed ? <CheckOutlined /> : <PlusOutlined />}
                              loading={subscribingCode === cb.code}
                              onClick={() => onSubscribeCatalog(cb.code)}
                            >
                              {cb.subscribed ? '已加入 · 同步词条' : '加入我的单词本'}
                            </Button>
                          </Flex>
                        </Card>
                      </Col>
                    ))}
                  </Row>
                )}
              </>
            ),
          },
          {
            key: 'opensource',
            label: (
              <Space size={4}>
                <GithubOutlined />
                <span>开源权威词库导入 (lilinji / OpenRussian)</span>
              </Space>
            ),
            children: (
              <Space orientation="vertical" size={16} style={{ width: '100%' }}>
                <Alert
                  type="info"
                  showIcon
                  title="原生支持两大开源词库格式（本地 Vendor 秒导 · 文件上传 · 白名单在线直导）"
                  description={
                    <div>
                      <div>• <strong>英语词库 (github.com/lilinji/English)</strong>：直接解析全库 960+ 本 <code>.xlsx</code>（自动合并英美 IPA 音标并提取词性）与 <code>.txt</code> 词书，单次最多支持 10,000 词高速导入。</div>
                      <div>• <strong>俄语词库 (github.com/Badestrand/russian-dictionary)</strong>：直接解析 OpenRussian <code>nouns.csv / verbs.csv / adjectives.csv / others.csv</code>，自动将 <code>'</code> 转为标准俄语重音符号并生成变格/体配对/人称变位提示，支持按高频 Top-N 区间截取。</div>
                    </div>
                  }
                />

                <Card
                  size="small"
                  title={
                    <Space wrap>
                      <BookOutlined />
                      <span>本地 data/vendor 词库直导（零公网流量秒导）</span>
                      {vendorCatalogs.map((vc) => (
                        <Tag key={vc.repo} color={vc.installed ? 'green' : 'default'}>
                          {vc.repo}: {vc.installed ? `已就绪 · ${vc.file_count} 本` : '未克隆'}
                        </Tag>
                      ))}
                    </Space>
                  }
                >
                  {flatVendorEntries.length === 0 ? (
                    <Text type="secondary">
                      尚未检测到本地 <code>data/vendor/</code> 词库克隆。可在项目根目录执行 <code>./manager vendor-datasets</code> 执行浅克隆，或直接使用下方本地文件上传 / 在线直导。
                    </Text>
                  ) : (
                    <Form
                      form={vendorForm}
                      layout="vertical"
                      initialValues={{ offset: 0, limit: languageCode === 'ru' ? 1000 : 4000, default_tags: [] }}
                      onFinish={(values) => {
                        const rawTarget = String(values.vendor_target || '')
                        const sepIdx = rawTarget.indexOf('::')
                        if (sepIdx <= 0) return
                        const repo = rawTarget.slice(0, sepIdx)
                        const relativePath = rawTarget.slice(sepIdx + 2)
                        onImportVendor({
                          language_code: languageCode,
                          repo,
                          relative_path: relativePath,
                          book_id: values.book_id || undefined,
                          book_name: values.book_name ? String(values.book_name).trim() : undefined,
                          offset: values.offset || 0,
                          limit: values.limit || (languageCode === 'ru' ? 1000 : 4000),
                          default_tags: normalizeTagsInput(values.default_tags || []),
                        })
                      }}
                    >
                      <Row gutter={12} style={{ marginBottom: 12 }}>
                        <Col xs={24} sm={10}>
                          <Select
                            allowClear
                            placeholder={`筛选目录分类 (共 ${flatVendorEntries.length} 本)`}
                            value={vendorGroup}
                            onChange={setVendorGroup}
                            style={{ width: '100%' }}
                            options={vendorGroupOptions}
                          />
                        </Col>
                        <Col xs={24} sm={14}>
                          <Input
                            allowClear
                            placeholder="输入关键词检索本地词书（如：四级、雅思、王陆、BEC、nouns）"
                            value={vendorKeyword}
                            onChange={(e) => setVendorKeyword(e.target.value)}
                          />
                        </Col>
                      </Row>
                      <Form.Item
                        name="vendor_target"
                        label={`选择本地词书（匹配 ${filteredVendorEntries.length} 本${filteredVendorEntries.length > 200 ? '，显示前 200 项，请用上方筛选缩小范围' : ''}）`}
                        rules={[{ required: true, message: '请选择一本本地词书' }]}
                      >
                        <Select
                          showSearch
                          optionFilterProp="label"
                          placeholder="选择本地 data/vendor 下的词书"
                          options={filteredVendorEntries.slice(0, 200).map((f) => ({
                            value: f.value,
                            label: `[${f.group}] ${f.title} (.${f.format}, ${Math.max(1, Math.round(f.size_bytes / 1024))} KB)`,
                          }))}
                          onChange={(val) => {
                            const found = flatVendorEntries.find((item) => item.value === val)
                            if (found) {
                              if (!vendorForm.getFieldValue('book_id')) {
                                vendorForm.setFieldValue('book_name', found.title)
                              }
                              vendorForm.setFieldValue('default_tags', suggestVendorTags(found.repo, found.group, found.title))
                            }
                          }}
                        />
                      </Form.Item>
                      <Row gutter={12}>
                        <Col xs={24} sm={12}>
                          <Form.Item name="book_id" label="导入到已有单词本（可选）">
                            <Select allowClear placeholder="不选则按右侧书名新建" options={bookOptions} />
                          </Form.Item>
                        </Col>
                        <Col xs={24} sm={12}>
                          <Form.Item name="book_name" label="新单词本名称">
                            <Input placeholder="选中词书后自动填入" />
                          </Form.Item>
                        </Col>
                      </Row>
                      <Row gutter={12}>
                        <Col xs={12} sm={6}>
                          <Form.Item name="offset" label="起始偏移">
                            <InputNumber min={0} max={100000} style={{ width: '100%' }} />
                          </Form.Item>
                        </Col>
                        <Col xs={12} sm={6}>
                          <Form.Item name="limit" label="导入词数上限">
                            <InputNumber min={10} max={10000} style={{ width: '100%' }} />
                          </Form.Item>
                        </Col>
                        <Col xs={24} sm={12}>
                          <Form.Item name="default_tags" label="附加自定义标签">
                            <Select mode="tags" placeholder="自动推断，可自由增删" options={tagOptions} />
                          </Form.Item>
                        </Col>
                      </Row>
                      <Button type="primary" htmlType="submit" loading={importingVendor}>
                        从本地 Vendor 秒速导入
                      </Button>
                    </Form>
                  )}
                </Card>

                <Card size="small" title={<Space><FileAddOutlined /><span>方式一：上传本地词表文件（离线可用 · 支持任意 .xlsx / .txt / .csv / .tsv）</span></Space>}>
                  <Form
                    form={fileForm}
                    layout="vertical"
                    initialValues={{ offset: 0, limit: 3000, default_tags: [] }}
                    onFinish={(values) => {
                      if (!selectedFile) return
                      const fd = new FormData()
                      fd.append('file', selectedFile)
                      fd.append('language_code', languageCode)
                      if (values.book_id) fd.append('book_id', String(values.book_id))
                      if (values.book_name) fd.append('book_name', String(values.book_name).trim())
                      const tags = normalizeTagsInput(values.default_tags || [])
                      if (tags.length) fd.append('default_tags', tags.join(','))
                      fd.append('offset', String(values.offset || 0))
                      fd.append('limit', String(values.limit || 3000))
                      onUploadFile(fd)
                    }}
                  >
                    <Form.Item label="选择本地词表文件（最大 15 MiB）" required>
                      <input
                        type="file"
                        accept=".xlsx,.txt,.csv,.tsv"
                        aria-label="选择本地词表文件"
                        onChange={(e) => {
                          const f = e.target.files?.[0] || null
                          setSelectedFile(f)
                          if (f && !fileForm.getFieldValue('book_name') && !fileForm.getFieldValue('book_id')) {
                            fileForm.setFieldValue('book_name', f.name.replace(/\.[^.]+$/, ''))
                          }
                        }}
                      />
                    </Form.Item>
                    <Row gutter={12}>
                      <Col xs={24} sm={12}>
                        <Form.Item name="book_id" label="导入到已有单词本（留空则按右侧书名新建）">
                          <Select allowClear placeholder="不选则自动新建单词本" options={bookOptions} />
                        </Form.Item>
                      </Col>
                      <Col xs={24} sm={12}>
                        <Form.Item name="book_name" label="新单词本名称">
                          <Input placeholder="默认使用文件名，如：四级新大纲词汇表" />
                        </Form.Item>
                      </Col>
                    </Row>
                    <Row gutter={12}>
                      <Col xs={12} sm={6}>
                        <Form.Item name="offset" label="起始词条偏移">
                          <InputNumber min={0} max={100000} style={{ width: '100%' }} />
                        </Form.Item>
                      </Col>
                      <Col xs={12} sm={6}>
                        <Form.Item name="limit" label="最多导入词数">
                          <InputNumber min={10} max={10000} style={{ width: '100%' }} />
                        </Form.Item>
                      </Col>
                      <Col xs={24} sm={12}>
                        <Form.Item name="default_tags" label="统一附加自定义标签">
                          <Select mode="tags" placeholder="如：六级真题、高频名词" options={tagOptions} />
                        </Form.Item>
                      </Col>
                    </Row>
                    <Button type="primary" htmlType="submit" disabled={!selectedFile} loading={importingFile}>
                      上传并解析导入
                    </Button>
                  </Form>
                </Card>

                <Card size="small" title={<Space><GithubOutlined /><span>方式二：GitHub 白名单仓库在线快捷直导</span></Space>}>
                  {datasetPresets.length > 0 && (
                    <div style={{ marginBottom: 14 }}>
                      <Text type="secondary" style={{ display: 'block', marginBottom: 8 }}>
                        点击下方推荐词表可自动填入仓库地址与推荐配置（也可直接粘贴上述两仓库内任意文件链接）：
                      </Text>
                      <Space wrap size={[8, 8]}>
                        {datasetPresets.map((preset) => (
                          <Button
                            key={preset.code}
                            size="small"
                            onClick={() => applyPresetToRemoteForm(preset)}
                          >
                            {preset.book_name}
                          </Button>
                        ))}
                      </Space>
                    </div>
                  )}
                  <Form
                    form={remoteForm}
                    layout="vertical"
                    initialValues={{ offset: 0, limit: languageCode === 'ru' ? 1000 : 4000, default_tags: [] }}
                    onFinish={(values) =>
                      onImportRemote({
                        language_code: languageCode,
                        source_url: String(values.source_url || '').trim(),
                        book_id: values.book_id || undefined,
                        book_name: values.book_name ? String(values.book_name).trim() : undefined,
                        offset: values.offset || 0,
                        limit: values.limit || 2000,
                        default_tags: normalizeTagsInput(values.default_tags || []),
                      })
                    }
                  >
                    <Form.Item
                      name="source_url"
                      label="GitHub 词表文件地址（仅限 lilinji/English 与 Badestrand/russian-dictionary）"
                      rules={[{ required: true, message: '请选择上方快捷源或粘贴仓库文件 HTTPS 链接' }]}
                    >
                      <Input placeholder="https://github.com/lilinji/English/blob/main/3.四级/四级新大纲词汇表.xlsx" />
                    </Form.Item>
                    <Row gutter={12}>
                      <Col xs={24} sm={12}>
                        <Form.Item name="book_id" label="导入到已有单词本（可选）">
                          <Select allowClear placeholder="不选则按右侧书名新建" options={bookOptions} />
                        </Form.Item>
                      </Col>
                      <Col xs={24} sm={12}>
                        <Form.Item name="book_name" label="新单词本名称">
                          <Input placeholder="如：OpenRussian 高频俄语名词 Top 1000" />
                        </Form.Item>
                      </Col>
                    </Row>
                    <Row gutter={12}>
                      <Col xs={12} sm={6}>
                        <Form.Item name="offset" label="起始偏移">
                          <InputNumber min={0} max={100000} style={{ width: '100%' }} />
                        </Form.Item>
                      </Col>
                      <Col xs={12} sm={6}>
                        <Form.Item name="limit" label="导入词数上限">
                          <InputNumber min={10} max={10000} style={{ width: '100%' }} />
                        </Form.Item>
                      </Col>
                      <Col xs={24} sm={12}>
                        <Form.Item name="default_tags" label="附加自定义标签">
                          <Select mode="tags" placeholder="如：托福、OpenRussian" options={tagOptions} />
                        </Form.Item>
                      </Col>
                    </Row>
                    <Button type="primary" htmlType="submit" loading={importingRemote}>
                      在线拉取并导入
                    </Button>
                  </Form>
                </Card>
              </Space>
            ),
          },
          {
            key: 'paste',
            label: '文本粘贴快速导入',
            children: (
              <Form
                form={pasteForm}
                layout="vertical"
                initialValues={{ default_tags: [] }}
                onFinish={(values) =>
                  onImportPaste({
                    language_code: languageCode,
                    book_id: values.book_id || undefined,
                    book_name: values.book_name ? String(values.book_name).trim() : undefined,
                    default_tags: normalizeTagsInput(values.default_tags || []),
                    raw_text: values.raw_text,
                  })
                }
              >
                <Form.Item
                  name="raw_text"
                  label={
                    <Space>
                      <span>粘贴多行词表（支持 Tab / 竖线 | / 词头+词性释义）</span>
                      <Tag color={pastePreview.items.length > 0 ? 'green' : 'default'}>
                        预识别 {pastePreview.items.length} 词
                        {pastePreview.skipped > 0 ? ` · 忽略 ${pastePreview.skipped} 行` : ''}
                      </Tag>
                    </Space>
                  }
                  rules={[{ required: true, message: '请粘贴至少一行单词与释义' }]}
                >
                  <Input.TextArea
                    rows={7}
                    onChange={(e) => setPasteRaw(e.target.value)}
                    placeholder={
                      '示例格式 1（制表符或 | 分隔）：\nmitigate | /ˈmɪtɪɡeɪt/ | v. | 缓和，减轻 | Wetlands mitigate coastal flooding.\n\n示例格式 2（词头 + 词性释义）：\ncart n.手推车，运货马车\norganize v.把…组织起来；安排'
                    }
                  />
                </Form.Item>
                <Row gutter={12}>
                  <Col xs={24} sm={8}>
                    <Form.Item name="book_id" label="加入已有单词本（可选）">
                      <Select allowClear placeholder="选择单词本" options={bookOptions} />
                    </Form.Item>
                  </Col>
                  <Col xs={24} sm={8}>
                    <Form.Item name="book_name" label="或新建单词本名称">
                      <Input placeholder="如：外刊精读生词本" />
                    </Form.Item>
                  </Col>
                  <Col xs={24} sm={8}>
                    <Form.Item name="default_tags" label="统一附加标签">
                      <Select mode="tags" placeholder="输入标签回车" options={tagOptions} />
                    </Form.Item>
                  </Col>
                </Row>
                <Button type="primary" htmlType="submit" loading={importingPaste}>
                  导入粘贴词条
                </Button>
              </Form>
            ),
          },
        ]}
      />
    </Modal>
  )
}
