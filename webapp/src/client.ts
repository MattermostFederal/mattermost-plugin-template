import manifest from 'manifest';

type HelloBody = {
    message?: string;
    error?: string;
};

export async function fetchHello(): Promise<string> {
    const response = await fetch(`/plugins/${manifest.id}/api/v1/hello`, {
        method: 'GET',
        credentials: 'same-origin',
        headers: {'X-Requested-With': 'XMLHttpRequest'},
    });
    const body: HelloBody = await response.json().catch(() => ({}));
    if (!response.ok || !body.message) {
        throw new Error(body.error || `The server answered with status ${response.status}.`);
    }
    return body.message;
}
