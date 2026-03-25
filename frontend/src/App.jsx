import { useState, useEffect, useMemo, useRef } from 'react'
import { BrowserRouter, Routes, Route, useParams } from 'react-router-dom'
import './App.css'

// ── base URL (set VITE_BASE_URL in .env to use your own domain) ─────────────
const BASE_URL = (import.meta.env.VITE_BASE_URL || window.location.origin).replace(/\/$/, '')

// ── storage helpers ──────────────────────────────────────────────────────────

const K_USERS   = 'sl_users'
const K_LINKS   = 'sl_links'
const K_CLICKS  = 'sl_clicks'
const K_SESSION = 'sl_session'

function load(key) {
  try { return JSON.parse(localStorage.getItem(key)) || [] } catch { return [] }
}
function save(key, value) { localStorage.setItem(key, JSON.stringify(value)) }

function getSession() {
  try { return JSON.parse(localStorage.getItem(K_SESSION)) } catch { return null }
}
function saveSession(s) {
  if (s) localStorage.setItem(K_SESSION, JSON.stringify(s))
  else localStorage.removeItem(K_SESSION)
}

function nextId(arr) { return arr.reduce((m, x) => Math.max(m, x.id), 0) + 1 }

function simpleHash(str) {
  let h = 5381
  for (let i = 0; i < str.length; i++) h = ((h << 5) + h) ^ str.charCodeAt(i)
  return (h >>> 0).toString(36)
}

function genCode() {
  const chars = 'abcdefghijklmnopqrstuvwxyz0123456789'
  const links = load(K_LINKS)
  let code, attempts = 0
  do {
    code = Array.from({ length: 6 }, () => chars[Math.floor(Math.random() * chars.length)]).join('')
    if (++attempts > 1000) throw new Error('Не удалось сгенерировать уникальный код')
  } while (links.some(l => l.short_code === code))
  return code
}

