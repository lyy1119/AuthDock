import { useEffect, useRef, useState } from 'react'
import { Alert, Button, Input, Modal, Radio, type InputRef } from 'antd'
import {
  BookOutlined, CalendarOutlined, CloudOutlined, CodeOutlined, CustomerServiceOutlined,
  FolderOutlined, LogoutOutlined, MoonOutlined, PictureOutlined, SearchOutlined,
  SunOutlined, TeamOutlined, UserOutlined, VideoCameraOutlined,
} from '@ant-design/icons'
import { Brand } from './Brand'

type Service = { name: string; url: string; personal: boolean }
export type Session = { user: { username: string }; services?: Service[]; expires_at: string }
type Props = { session: Session; notice: string; appearance: string; onAppearance: (value: string) => void }

const glyphs = [
  [/music|audio|音乐/, CustomerServiceOutlined],
  [/dayfolio|calendar|日历|复盘/, CalendarOutlined],
  [/cloud|drive|disk|网盘|文件/, CloudOutlined],
  [/wiki|book|note|笔记|文档/, BookOutlined],
  [/photo|gallery|相册/, PictureOutlined],
  [/git|code|开发/, CodeOutlined],
  [/movie|video|影视|视频/, VideoCameraOutlined],
] as const

function ServiceLink({ service }: { service: Service }) {
  const { name, url } = service
  const address = url.slice('https://'.length)
  const key = name + ' ' + address.split('.')[0]
  const match = glyphs.findIndex(([pattern]) => pattern.test(key.toLowerCase()))
  const Icon = glyphs[match]?.[1]
  const color = (match < 0 ? name.charCodeAt(0) : match) % 6
  return <a className="service" href={url} title={name + ' · ' + address}>
    <span className={'tile tone-' + color} aria-hidden>{Icon ? <Icon /> : Array.from(name)[0]?.toUpperCase()}</span>
    <span className="caption">{name}</span>
  </a>
}

function Greeting({ name }: { name: string }) {
  const hour = new Date().getHours()
  const night = hour < 5 || hour >= 18
  const greeting = night ? '晚上好' : hour < 11 ? '早上好' : hour < 14 ? '中午好' : '下午好'
  return <h1>{night ? <MoonOutlined /> : <SunOutlined />}<span>{name}，{greeting}！</span></h1>
}

export default function Workspace({ session, notice, appearance, onAppearance }: Props) {
  const [search, setSearch] = useState(false)
  const [query, setQuery] = useState('')
  const [profile, setProfile] = useState(false)
  const [failure, setFailure] = useState(false)
  const [pending, setPending] = useState(false)
  const input = useRef<InputRef>(null)
  const keyword = query.trim().toLowerCase()
  const services = (session.services || []).filter(item =>
    (item.name + ' ' + item.url).toLowerCase().includes(keyword))
  const username = session.user.username

  useEffect(() => {
    if (search) input.current?.focus()
  }, [search])

  useEffect(() => {
    const expiry = Date.parse(session.expires_at)
    const check = () => {
      if (Date.now() >= expiry) location.replace('./')
    }
    const timer = window.setInterval(check, 15000)
    window.addEventListener('pageshow', check)
    return () => {
      clearInterval(timer)
      window.removeEventListener('pageshow', check)
    }
  }, [session.expires_at])

  async function logout() {
    setPending(true)
    try {
      const response = await fetch('./api/logout', { method: 'POST' })
      if (!response.ok || !(await response.json()).ok) throw new Error()
      location.replace('./')
    } catch {
      setFailure(true)
      setPending(false)
    }
  }

  function toggleSearch() {
    setQuery('')
    setSearch(!search)
  }

  return <div className="workspace">
    <header>
      <Brand />
      <nav>
        <Button type="text" aria-label="搜索" title="搜索" aria-expanded={search} onClick={toggleSearch} icon={<SearchOutlined />} />
        <i />
        <Button type="text" aria-label="我的" title="我的" onClick={() => setProfile(true)} icon={<UserOutlined />} />
      </nav>
    </header>
    <main>
      <Greeting name={username} />
      {notice && <Alert type="warning" message={notice} />}
      {search && <Input size="large" allowClear prefix={<SearchOutlined />} ref={input}
        placeholder="搜索服务名称或地址" aria-label="搜索服务" value={query}
        onChange={event => setQuery(event.target.value)} onPressEnter={() => {
          if (services.length === 1) location.assign(services[0].url)
        }} onKeyDown={event => { if (event.key === 'Escape') toggleSearch() }} />}
      {[true, false].map(personal => {
        const items = services.filter(item => item.personal === personal)
        if (!items.length) return null
        return <section key={String(personal)} className="panel category">
          <h2>{personal ? <FolderOutlined /> : <TeamOutlined />}
            {personal ? '个人服务' : '共享服务'}<small>{items.length}</small>
          </h2>
          <div className="grid">{items.map(item => <ServiceLink key={item.url} service={item} />)}</div>
        </section>
      })}
      {!services.length && <p role="status" className="panel empty">
        {keyword ? '没有找到匹配的服务' : '暂无可用服务，请联系管理员配置网关。'}
      </p>}
    </main>
    <footer>{location.host}</footer>
    <Modal title="我的" open={profile} footer={null} width={380} centered onCancel={() => setProfile(false)}>
      <p className="account"><UserOutlined /> {username}</p>
      <p>会话有效期至 {new Date(session.expires_at).toLocaleString('zh-CN')}</p>
      <div className="appearance">本机外观
        <Radio.Group optionType="button" buttonStyle="solid" aria-label="本机外观" value={appearance} onChange={e => onAppearance(e.target.value)} options={[
          { value: 'default', label: '默认' }, { value: 'light', label: '亮色' },
          { value: 'dark', label: '暗色' }, { value: 'auto', label: '系统' },
        ]} />
      </div>
      {failure && <Alert type="error" message="退出失败，请检查网络后重试。" />}
      <Button danger block icon={<LogoutOutlined />} loading={pending} onClick={logout}>退出登录</Button>
    </Modal>
  </div>
}
