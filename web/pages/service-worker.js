// Used only on the public website. Saves a copy of the page, so that it opens without a connection.
// build-pages.sh fills in the version and the files. A new version waits until updates.js allows it
// to take over or until every Rhythmo tab is closed. Habits are not stored here.
const PREFIX = 'rhythmo-';
const CACHE = PREFIX + '__VERSION__';
const FILES = __FILES__;

self.addEventListener('install', (event) => {
    // 'reload' skips the browser's own cache, which may hold the old version
    event.waitUntil(caches.open(CACHE)
        .then((cache) => cache.addAll(FILES.map((file) => new Request(file, { cache: 'reload' })))));
});

self.addEventListener('message', (event) => {
    if (event.data === 'update') self.skipWaiting();
});

self.addEventListener('activate', (event) => {
    event.waitUntil(caches.keys()
        .then((names) => Promise.all(names.filter((name) => name.startsWith(PREFIX) && name !== CACHE)
            .map((name) => caches.delete(name))))
        .then(() => self.clients.claim()));
});

self.addEventListener('fetch', (event) => {
    const { request } = event;
    if (request.method !== 'GET' || new URL(request.url).origin !== self.location.origin) return;
    // The saved copy comes first, so all files belong to the same version
    event.respondWith(caches.open(CACHE)
        .then((cache) => cache.match(request, { ignoreSearch: true }))
        .then((saved) => saved || fetch(request)));
});
