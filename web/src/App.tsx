import { lazy, Suspense, useState } from 'react'
import { Navigate, Route, Routes, useLocation, useNavigate } from 'react-router-dom'
import { Alert, App as AntApp, Avatar, Button, Drawer, Dropdown, Layout, Menu, Select, Space, Spin, Tag, Typography } from 'antd'
import {
  ApartmentOutlined, BarChartOutlined, BookOutlined, DatabaseOutlined, LogoutOutlined,
  MenuFoldOutlined, MenuUnfoldOutlined, ReadOutlined, TeamOutlined, UserOutlined, ApiOutlined, CloudOutlined,
  SwapOutlined, GlobalOutlined,
} from '@ant-design/icons'
import { useAuth } from './auth'

const pages = () => import('./pages')
const LoginPage = lazy(() => pages().then((module) => ({ default: module.LoginPage })))
const DashboardPage = lazy(() => pages().then((module) => ({ default: module.DashboardPage })))
const GraphPage = lazy(() => import('./knowledge'))
const LearningPage = lazy(() => pages().then((module) => ({ default: module.LearningPage })))
const MasteryPage = lazy(() => pages().then((module) => ({ default: module.MasteryPage })))
const AdminOverviewPage = lazy(() => pages().then((module) => ({ default: module.AdminOverviewPage })))
const AdminUsersPage = lazy(() => pages().then((module) => ({ default: module.AdminUsersPage })))
const AdminKnowledgePage = lazy(() => pages().then((module) => ({ default: module.AdminKnowledgePage })))
const extensions = () => import('./extensions')
const ContentDiscoveryPage = lazy(() => extensions().then((module) => ({ default: module.ContentDiscoveryPage })))
const AdminPluginsPage = lazy(() => extensions().then((module) => ({ default: module.AdminPluginsPage })))
const AdminContentPage = lazy(() => extensions().then((module) => ({ default: module.AdminContentPage })))
const profile = () => import('./profile')
const ProfileFamilyPage = lazy(() => profile().then((module) => ({ default: module.ProfileFamilyPage })))
const FamilyAcceptPage = lazy(() => profile().then((module) => ({ default: module.FamilyAcceptPage })))
const language = () => import('./language')
const LanguageLearningPage = lazy(() => language().then((module) => ({ default: module.LanguageLearningPage })))
const TextbooksPage = lazy(() => import('./textbooks'))
const AICopilotPage = lazy(() => import('./ai'))

const { Header, Sider, Content } = Layout

