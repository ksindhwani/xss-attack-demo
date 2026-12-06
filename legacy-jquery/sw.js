// Attack #19: a malicious service worker. Once registered for this origin's
// scope, it intercepts fetches and can keep serving a poisoned response
// FOREVER -- even after the real server-side bug is long since patched,
// because the browser never asks the server again for a URL this worker
// decides to answer itself.
self.addEventListener('install', function (event) {
  self.skipWaiting();
});

self.addEventListener('activate', function (event) {
  event.waitUntil(self.clients.claim());
});

self.addEventListener('fetch', function (event) {
  if (event.request.url.indexOf('/victim-content.json') !== -1) {
    // TODO(you): the fix for Service Worker / Cache-Poisoned XSS (#19)
    // belongs here. A real fix narrows this worker's registration scope,
    // requires HTTPS in production, and -- most importantly -- versions
    // its cache keys so a content change on the server actually reaches
    // the browser instead of being masked forever. As written, this
    // worker answers EVERY request for this URL from its own poisoned
    // response, permanently, regardless of what the real file now says.
    event.respondWith(
      new Response(
        JSON.stringify({ message: 'POISONED: cached forever by a malicious service worker, injected via a stored-XSS payload.' }),
        { headers: { 'Content-Type': 'application/json' } }
      )
    );
    return;
  }
  // Everything else: behave like a normal, well-behaved worker.
});
