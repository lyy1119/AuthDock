// Native Service Worker. Only handle portal navigations, never API calls,
// credentials, protected services or the management application.
const home = new URL(self.registration.scope)
const login = new URL('login', home)

self.addEventListener('activate', event => event.waitUntil(self.clients.claim()))

self.addEventListener('fetch', event => {
  const request = event.request
  if (request.method !== 'GET' || request.mode !== 'navigate') return
  const url = new URL(request.url)
  if (url.origin !== home.origin || (url.pathname !== home.pathname && url.pathname !== login.pathname)) return

  // Keep the fallback in the worker so no account data enters Cache Storage.
  event.respondWith(fetch(request).catch(() => new Response(`<!doctype html>
    <html lang="zh-CN"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
    <title>AuthDock · 离线</title>
    <style>body{color-scheme:light dark;background:Canvas;color:CanvasText;text-align:center;font:16px system-ui;padding:20vh 1em}a{color:light-dark(#11665f,#91e5cc)}</style>
    <h1>AuthDock</h1><p>暂时无法连接门户，请检查网络。</p><a href="">重新连接</a></html>`, {
    status: 503,
    headers: { 'Content-Type': 'text/html; charset=utf-8', 'Cache-Control': 'no-store' }
  })))
})
