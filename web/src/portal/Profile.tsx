import { useState } from 'react'
import { Alert, Button, ConfigProvider, Input, Modal, Popconfirm, Radio, Select } from 'antd'
import {
  AppstoreOutlined, CheckOutlined, DeleteOutlined, EditOutlined, LogoutOutlined,
  PlusOutlined, SkinOutlined, UserOutlined,
} from '@ant-design/icons'
import { defaults, unassigned, type Preferences, type Session } from './preferences'
import './profile.css'

const tabs = [
  { key: 'account', name: '账号', icon: <UserOutlined /> },
  { key: 'appearance', name: '外观', icon: <SkinOutlined /> },
  { key: 'categories', name: '分类', icon: <AppstoreOutlined /> },
]
const colors = [
  ['松绿', defaults.color], ['海蓝', '#2563eb'], ['靛青', '#4f46e5'], ['紫藤', '#853fc5'],
  ['玫瑰', '#be3666'], ['赤陶', '#bb4927'], ['石墨', '#475569'],
]

type Props = {
  session: Session
  appearance: string
  onAppearance: (value: string) => void
  onSaved: (prefs: Preferences) => void
}

export default function Profile({ session, appearance, onAppearance, onSaved }: Props) {
  const { user, preferences: prefs = defaults, services = [] } = session
  const [tab, setTab] = useState('account')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [custom, setCustom] = useState(prefs.color)
  const [editing, setEditing] = useState<string | null>(null)
  const [name, setName] = useState('')
  const clean = name.trim()
  const invalid = clean === unassigned || (clean !== editing && prefs.categories.includes(clean))

  async function save(next: Preferences) {
    setBusy(true)
    setError('')
    try {
      const response = await fetch('./api/preferences', {
        method: 'PUT', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username: user.username, preferences: next }),
      })
      if (response.status === 401) return location.replace('./')
      const data = await response.json()
      if (!response.ok || !data.ok) throw new Error(data.message || '保存失败')
      onSaved(next)
      setCustom(next.color)
      setEditing(null)
    } catch (e) {
      setError(e instanceof Error ? e.message : '保存失败，请重试')
    } finally {
      setBusy(false)
    }
  }

  async function logout() {
    setBusy(true)
    try {
      const response = await fetch('./api/logout', { method: 'POST' })
      if (!response.ok || !(await response.json()).ok) throw new Error()
      location.replace('./')
    } catch {
      setError('退出失败，请检查网络后重试。')
      setBusy(false)
    }
  }

  function edit(previous = '') {
    setName(previous)
    setEditing(previous)
    setError('')
  }

  function updateCategory(previous: string, next: string) {
    const categories = previous
      ? prefs.categories.map(item => item === previous ? next : item).filter(Boolean)
      : [...prefs.categories, next]
    const assignments = { ...prefs.assignments }
    for (const id of Object.keys(assignments).map(Number)) {
      if (assignments[id] !== previous) continue
      if (next) assignments[id] = next
      else delete assignments[id]
    }
    void save({ ...prefs, categories, assignments })
  }

  function assign(id: number, value: string) {
    const assignments = { ...prefs.assignments }
    if (value) assignments[id] = value
    else delete assignments[id]
    void save({ ...prefs, assignments })
  }

  return <main className="profile">
    <h1>我的</h1>
    <p>账号资料、门户外观与服务分类</p>
    <div className="settings">
      <nav className="panel tabs" aria-label="设置分类">
        {tabs.map(item => <button key={item.key} aria-pressed={tab === item.key}
          onClick={() => setTab(item.key)}>{item.icon}{item.name}</button>)}
      </nav>
      <ConfigProvider componentDisabled={busy}>
        <div className="settings-body" aria-busy={busy}>
          {error && editing === null && <Alert type="error" message={error} />}
          {tab === 'account' && <section className="panel">
            <h2>账号资料</h2>
            <div className="row">用户名<strong>{user.username}</strong></div>
            <div className="row">会话有效期至<span>{new Date(session.expires_at).toLocaleString('zh-CN')}</span></div>
            <div className="row"><Button danger icon={<LogoutOutlined />} onClick={logout}>退出登录</Button></div>
          </section>}
          {tab === 'appearance' && <>
            <section className="panel">
              <h2>显示模式</h2>
              <p>默认沿用管理员设置。显示模式仅对这台设备生效。</p>
              <Radio.Group optionType="button" buttonStyle="solid" aria-label="显示模式" value={appearance}
                onChange={e => onAppearance(e.target.value)} options={[
                  { value: 'default', label: '默认' }, { value: 'light', label: '亮色' },
                  { value: 'dark', label: '暗色' }, { value: 'auto', label: '系统' },
                ]} />
            </section>
            <section className="panel">
              <h2>门户主题色</h2>
              <p>选择预设颜色或自定义颜色，自动同步到你的其他设备。过浅的颜色会加深以保证文字清晰。</p>
              <div className="palette">
                {colors.map(([label, color]) => <button key={color} aria-label={label} title={label}
                  disabled={busy} aria-pressed={color === prefs.color} style={{ background: color }}
                  onClick={() => save({ ...prefs, color })}>{color === prefs.color && <CheckOutlined />}</button>)}
              </div>
              <div className="row">
                <label className="picker"><input type="color" aria-label="自定义主题色" value={custom}
                  disabled={busy} onChange={event => setCustom(event.target.value)} />{custom.toUpperCase()}</label>
                <Button disabled={busy || custom === prefs.color} onClick={() => save({ ...prefs, color: custom })}>应用颜色</Button>
              </div>
            </section>
          </>}
          {tab === 'categories' && <>
            <section className="panel">
              <div className="row"><h2>我的分类</h2>
                <Button type="primary" icon={<PlusOutlined />} disabled={busy || prefs.categories.length >= 64}
                  onClick={() => edit()}>新建分类</Button></div>
              <p>空分类在首页隐藏。删除分类后，原有服务会移到「未分类」。</p>
              {prefs.categories.map(category => <div className="row" key={category}>
                <strong>{category}</strong>
                <span className="actions">
                  <Button type="text" aria-label={'重命名' + category} icon={<EditOutlined />} onClick={() => edit(category)} />
                  <Popconfirm title="删除分类并将服务移至未分类？" onConfirm={() => updateCategory(category, '')}>
                    <Button type="text" danger aria-label={'删除' + category} icon={<DeleteOutlined />} />
                  </Popconfirm>
                </span>
              </div>)}
            </section>
            <section className="panel">
              <h2>服务归类</h2>
              {!services.length && <p>暂无可用服务</p>}
              {services.map(service => <div className="row" key={service.id}>
                <div><strong>{service.name}</strong><small>{service.url.replace(/^https?:\/\//, '')}</small></div>
                <Select aria-label={service.name + '的分类'} value={prefs.assignments[service.id] || ''}
                  options={[{ value: '', label: unassigned }, ...prefs.categories.map(value => ({ value, label: value }))]}
                  onChange={value => assign(service.id, value)} />
              </div>)}
            </section>
          </>}
        </div>
      </ConfigProvider>
    </div>
    <Modal title={editing ? '重命名分类' : '新建分类'} open={editing !== null} onCancel={() => setEditing(null)}
      okText="保存" confirmLoading={busy} okButtonProps={{ disabled: !clean || invalid }}
      onOk={() => updateCategory(editing || '', clean)}>
      <Input aria-label="分类名称" placeholder="例如：影音娱乐" value={name} maxLength={32}
        onChange={event => setName(event.target.value)} />
      {invalid && <p role="alert">此名称已使用，请换一个名称。</p>}
      {error && <Alert type="error" message={error} />}
    </Modal>
  </main>
}