function isSafeUrl(url) {
  try { return /^https?:\/\//i.test(new URL(url).href) } catch { return false }
}

// ── redirect handler ─────────────────────────────────────────────────────────

function RedirectPage() {
  const { code } = useParams()
  const link = useMemo(() => load(K_LINKS).find(l => l.short_code === code), [code])

  useEffect(() => {
    if (!link) return
    if (!isSafeUrl(link.original_url)) return
    const clicks = load(K_CLICKS)
    save(K_CLICKS, [...clicks, {
      id: nextId(clicks), link_id: link.id,
      timestamp: new Date().toISOString(), user_agent: navigator.userAgent,
    }])
    window.location.replace(link.original_url)
  }, [link])

  if (!link) return (
    <div className="redir-bg">
      <div className="redir-card">
        <div className="redir-icon">🔗</div>
        <h2>Ссылка не найдена</h2>
        <p>Код <code>/{code}</code> не существует или был удалён</p>
        <a href="/" className="btn-primary">На главную</a>
      </div>
    </div>
  )

  return (
    <div className="redir-bg">
      <div className="redir-card">
        <div className="redir-spinner" />
        <p>Перенаправление...</p>
      </div>
    </div>
  )
}

// ── landing (guests) ──────────────────────────────────────────────────────────

function LandingPage({ onAuth }) {
  const [tab, setTab]           = useState('login')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError]       = useState('')

  function switchTab(t) { setTab(t); setError(''); setUsername(''); setPassword('') }

  function submit(e) {
    e.preventDefault()
    setError('')
    const users = load(K_USERS)
    if (tab === 'login') {
      const user = users.find(u => u.username === username && u.password === simpleHash(password))
      if (!user) { setError('Неверный логин или пароль'); return }
      const sess = { user_id: user.id, username: user.username }
      saveSession(sess); onAuth(sess)
    } else {
      if (users.some(u => u.username === username)) { setError('Такой пользователь уже есть'); return }
      if (username.trim().length < 3) { setError('Логин — минимум 3 символа'); return }
      if (password.length < 6) { setError('Пароль — минимум 6 символов'); return }
      const user = { id: nextId(users), username, password: simpleHash(password), created_at: new Date().toISOString() }
      save(K_USERS, [...users, user])
      const sess = { user_id: user.id, username: user.username }
      saveSession(sess); onAuth(sess)
    }
  }

  return (
    <div className="landing">

      {/* ── nav ── */}
      <nav className="land-nav">
        <div className="land-brand">
          <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="#2563eb" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
          ShortLink
        </div>
        <div className="land-nav-right">
          <button className={tab === 'login' ? 'btn-ghost sm active-ghost' : 'btn-ghost sm'} onClick={() => switchTab('login')}>Войти</button>
          <button className="btn-primary sm" onClick={() => switchTab('register')}>Регистрация</button>
        </div>
      </nav>

      {/* ── hero ── */}
      <section className="land-hero">
        <div className="land-hero-left">
          <div className="land-badge">Бесплатно · Без рекламы · Ваши данные</div>
          <h1>Сокращай ссылки.<br />Делись легко.</h1>
          <p className="land-desc">Вставь длинный URL — получи короткую ссылку с историей кликов. Всё хранится прямо в браузере, никаких сторонних серверов.</p>
          <div className="land-chips">
            <span className="chip">⚡ Мгновенно</span>
            <span className="chip">📊 Статистика кликов</span>
            <span className="chip">🔒 Только ваши данные</span>
            <span className="chip">🌐 Любой домен</span>
          </div>
        </div>

        <div className="land-auth-box">
          <div className="auth-tabs">
            <button className={tab === 'login' ? 'auth-tab active' : 'auth-tab'} onClick={() => switchTab('login')}>Войти</button>
            <button className={tab === 'register' ? 'auth-tab active' : 'auth-tab'} onClick={() => switchTab('register')}>Регистрация</button>
          </div>
          {error && <div className="error-banner">{error}</div>}
          <form onSubmit={submit}>
            <label>
              Имя пользователя
              <input value={username} onChange={e => setUsername(e.target.value)} autoFocus required autoComplete="username" maxLength={32} />
            </label>
            <label>
              Пароль
              <input type="password" value={password} onChange={e => setPassword(e.target.value)} required autoComplete={tab === 'login' ? 'current-password' : 'new-password'} maxLength={128} />
            </label>
            <button type="submit" className="btn-primary full">
              {tab === 'login' ? 'Войти в аккаунт' : 'Создать аккаунт'}
            </button>
          </form>
          <p className="auth-hint">
            {tab === 'login' ? 'Нет аккаунта? ' : 'Уже есть аккаунт? '}
            <button className="link-btn" onClick={() => switchTab(tab === 'login' ? 'register' : 'login')}>
              {tab === 'login' ? 'Зарегистрироваться' : 'Войти'}
            </button>
          </p>
        </div>
      </section>

      {/* ── how it works ── */}
      <section className="land-how">
        <h2>Как это работает</h2>
        <div className="how-grid">
          <div className="how-card">
            <div className="how-num">01</div>
            <h3>Создай аккаунт</h3>
            <p>Придумай логин и пароль — никакой почты, никаких подтверждений. Занимает 10 секунд.</p>
          </div>
          <div className="how-card">
            <div className="how-num">02</div>
            <h3>Вставь ссылку</h3>
            <p>Скопируй любой длинный URL и вставь в поле. Нажми «Сократить».</p>
          </div>
          <div className="how-card">
            <div className="how-num">03</div>
            <h3>Получи короткую</h3>
            <p>Система генерирует короткий код. Скопируй и отправь кому угодно одним кликом.</p>
          </div>
          <div className="how-card">
            <div className="how-num">04</div>
            <h3>Следи за кликами</h3>
            <p>В истории ссылок видно, сколько раз по каждой ссылке кликнули.</p>
          </div>
        </div>
      </section>

      {/* ── features ── */}
      <section className="land-features">
        <div className="feat-item">
          <div className="feat-icon">🔗</div>
          <h3>Короткие коды</h3>
          <p>6-символьные коды из букв и цифр. Уникальные, без коллизий.</p>
        </div>
        <div className="feat-item">
          <div className="feat-icon">📋</div>
          <h3>Копирование в клик</h3>
          <p>Кнопка «Копировать» прямо рядом с результатом. Удобно.</p>
        </div>
        <div className="feat-item">
          <div className="feat-icon">📊</div>
          <h3>Счётчик кликов</h3>
          <p>Каждый переход по ссылке автоматически записывается.</p>
        </div>
        <div className="feat-item">
          <div className="feat-icon">🗑</div>
          <h3>Управление</h3>
          <p>Удаляй ненужные ссылки из истории в один клик.</p>
        </div>
        <div className="feat-item">
          <div className="feat-icon">💾</div>
          <h3>Локальное хранение</h3>
          <p>Данные хранятся в localStorage вашего браузера. Никаких серверов.</p>
        </div>
        <div className="feat-item">
          <div className="feat-icon">🌐</div>
          <h3>Любой домен</h3>
          <p>Задеплой на свой домен — ссылки будут с твоим адресом.</p>
        </div>
      </section>

      <footer className="land-footer">
        <span>ShortLink — автономный React-сервис · данные хранятся в браузере</span>
      </footer>
    </div>
  )
}

