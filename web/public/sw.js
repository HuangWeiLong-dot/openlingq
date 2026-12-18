// Offline reading: pages you've opened, and the assets they need, are kept so
// they open again without a connection. Saving words offline is handled by
// resources/js/lib/api.ts, which queues changes until you're back online.

const PAGES = 'openlingq-pages-v1';
const ASSETS = 'openlingq-assets-v1';
// Phonon's downloaded speech models (lib/speech.ts), which the package keeps itself.
const SPEECH = 'phonon-tts-v1';
const OFFLINE_PATHS = ['/dashboard', '/lessons', '/courses', '/vocabulary', '/review'];
const PAGE_DATA = /(<script data-page="app" type="application\/json">)([\s\S]*?)(<\/script>)/;

// The page that installs the worker loaded its scripts before the worker
// could see them, so fetch every built asset up front.
self.addEventListener('install', (event) => {
    event.waitUntil(
        (async () => {
            try {
                const manifest = await (await fetch('/build/manifest.json', { cache: 'no-cache' })).json();
                const files = new Set(Object.values(manifest).map((entry) => '/build/' + entry.file));
                for (const entry of Object.values(manifest)) {
                    for (const file of [...(entry.css ?? []), ...(entry.assets ?? [])]) {
                        files.add('/build/' + file);
                    }
                }
                await (await caches.open(ASSETS)).addAll([...files]);
            } catch {
                // Assets are still cached as they're used.
            }
            await self.skipWaiting();
        })(),
    );
});

self.addEventListener('activate', (event) => {
    event.waitUntil(
        caches
            .keys()
            .then((keys) =>
                Promise.all(
                    keys.filter((key) => ![PAGES, ASSETS, SPEECH].includes(key)).map((key) => caches.delete(key)),
                ),
            )
            .then(() => self.clients.claim()),
    );
});

// Inertia asks for the same URL as HTML on a full load and as JSON on a
// visit; cache them under different keys so one never answers for the other.
function pageKey(url, inertia) {
    const key = new URL(url);
    if (inertia) {
        key.searchParams.set('__inertia', '1');
    }

    return key.toString();
}

// Lesson audio streams in range requests, whose partial (206) responses the
// Cache API refuses, so it goes straight to the network.
function isAudio(url) {
    return /^\/lessons\/[^/]+\/audio$/.test(url.pathname);
}

function isReadable(url) {
    return OFFLINE_PATHS.some((path) => url.pathname === path || url.pathname.startsWith(path + '/'));
}

// A page opened only one way still opens offline the other way: its HTML holds
// the page's JSON, and its JSON fits into any page's HTML.
async function cachedPage(cache, url, inertia) {
    const hit = await cache.match(pageKey(url, inertia));
    if (hit) {
        return hit;
    }

    if (inertia) {
        const html = await cache.match(pageKey(url, false));
        const data = html && (await html.text()).match(PAGE_DATA)?.[2];

        return data
            ? new Response(data, {
                  headers: { 'Content-Type': 'application/json', 'X-Inertia': 'true', Vary: 'X-Inertia' },
              })
            : undefined;
    }

    const json = await cache.match(pageKey(url, true));
    if (!json) {
        return undefined;
    }
    const data = (await json.text()).replace(/</g, '\\u003c');
    for (const request of await cache.keys()) {
        if (new URL(request.url).searchParams.has('__inertia')) {
            continue;
        }
        const shell = await (await cache.match(request)).text();
        if (PAGE_DATA.test(shell)) {
            return new Response(
                shell.replace(PAGE_DATA, (_, open, _old, close) => open + data + close),
                { headers: { 'Content-Type': 'text/html; charset=utf-8' } },
            );
        }
    }

    return undefined;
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
                if (response.status === 200) {
                    cache.put(request, response.clone());
                }

                return response;
            }),
        );
        return;
    }

    if (
        !isReadable(url) ||
        isAudio(url) ||
        request.headers.has('Range') ||
        request.headers.get('X-Inertia-Partial-Data')
    ) {
        return;
    }

    event.respondWith(
        (async () => {
            const cache = await caches.open(PAGES);
            const inertia = !!request.headers.get('X-Inertia');
            let response;
            try {
                response = await fetch(request);
            } catch (error) {
                const hit = await cachedPage(cache, url, inertia);
                if (hit) {
                    return hit;
                }
                throw error;
            }

            if (response.status === 200 && !response.redirected) {
                cache.put(pageKey(url, inertia), response.clone());
            } else if (response.status >= 500) {
                // The server is down behind a proxy; the copy we have beats an error page.
                return (await cachedPage(cache, url, inertia)) ?? response;
            }

            return response;
        })(),
    );
});

self.addEventListener('message', (event) => {
    if (event.data === 'sign-out') {
        event.waitUntil(caches.delete(PAGES));
    }
});
