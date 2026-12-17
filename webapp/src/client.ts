import manifest from 'manifest';

const apiBase = `/plugins/${manifest.id}/api/v1`;

type ErrorBody = {
    error?: string;
};

export function csrfToken(): string {
    if (typeof document === 'undefined') {
        return '';
    }
    const match = document.cookie.match(/(?:^|;\s*)MMCSRF=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : '';
}

export async function apiFetch<T extends object>(method: string, path: string, body?: unknown): Promise<Partial<T>> {
    const headers: Record<string, string> = {
        'X-CSRF-Token': csrfToken(),
        'X-Requested-With': 'XMLHttpRequest',
    };
    if (body !== undefined) {
        headers['Content-Type'] = 'application/json';
    }

    const response = await fetch(apiBase + path, {
        method,
        credentials: 'same-origin',
        headers,
        body: body === undefined ? undefined : JSON.stringify(body),
    });
    const parsed: Partial<T> & ErrorBody = await response.json().catch(() => ({}));
    if (!response.ok) {
        throw new Error(parsed.error || `The server answered with status ${response.status}.`);
    }
    return parsed;
}

export async function fetchHello(): Promise<string> {
    const body = await apiFetch<{message: string}>('GET', '/hello');
    if (!body.message) {
        throw new Error('The server answered without a message.');
    }
    return body.message;
}