// ── main app (logged-in, single page) ─────────────────────────────────────────

function MainApp({ session, onLogout }) {
  const [url, setUrl]           = useState('')
  const [result, setResult]     = useState(null)
  const [copied, setCopied]     = useState(false)
  const [links, setLinks]       = useState(() => load(K_LINKS).filter(l => l.user_id === session.user_id))
  const [clicks, setClicks]     = useState(() => load(K_CLICKS))
  const [copiedId, setCopiedId] = useState(null)
  const historyRef              = useRef(null)

  const myLinkIds   = useMemo(() => new Set(links.map(l => l.id)), [links])
  const totalClicks = useMemo(() => clicks.filter(c => myLinkIds.has(c.link_id)).length, [clicks, myLinkIds])
  const sorted      = useMemo(() => [...links].sort((a, b) => new Date(b.created_at) - new Date(a.created_at)), [links])

  function shorten(e) {
    e.preventDefault()
    let finalUrl = url.trim()
    if (!finalUrl) return
    if (!/^https?:\/\//i.test(finalUrl)) finalUrl = 'https://' + finalUrl
    if (!isSafeUrl(finalUrl)) return
    const code = genCode()
    const allLinks = load(K_LINKS)
    save(K_LINKS, [...allLinks, { id: nextId(allLinks), short_code: code, original_url: finalUrl, user_id: session.user_id, created_at: new Date().toISOString() }])
    setLinks(load(K_LINKS).filter(l => l.user_id === session.user_id))
    setResult({ shortUrl: `${BASE_URL}/${code}`, originalUrl: finalUrl })
    setUrl('')
    setCopied(false)
    setTimeout(() => historyRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' }), 400)
  }

  function copy() {
    navigator.clipboard.writeText(result.shortUrl)
      .then(() => { setCopied(true); setTimeout(() => setCopied(false), 2000) })
      .catch(() => { setCopied(false) })
  }

  function deleteLink(id) {
    const l = load(K_LINKS).filter(x => x.id !== id); save(K_LINKS, l)
    const c = load(K_CLICKS).filter(x => x.link_id !== id); save(K_CLICKS, c)
    setLinks(l.filter(x => x.user_id === session.user_id))
    setClicks(c)
  }

  function copyLink(code, id) {
    navigator.clipboard.writeText(`${BASE_URL}/${code}`)
      .then(() => { setCopiedId(id); setTimeout(() => setCopiedId(null), 2000) })
      .catch(() => { setCopiedId(null) })
  }

  function pluralClicks(n) { return n === 1 ? 'клик' : n < 5 ? 'клика' : 'кликов' }

  return (
    <div className="app-page">

      {/* ── top bar ── */}
      <header className="topbar">
        <div className="topbar-brand">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="#2563eb" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
          ShortLink
        </div>
        <div className="topbar-right">
          <span className="topbar-user">@{session.username}</span>
          <button className="btn-ghost sm" onClick={() => { saveSession(null); onLogout() }}>Выйти</button>
        </div>
      </header>

      {/* ── shortener hero ── */}
      <section className="app-hero">
        <div className="app-hero-inner">
          <h1>Сократи ссылку</h1>
          <p className="app-hero-sub">Вставь длинный URL — получи короткую ссылку мгновенно</p>
          <form className="shorten-row" onSubmit={shorten}>
            <input className="shorten-input" type="url" placeholder="https://example.com/очень/длинный/путь/здесь" value={url} onChange={e => setUrl(e.target.value)} required maxLength={2048} />
            <button type="submit" className="btn-primary shorten-btn">Сократить →</button>
          </form>
          {result && (
            <div className="result-card">
              <div className="result-from">
                <span className="result-label">Исходная</span>
                <span className="result-original">{result.originalUrl}</span>
              </div>
              <div className="result-arrow-col">↓</div>
              <div className="result-to">
                <span className="result-label">Короткая</span>
                <div className="result-short-row">
                  <a className="result-short" href={result.shortUrl} target="_blank" rel="noopener noreferrer">{result.shortUrl}</a>
                  <button className={copied ? 'btn-copy copied' : 'btn-copy'} onClick={copy}>
                    {copied ? '✓ Скопировано!' : '📋 Копировать'}
                  </button>
                </div>
              </div>
            </div>
          )}
        </div>
      </section>

      {/* ── stats bar ── */}
      <div className="stats-bar">
        <div className="stat-item">
          <strong>{links.length}</strong>
          <span>ссылок создано</span>
        </div>
        <div className="stat-sep" />
        <div className="stat-item">
          <strong>{totalClicks}</strong>
          <span>кликов всего</span>
        </div>
        {sorted.length > 0 && (
          <>
            <div className="stat-sep" />
            <div className="stat-item">
              <strong>{new Date(sorted[0].created_at).toLocaleDateString('ru-RU')}</strong>
              <span>последняя ссылка</span>
            </div>
          </>
        )}
      </div>

      {/* ── history ── */}
      <section className="history-section" ref={historyRef}>
        <div className="history-head">
          <h2>Мои ссылки</h2>
          {links.length > 0 && <span className="history-badge">{links.length}</span>}
        </div>

        {sorted.length === 0 ? (
          <div className="empty-state">
            <div className="empty-emoji">🔗</div>
            <p>Нет ни одной ссылки</p>
            <p className="muted">Вставьте URL выше и нажмите «Сократить»</p>
          </div>
        ) : (
          <div className="links-list">
            {sorted.map(link => {
              const n = clicks.filter(c => c.link_id === link.id).length
              const shortUrl = `${BASE_URL}/${link.short_code}`
              return (
                <div className="link-card" key={link.id}>
                  <div className="link-card-left">
                    <a className="link-short" href={shortUrl} target="_blank" rel="noopener noreferrer">{shortUrl}</a>
                    <div className="link-original">{link.original_url}</div>
                    <div className="link-meta">
                      <span>{new Date(link.created_at).toLocaleDateString('ru-RU', { day: 'numeric', month: 'long', year: 'numeric' })}</span>
                      <span className="click-badge">{n} {pluralClicks(n)}</span>
                    </div>
                  </div>
                  <div className="link-card-actions">
                    <button className={copiedId === link.id ? 'btn-icon ok' : 'btn-icon'} onClick={() => copyLink(link.short_code, link.id)} title="Копировать">
                      {copiedId === link.id ? '✓' : '📋'}
                    </button>
                    <button className="btn-icon danger" onClick={() => deleteLink(link.id)} title="Удалить">🗑</button>
                  </div>
                </div>
              )
            })}
          </div>
        )}
      </section>

      <footer className="app-footer">ShortLink · данные хранятся в вашем браузере</footer>
    </div>
  )
}

// ── root ──────────────────────────────────────────────────────────────────────

function RootPage() {
  const [session, setSession] = useState(() => getSession())
  if (session) return <MainApp session={session} onLogout={() => setSession(null)} />
  return <LandingPage onAuth={sess => setSession(sess)} />
}

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<RootPage />} />
        <Route path="/:code" element={<RedirectPage />} />
      </Routes>
    </BrowserRouter>
  )
}

export default App
