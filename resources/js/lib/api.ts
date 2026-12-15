/**
 * JSON requests for the reader and reviews, which save as you go without an
 * Inertia visit. Saves made while offline wait in localStorage and are sent
 * once the connection is back, so reading works on a plane.
 */

const QUEUE_KEY = 'openlingq:pending';

interface Pending {
    method: string;
    url: string;
    body?: unknown;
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

/**
 * Sends a change, or queues it when the browser is offline. Resolves with the
 * server's answer, or null when the change was queued.
 */
export async function save<T>(method: 'POST' | 'DELETE', url: string, body?: unknown): Promise<T | null> {
    if (!navigator.onLine) {
        enqueue({ method, url, body });
        return null;
    }

    try {
        return await send<T>(method, url, body);
    } catch (error) {
        if (error instanceof TypeError) {
            enqueue({ method, url, body });
            return null;
        }
        throw error;
    }
}

function enqueue(pending: Pending) {
    const queue = readQueue();
    queue.push(pending);
    localStorage.setItem(QUEUE_KEY, JSON.stringify(queue));
}

function readQueue(): Pending[] {
    try {
        return JSON.parse(localStorage.getItem(QUEUE_KEY) ?? '[]') as Pending[];
    } catch {
        return [];
    }
}

export function pendingCount(): number {
    return readQueue().length;
}

let flushing = false;

/** Sends the changes made while offline, in order. */
export async function flushQueue(): Promise<void> {
    if (flushing || !navigator.onLine) {
        return;
    }
    flushing = true;

    try {
        let queue = readQueue();
        while (queue.length > 0) {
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
            localStorage.setItem(QUEUE_KEY, JSON.stringify(queue));
        }
    } finally {
        flushing = false;
    }
}
