/**
 * JSON requests for the reader and reviews, which save as you go without an
 * Inertia visit. Saves made while offline wait in localStorage and are sent
 * once the connection is back, so reading works on a plane. Each account has
 * its own queue, so one person's changes are never sent as another's.
 */

const QUEUE_PREFIX = 'openlingq:pending';

interface Pending {
    user: number;
    method: string;
    url: string;
    body?: unknown;
}

let user: number | null = null;

/** Tells the queue who is signed in. The app layout calls it on every page. */
export function setQueueUser(id: number | null) {
    user = id;
}

function queueKey(id: number) {
    return `${QUEUE_PREFIX}:${id}`;
}

/** Drops the changes still waiting to be sent, as signing out does. */
export function clearQueue() {
    localStorage.removeItem(QUEUE_PREFIX);
    if (user !== null) {
        localStorage.removeItem(queueKey(user));
    }
}

export class ApiError extends Error {
    constructor(
        public status: number,
        public body: unknown,
    ) {
        super(`Request failed with status ${status}`);
    }
}

function xsrfToken(): string {
    const match = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/);

    return match ? decodeURIComponent(match[1]) : '';
}

async function send<T>(method: string, url: string, body?: unknown): Promise<T> {
    const response = await fetch(url, {
        method,
        credentials: 'same-origin',
        headers: {
            Accept: 'application/json',
            'Content-Type': 'application/json',
            'X-Requested-With': 'XMLHttpRequest',
            'X-XSRF-TOKEN': xsrfToken(),
        },
        body: body === undefined ? undefined : JSON.stringify(body),
    });

    if (!response.ok) {
        throw new ApiError(response.status, await response.json().catch(() => null));
    }
    if (response.status === 204) {
        return undefined as T;
    }

    return (await response.json()) as T;
}

export function getJSON<T>(url: string): Promise<T> {
    return send<T>('GET', url);
}

/** Sends a request that needs the server's answer now, such as checking an exercise: it is never queued. */
export function postJSON<T>(url: string, body?: unknown): Promise<T> {
    return send<T>('POST', url, body);
}

/**
 * Sends a change, or queues it when the browser is offline. Resolves with the
 * server's answer, or null when the change was queued.
 */
export async function save<T>(method: 'POST' | 'DELETE', url: string, body?: unknown): Promise<T | null> {
    if (!navigator.onLine) {
        enqueue(method, url, body);
        return null;
    }

    try {
        return await send<T>(method, url, body);
    } catch (error) {
        if (error instanceof TypeError) {
            enqueue(method, url, body);
            return null;
        }
        throw error;
    }
}

function enqueue(method: string, url: string, body?: unknown) {
    if (user === null) {
        return;
    }
    const queue = readQueue(user);
    queue.push({ user, method, url, body });
    localStorage.setItem(queueKey(user), JSON.stringify(queue));
}

function readQueue(id: number): Pending[] {
    try {
        const queue = JSON.parse(localStorage.getItem(queueKey(id)) ?? '[]') as Pending[];

        return queue.filter((pending) => pending.user === id);
    } catch {
        return [];
    }
}

let flushing = false;

/** Sends the changes made while offline, in order. */
export async function flushQueue(): Promise<void> {
    const id = user;
    if (flushing || !navigator.onLine || id === null) {
        return;
    }
    flushing = true;
    // Changes queued before queues had owners can't be sent safely.
    localStorage.removeItem(QUEUE_PREFIX);

    try {
        let queue = readQueue(id);
        while (queue.length > 0 && user === id) {
            const [next, ...rest] = queue;
            try {
                await send(next.method, next.url, next.body);
            } catch (error) {
                if (error instanceof TypeError) {
                    return;
                }
                // The server refused it (say, the word was deleted); drop it.
            }
            queue = rest;
            localStorage.setItem(queueKey(id), JSON.stringify(queue));
        }
    } finally {
        flushing = false;
    }
}
