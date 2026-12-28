import { useEffect, useState, useSyncExternalStore } from 'react'
import { createRoot } from 'react-dom/client'
import { Alert, Button, ConfigProvider, Form, Input, Spin, theme } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import { LockOutlined, UserOutlined } from '@ant-design/icons'
import { Brand } from './Brand'
import Workspace from './Workspace'
import { defaults, readableColor, type Session } from './preferences'
import './portal.css'

const root = document.documentElement
const admin = root.dataset.mode === 'admin'
const appearanceKey = 'authdock.portal.appearance'
const media = matchMedia('(prefers-color-scheme: dark)')
const subscribe = (notify: () => void) => {
  media.addEventListener('change', notify)
  return () => media.removeEventListener('change', notify)
}
const preference = root.dataset.theme
const returnTo = new URLSearchParams(location.search).get('return_to') || ''

if (!admin && import.meta.env.PROD) {
  const link = document.createElement('link')
  link.rel = 'manifest'
  link.href = './manifest.webmanifest'
  document.head.append(link)
  if (window.isSecureContext && 'serviceWorker' in navigator) {
    navigator.serviceWorker.register('./sw.js', { scope: './' }).catch(error => {
      console.warn('无法注册门户 Service Worker', error)
    })
  }
}

function Entry() {
  const [appearance, setAppearance] = useState(() => {
    try { return (!admin && localStorage.getItem(appearanceKey)) || 'default' }
    catch { return 'default' }
  })
  const systemDark = useSyncExternalStore(subscribe, () => media.matches)
  const mode = appearance === 'default' ? preference : appearance
  const dark = mode === 'dark' || (mode === 'auto' && systemDark)
  const [session, setSession] = useState<Session>()
  const color = admin ? '#2563eb' : session?.preferences?.color ?? defaults.color
  const primary = readableColor(color)
  const [checking, setChecking] = useState(!admin)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    root.dataset.theme = dark ? 'dark' : 'light'
    root.style.setProperty('--primary', primary)
    root.style.setProperty('--chosen', color)
    document.querySelector('meta[name="theme-color"]')?.setAttribute('content', primary)
  }, [dark, primary, color])

  useEffect(() => {
    if (!session) document.title = admin ? 'AuthDock · 管理登录' : 'AuthDock · 服务门户'
  }, [session])

  useEffect(() => {
    if (admin) return
    const controller = new AbortController()
    fetch('./api/session', { cache: 'no-store', signal: controller.signal })
      .then(async response => {
        if (response.status === 401) return
        if (!response.ok) throw new Error()
        const data = await response.json()
        if (data.ok && data.user) setSession(data)
      })
      .catch(() => setError('无法确认登录状态，请检查网络后刷新页面。'))
      .finally(() => setChecking(false))
    return () => controller.abort()
  }, [])

  async function login(values: { username: string; password: string }) {
    setBusy(true)
    setError('')
    try {
      const response = await fetch(admin ? './api/auth/login' : './api/login', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ...values, username: values.username.trim(), ...(!admin && { return_to: returnTo }) }),
      })
      const data = await response.json()
      if (!response.ok || !data.ok) return setError(data.message || '登录失败')
      if (admin) return location.replace('./admin/')
      if (data.redirect_to) return location.replace(data.redirect_to)
      // Keep the native client's token pair out of React state.
      setSession({ user: data.user, services: data.services, preferences: data.preferences, expires_at: data.expires_at })
      if (data.return_to_rejected) setError('原地址不属于网关域名，已取消跳转。')
      history.replaceState(null, '', './')
    } catch {
      setError('无法连接服务器，请稍后重试。')
    } finally {
      setBusy(false)
    }
  }

  function changeAppearance(value: string) {
    setAppearance(value)
    try { localStorage.setItem(appearanceKey, value) } catch { /* Private browsing. */ }
  }

  return <ConfigProvider locale={zhCN} theme={{
    algorithm: dark ? theme.darkAlgorithm : theme.defaultAlgorithm,
    token: { colorPrimary: primary, borderRadius: 10, fontFamily: 'inherit' },
  }}>
    {checking ? <div className="center"><Spin size="large" /></div> : session ?
      <Workspace session={session} notice={error} appearance={appearance} onAppearance={changeAppearance}
        onSaved={preferences => setSession({ ...session, preferences })} /> :
      <main className="center">
        <section className="panel sign-in">
          <h1><Brand /></h1>
          <p>{admin ? '管理员登录' : '使用你的账号登录'}</p>
          <Form layout="vertical" size="large" onFinish={login} requiredMark={false}>
            <Form.Item label="用户名" name="username" rules={[{ required: true, whitespace: true }]}>
              <Input prefix={<UserOutlined />} maxLength={20} autoComplete="username" autoFocus />
            </Form.Item>
            <Form.Item label="密码" name="password" rules={[{ required: true }]}>
              <Input.Password prefix={<LockOutlined />} autoComplete="current-password" />
            </Form.Item>
            {error && <Alert type="error" message={error} />}
            <Button block type="primary" htmlType="submit" loading={busy}>登录</Button>
          </Form>
        </section>
      </main>}
  </ConfigProvider>
}


createRoot(document.getElementById('root')!).render(<Entry />)
