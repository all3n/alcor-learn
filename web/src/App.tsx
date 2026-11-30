import { lazy, Suspense, useState } from 'react'
import { Navigate, Route, Routes, useLocation, useNavigate } from 'react-router-dom'
import { App as AntApp, Avatar, Button, Drawer, Dropdown, Layout, Menu, Spin, Typography } from 'antd'
import {
  ApartmentOutlined, BarChartOutlined, BookOutlined, DatabaseOutlined, LogoutOutlined,
  MenuFoldOutlined, MenuUnfoldOutlined, ReadOutlined, TeamOutlined, UserOutlined, ApiOutlined, CloudOutlined,
} from '@ant-design/icons'
import { useAuth } from './auth'

const pages = () => import('./pages')
const LoginPage = lazy(() => pages().then((module) => ({ default: module.LoginPage })))
const DashboardPage = lazy(() => pages().then((module) => ({ default: module.DashboardPage })))
const GraphPage = lazy(() => pages().then((module) => ({ default: module.GraphPage })))
const LearningPage = lazy(() => pages().then((module) => ({ default: module.LearningPage })))
const MasteryPage = lazy(() => pages().then((module) => ({ default: module.MasteryPage })))
const AdminOverviewPage = lazy(() => pages().then((module) => ({ default: module.AdminOverviewPage })))
const AdminUsersPage = lazy(() => pages().then((module) => ({ default: module.AdminUsersPage })))
const AdminKnowledgePage = lazy(() => pages().then((module) => ({ default: module.AdminKnowledgePage })))
const extensions = () => import('./extensions')
const ContentDiscoveryPage = lazy(() => extensions().then((module) => ({ default: module.ContentDiscoveryPage })))
const AdminPluginsPage = lazy(() => extensions().then((module) => ({ default: module.AdminPluginsPage })))
const AdminContentPage = lazy(() => extensions().then((module) => ({ default: module.AdminContentPage })))

const { Header, Sider, Content } = Layout

function ProtectedApp() {
  const { user, signOut } = useAuth()
  const location = useLocation()
  const navigate = useNavigate()
  const [mobileOpen, setMobileOpen] = useState(false)
  const { message } = AntApp.useApp()

  const items = [
    { key: '/', icon: <BarChartOutlined />, label: '学习概览' },
    { key: '/graph', icon: <ApartmentOutlined />, label: '知识图谱' },
    { key: '/learning', icon: <BookOutlined />, label: '学习记录' },
    { key: '/mastery', icon: <ReadOutlined />, label: '掌握度' },
    { key: '/content', icon: <CloudOutlined />, label: '内容发现' },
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
  const brand = <div className="brand"><span className="brand-mark">A</span><span><strong>Alcor Learn</strong><small>个人学习档案</small></span></div>

  return (
    <Layout className="app-shell">
      <Sider className="desktop-sider" width={232} theme="light">{brand}{menu}</Sider>
      <Drawer className="mobile-nav" placement="left" width={264} open={mobileOpen} onClose={() => setMobileOpen(false)} styles={{ body: { padding: 0 } }}>{brand}{menu}</Drawer>
      <Layout>
        <Header className="app-header">
          <Button className="nav-trigger" type="text" icon={mobileOpen ? <MenuFoldOutlined /> : <MenuUnfoldOutlined />} onClick={() => setMobileOpen(true)} aria-label="打开导航" />
          <Typography.Text className="header-context">{items.find((item) => 'key' in item && item.key === location.pathname)?.label || 'Alcor Learn'}</Typography.Text>
          <Dropdown menu={{ items: [
            { key: 'profile', icon: <UserOutlined />, label: user?.display_name || user?.username },
            { type: 'divider' },
            { key: 'logout', icon: <LogoutOutlined />, label: '退出登录', onClick: () => { signOut(); message.success('已退出登录') } },
          ] }}>
            <Button type="text" className="user-menu"><Avatar size={30} src={user?.avatar_url} icon={<UserOutlined />} /><span>{user?.display_name || user?.username}</span></Button>
          </Dropdown>
        </Header>
        <Content className="page-content"><Suspense fallback={<div className="page-loading">正在加载…</div>}>
          <Routes>
            <Route path="/" element={<DashboardPage />} />
            <Route path="/graph" element={<GraphPage />} />
            <Route path="/learning" element={<LearningPage />} />
            <Route path="/mastery" element={<MasteryPage />} />
            <Route path="/content" element={<ContentDiscoveryPage />} />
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