function ProtectedApp() {
  const { user, activeUser, actAsPermission, linkedChildren, switchPerspective, signOut } = useAuth()
  const location = useLocation()
  const navigate = useNavigate()
  const [mobileOpen, setMobileOpen] = useState(false)
  const { message } = AntApp.useApp()

  const isActingAs = Boolean(user && activeUser && user.id !== activeUser.id)

  const items = [
    { key: '/', icon: <BarChartOutlined />, label: '学习概览' },
    { key: '/language', icon: <GlobalOutlined />, label: '语言学习' },
    { key: '/textbooks', icon: <ReadOutlined />, label: '教材库' },
    { key: '/ai', icon: <ReadOutlined />, label: 'AI 导师与计划' },
    { key: '/graph', icon: <ApartmentOutlined />, label: '知识图谱' },
    { key: '/learning', icon: <BookOutlined />, label: '学习记录' },
    { key: '/mastery', icon: <ReadOutlined />, label: '掌握度' },
    { key: '/content', icon: <CloudOutlined />, label: '内容发现' },
    { key: '/profile', icon: <UserOutlined />, label: '个人与家庭' },
    ...(user?.role === 'admin' ? [
      { type: 'divider' as const },
      { key: '/admin', icon: <DatabaseOutlined />, label: '后台概览' },
      { key: '/admin/users', icon: <TeamOutlined />, label: '用户管理' },
      { key: '/admin/knowledge', icon: <ApartmentOutlined />, label: '知识库管理' },
      { key: '/admin/plugins', icon: <ApiOutlined />, label: '插件管理' },
      { key: '/admin/content', icon: <CloudOutlined />, label: '内容渠道' },
    ] : []),
  ]
  const menu = <Menu mode="inline" selectedKeys={[location.pathname]} items={items} onClick={({ key }) => { navigate(key); setMobileOpen(false) }} />
  const brand = <div className="brand"><span className="brand-mark">A</span><span><strong>Alcor Learn</strong><small>个人与家庭学习档案</small></span></div>

  const perspectiveOptions = [
    ...(user ? [{ value: user.id, label: `本人：${user.display_name || user.username}` }] : []),
    ...linkedChildren.map((child) => ({
      value: child.user.id,
      label: `${child.user.display_name || child.user.username} (${child.relation_label} · ${child.permission === 'guardian' ? '协同' : '只读'})`,
    })),
  ]

  return (
    <Layout className="app-shell">
      <Sider className="desktop-sider" width={232} theme="light">{brand}{menu}</Sider>
      <Drawer className="mobile-nav" placement="left" width={264} open={mobileOpen} onClose={() => setMobileOpen(false)} styles={{ body: { padding: 0 } }}>{brand}{menu}</Drawer>
      <Layout>
        <Header className="app-header">
          <Button className="nav-trigger" type="text" icon={mobileOpen ? <MenuFoldOutlined /> : <MenuUnfoldOutlined />} onClick={() => setMobileOpen(true)} aria-label="打开导航" />
          <Typography.Text className="header-context">{items.find((item) => 'key' in item && item.key === location.pathname)?.label || 'Alcor Learn'}</Typography.Text>
          <Space style={{ marginLeft: 'auto' }} size={12}>
            {perspectiveOptions.length > 1 && (
              <Select
                size="middle"
                value={activeUser?.id || user?.id}
                style={{ minWidth: 196 }}
                suffixIcon={<SwapOutlined />}
                options={perspectiveOptions}
                onChange={(val) => {
                  void switchPerspective(val === user?.id ? null : val)
                  message.success(val === user?.id ? '已切回本人视角' : '已切换学习视角')
                }}
              />
            )}
            <Dropdown menu={{ items: [
              { key: 'profile', icon: <UserOutlined />, label: '个人档案与家庭管理', onClick: () => navigate('/profile') },
              ...(isActingAs ? [{ key: 'switch-self', icon: <SwapOutlined />, label: '切回本人视角', onClick: () => void switchPerspective(null) }] : []),
              { type: 'divider' },
              { key: 'logout', icon: <LogoutOutlined />, label: '退出登录', onClick: () => { signOut(); message.success('已退出登录') } },
            ] }}>
              <Button type="text" className="user-menu">
                <Avatar size={30} src={activeUser?.avatar_url} icon={<UserOutlined />} />
                <span>{activeUser?.display_name || activeUser?.username}</span>
                {isActingAs && <Tag color={actAsPermission === 'guardian' ? 'blue' : 'gold'} style={{ marginInlineEnd: 0 }}>子视角</Tag>}
              </Button>
            </Dropdown>
          </Space>
        </Header>
        {isActingAs && (
          <Alert
            banner
            type={actAsPermission === 'guardian' ? 'info' : 'warning'}
            message={
              <Space wrap>
                <span>
                  当前正在以 <strong>{actAsPermission === 'guardian' ? '协同管理' : '陪伴只读'}</strong> 视角查看{' '}
                  <strong>{activeUser?.display_name || activeUser?.username}</strong>
                  {activeUser?.age != null ? ` (${activeUser.age} 岁)` : ''}
                  {activeUser?.grade_or_title ? ` · ${activeUser.grade_or_title}` : ''} 的学习档案
                </span>
                <Button size="small" type="link" onClick={() => void switchPerspective(null)}>切回本人 ({user?.display_name || user?.username})</Button>
              </Space>
            }
          />
        )}
        <Content className="page-content"><Suspense fallback={<div className="page-loading">正在加载…</div>}>
          <Routes>
            <Route path="/" element={<DashboardPage />} />
            <Route path="/language" element={<LanguageLearningPage />} />
            <Route path="/textbooks" element={<TextbooksPage />} />
            <Route path="/ai" element={<AICopilotPage />} />
            <Route path="/graph" element={<GraphPage />} />
            <Route path="/learning" element={<LearningPage />} />
            <Route path="/mastery" element={<MasteryPage />} />
            <Route path="/content" element={<ContentDiscoveryPage />} />
            <Route path="/profile" element={<ProfileFamilyPage />} />
            <Route path="/family/accept" element={<FamilyAcceptPage />} />
            {user?.role === 'admin' && <>
              <Route path="/admin" element={<AdminOverviewPage />} />
              <Route path="/admin/users" element={<AdminUsersPage />} />
              <Route path="/admin/knowledge" element={<AdminKnowledgePage />} />
              <Route path="/admin/plugins" element={<AdminPluginsPage />} />
              <Route path="/admin/content" element={<AdminContentPage />} />
            </>}
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </Suspense></Content>
      </Layout>
    </Layout>
  )
}

export default function App() {
  const { user, loading } = useAuth()
  if (loading) return <div className="fullscreen-center"><Spin size="large" /></div>
  if (!user) return <Suspense fallback={<div className="fullscreen-center"><Spin size="large" /></div>}><Routes><Route path="*" element={<LoginPage />} /></Routes></Suspense>
  return <ProtectedApp />
}
