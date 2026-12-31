// Opens the public website in Chrome or Chromium, for browser.test.mjs and scripts/screenshots.mjs.
import assert from 'node:assert/strict';
import { execFileSync, spawn } from 'node:child_process';
import { createServer } from 'node:http';
import { mkdtempSync, readFileSync, rmSync } from 'node:fs';
import { homedir, tmpdir } from 'node:os';
import { extname, join } from 'node:path';

const SITE = new URL('../../dist/pages/', import.meta.url).pathname;
const TYPES = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml',
    '.png': 'image/png', '.webmanifest': 'application/manifest+json',
    '.json': 'application/json', '.md': 'text/markdown', '.txt': 'text/plain' };
export const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

function findBrowser() {
    if (process.env.CHROME) return process.env.CHROME;
    for (const name of ['google-chrome', 'chromium', 'chromium-browser']) {
        try {
            return execFileSync('which', [name], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] }).trim();
        } catch { /* Try the next one */ }
    }
    throw new Error('Chrome or Chromium was not found. Set CHROME to its path.');
}

// Serves the site in a subfolder, like GitHub Pages. server.publish(version) pretends that a new
// version was published, by changing the service worker and the version number.
// With api, a function that answers (method, path, body), it acts as the self-hosted web application instead.
export function serve(api) {
    let published = null;
    const server = createServer(async (request, response) => {
        const path = new URL(request.url, 'http://localhost').pathname;
        const file = path === '/Rhythmo/' ? 'index.html' : path.replace(/^\/Rhythmo\//, '');
        if (api && file.startsWith('api/')) {
            let sent = '';
            for await (const part of request) sent += part;
            const [status, answer] = api(request.method, file.slice(4), sent && JSON.parse(sent));
            response.writeHead(status, { 'Content-Type': 'application/json' }).end(answer && JSON.stringify(answer));
            return;
        }
        try {
            let body = readFileSync(join(SITE, file));
            if (api && file === 'index.html') body = String(body).replace(/.*(local-store|"lock)\.js.*\n/g, '');
            if (published && file === 'service-worker.js') body = `${body}\n// ${published}`.replace(/(PREFIX \+ ')[^']+/, `$1${published}`);
            if (published && file === 'about/version.json') body = JSON.stringify({ version: published });
            response.writeHead(200, { 'Content-Type': TYPES[extname(file)] }).end(body);
        } catch {
            response.writeHead(404).end();
        }
    });
    server.publish = (version) => { published = version; };
    return new Promise((resolve) => server.listen(0, '127.0.0.1', () => resolve(server)));
}

// t.after() receives the function that closes the browser. Tests pass their context.
export async function openPage(t) {
    const browser = findBrowser();
    // The snap version of Chromium can only write to its folder
    const parent = browser.startsWith('/snap/') ? join(homedir(), 'snap/chromium/common') : tmpdir();
    const profile = mkdtempSync(join(parent, 'rhythmo-test-'));
    const child = spawn(browser, ['--headless=new', '--remote-debugging-port=0', `--user-data-dir=${profile}`,
        '--no-first-run', '--no-sandbox', 'about:blank'], { stdio: ['ignore', 'ignore', 'pipe'] });
    const exited = new Promise((resolve) => child.on('exit', resolve));
    let closeBrowser = async () => child.kill();
    t.after(async () => {
        // Ask the browser to close, so that its helper processes stop writing to the profile too
        await Promise.race([closeBrowser(), sleep(3000)]);
        const timer = setTimeout(() => child.kill('SIGKILL'), 5000);
        await exited;
        clearTimeout(timer);
        for (let i = 0; i < 20; i++) {
            try {
                rmSync(profile, { recursive: true, force: true });
                return;
            } catch {
                await sleep(250);
            }
        }
        console.warn(`Could not delete the temporary folder ${profile}`);
    });

    const port = await new Promise((resolve, reject) => {
        let log = '';
        child.stderr.on('data', (data) => {
            log += data;
            const match = log.match(/DevTools listening on ws:\/\/[^:]+:(\d+)/);
            if (match) resolve(match[1]);
        });
        child.on('exit', () => reject(new Error(`The browser stopped: ${log}`)));
    });
    const targets = await (await fetch(`http://127.0.0.1:${port}/json`)).json();
    const socket = new WebSocket(targets.find((target) => target.type === 'page').webSocketDebuggerUrl);
    await new Promise((resolve) => { socket.onopen = resolve; });

    const waiting = new Map();
    const errors = [];
    let last = 0;
    const send = (method, params = {}) => new Promise((resolve, reject) => {
        waiting.set(++last, { resolve, reject });
        socket.send(JSON.stringify({ id: last, method, params }));
    });
    closeBrowser = () => send('Browser.close').catch(() => child.kill());
    socket.onmessage = ({ data }) => {
        const { id, result, error, method, params } = JSON.parse(data);
        if (id) (error ? waiting.get(id).reject(new Error(error.message)) : waiting.get(id).resolve(result));
        if (method === 'Page.javascriptDialogOpening') send('Page.handleJavaScriptDialog', { accept: true });
        if (method === 'Runtime.exceptionThrown') errors.push(params.exceptionDetails.exception?.description);
    };
    const run = async (expression) => {
        const { result, exceptionDetails } = await send('Runtime.evaluate',
            { expression, awaitPromise: true, returnByValue: true });
        assert.equal(exceptionDetails, undefined, exceptionDetails?.exception?.description);
        return result.value;
    };
    const until = async (expression, what) => {
        for (let i = 0; i < 100; i++) {
            if (await run(expression).catch(() => false)) return;
            await sleep(50);
        }
        assert.fail(`Timed out waiting for: ${what}. The page shows: ${await run('document.body.innerText')}`);
    };
    for (const domain of ['Page', 'Runtime', 'Network']) await send(`${domain}.enable`);
    await send('Emulation.setDeviceMetricsOverride', { width: 412, height: 780, deviceScaleFactor: 2, mobile: true });
    return { send, run, until, errors };
}
