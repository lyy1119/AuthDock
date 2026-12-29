import { useEffect, useRef, useState } from 'react'
import { Alert, Button, Input, type InputRef } from 'antd'
import {
  BookOutlined, CalendarOutlined, CloudOutlined, CodeOutlined, CustomerServiceOutlined,
  FolderOutlined, MoonOutlined, PictureOutlined, SearchOutlined,
  SunOutlined, InboxOutlined, UserOutlined, VideoCameraOutlined,
} from '@ant-design/icons'
import { Brand } from './Brand'
import Profile from './Profile'
import { defaults, groups, unassigned, type Preferences, type Session, type Service } from './preferences'

type Props = { session: Session; notice: string; appearance: string; onAppearance: (value: string) => void; onSaved: (prefs: Preferences) => void }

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
  const address = url.replace(/^https?:\/\//, '')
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

export default function Workspace({ session, notice, appearance, onAppearance, onSaved }: Props) {
  const [search, setSearch] = useState(false)
  const [query, setQuery] = useState('')
  const [profile, setProfile] = useState(location.hash === '#/me')
  useEffect(() => {
    const change = () => {
      // Resolve old service bookmarks only against this account's launch list.
      const legacy = session.services?.find(item => location.hash === '#/service/' + item.id)
      if (legacy) {
        location.replace(legacy.url)
        return
      }
      setProfile(location.hash === '#/me')
      window.scrollTo(0, 0)
    }
    change()
    window.addEventListener('hashchange', change)
    return () => window.removeEventListener('hashchange', change)
  }, [session.services])
  useEffect(() => {
    document.title = profile ? '我的 · AuthDock' : 'AuthDock · 服务门户'
  }, [profile])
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

  function toggleSearch() {
    setQuery('')
    setSearch(!search)
  }

  return <div className="workspace">
    <header>
      <Brand />
      {profile ? <a className="back" href="#/">返回门户</a> : <nav>
        <Button type="text" aria-label="搜索" title="搜索" aria-expanded={search} onClick={toggleSearch} icon={<SearchOutlined />} />
        <i />
        <Button type="text" aria-label="我的" title="我的" href="#/me" icon={<UserOutlined />} />
      </nav>}
    </header>
    {profile ? <Profile session={session} appearance={appearance} onAppearance={onAppearance} onSaved={onSaved} /> : <main>
      <Greeting name={username} />
      {notice && <Alert type="warning" message={notice} />}
      {search && <Input size="large" allowClear prefix={<SearchOutlined />} ref={input}
        placeholder="搜索服务名称或地址" aria-label="搜索服务" value={query}
        onChange={event => setQuery(event.target.value)} onPressEnter={() => {
          if (services.length === 1) location.assign(services[0].url)
        }} onKeyDown={event => { if (event.key === 'Escape') toggleSearch() }} />}
      {groups(services, session.preferences ?? defaults).map(([name, items]) => {
        return <section key={name} className="panel category">
          <h2>{name === unassigned ? <InboxOutlined /> : <FolderOutlined />}
            {name}<small>{items.length}</small>
          </h2>
          <div className="grid">{items.map(item => <ServiceLink key={item.url} service={item} />)}</div>
        </section>
      })}
      {!services.length && <p role="status" className="panel empty">
        {keyword ? '没有找到匹配的服务' : '暂无可用服务，请联系管理员配置网关。'}
      </p>}
    </main>}
    <footer>{location.host}</footer>
  </div>
}
