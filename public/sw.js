// Offline reading: pages you've opened, and the assets they need, are kept so
// they open again without a connection. Saving words offline is handled by
// resources/js/lib/api.ts, which queues changes until you're back online.

const PAGES = 'openlingq-pages-v1';
const ASSETS = 'openlingq-assets-v1';
const OFFLINE_PATHS = ['/dashboard', '/lessons', '/vocabulary', '/review'];

self.addEventListener('install', () => self.skipWaiting());

self.addEventListener('activate', (event) => {
    event.waitUntil(
        caches
            .keys()
            .then((keys) =>
                Promise.all(keys.filter((key) => ![PAGES, ASSETS].includes(key)).map((key) => caches.delete(key))),
            )
            .then(() => self.clients.claim()),
    );
});

// Inertia asks for the same URL as HTML on a full load and as JSON on a
// visit; cache them under different keys so one never answers for the other.
function pageKey(request) {
    const url = new URL(request.url);
    if (request.headers.get('X-Inertia')) {
        url.searchParams.set('__inertia', '1');
    }

    return url.toString();
}

function isReadable(url) {
    return OFFLINE_PATHS.some((path) => url.pathname === path || url.pathname.startsWith(path + '/'));
}

self.addEventListener('fetch', (event) => {
    const { request } = event;
    const url = new URL(request.url);
    if (request.method !== 'GET' || url.origin !== self.location.origin) {
        return;
    }

    if (url.pathname.startsWith('/build/')) {
        event.respondWith(
            caches.open(ASSETS).then(async (cache) => {
                const hit = await cache.match(request);
                if (hit) {
                    return hit;
                }
                const response = await fetch(request);
                if (response.ok) {
                    cache.put(request, response.clone());
                }

                return response;
            }),
        );
        return;
    }

    if (!isReadable(url) || request.headers.get('X-Inertia-Partial-Data')) {
        return;
    }

    event.respondWith(
        (async () => {
            const cache = await caches.open(PAGES);
            const key = pageKey(request);
            try {
                const response = await fetch(request);
                if (response.ok && !response.redirected) {
                    cache.put(key, response.clone());
                }

                return response;
            } catch (error) {
                const hit = await cache.match(key);
                if (hit) {
                    return hit;
                }
                throw error;
            }
        })(),
    );
});

self.addEventListener('message', (event) => {
    if (event.data === 'sign-out') {
        event.waitUntil(caches.delete(PAGES));
    }
});
