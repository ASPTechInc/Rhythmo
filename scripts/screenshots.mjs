// Takes the README's screenshots. Run ./scripts/screenshots.sh, which prepares everything it needs.
import { execFileSync } from 'node:child_process';
import { mkdirSync, rmSync, writeFileSync } from 'node:fs';
import { openPage, serve } from '../web/pages/browser.mjs';

const FOLDER = process.env.CLI_FOLDER;
const IMAGES = new URL('../assets/screenshots/', import.meta.url).pathname;
const THEMES = ['dark', 'light'];

const date = (daysAgo) => {
    const day = new Date();
    day.setDate(day.getDate() - daysAgo);
    return [day.getFullYear(), day.getMonth() + 1, day.getDate()].map((part) => String(part).padStart(2, '0')).join('-');
};
const HABITS = [
    { name: 'Drink water', description: 'Eight glasses', category: 'Health', priority: 'High', frequency: 'daily', streak: 12, lastDone: date(0) },
    { name: 'Read a book', description: 'One chapter before bed', category: 'Learning', priority: 'Medium', frequency: 'daily', streak: 4, lastDone: date(1) },
    { name: 'Go for a run', category: 'Fitness', priority: 'Medium', frequency: 'weekly', streak: 6, lastDone: date(0) },
    { name: 'Review my budget', category: 'Finance', priority: 'Low', frequency: 'monthly', streak: 3, lastDone: date(0) },
].map((habit) => ({ startDate: date(120), ...habit }));
const BACKUP = JSON.stringify({ app: 'rhythmo', version: 1, habits: HABITS });

const cleanUp = [];
const { send, run, until } = await openPage({ after: (action) => cleanUp.push(action) });
const server = await serve();

async function save(name, theme, clip) {
    const { data } = await send('Page.captureScreenshot', { format: 'png', ...(clip && { clip, captureBeyondViewport: true }) });
    mkdirSync(`${IMAGES}${theme}-theme`, { recursive: true });
    writeFileSync(`${IMAGES}${theme}-theme/${name}-${theme}.png`, Buffer.from(data, 'base64'));
}
const useTheme = (theme) => send('Emulation.setEmulatedMedia', { features: [{ name: 'prefers-color-scheme', value: theme }] });

// --- Website, at the size of a phone
async function website() {
    const address = `http://127.0.0.1:${server.address().port}/Rhythmo/`;
    const shows = (text) => `document.querySelector('#habits').innerText.includes(${JSON.stringify(text)})`;
    const open = async () => {
        await send('Page.navigate', { url: address });
        await until(`document.readyState === 'complete' && Boolean(window.localStore)`, 'the page to load');
    };
    await open();

    for (const theme of THEMES) {
        await useTheme(theme);
        await run(`localStorage.clear(); localStore.request('POST', '/import', ${BACKUP}).then(() => true)`);
        await open();
        await until(shows('Drink water'), 'habits');
        await save('web-home', theme);

        await run(`document.querySelector('[aria-label="Mark as done: Read a book"]').click()`);
        await until(shows('Streak: 5 days'), 'the streak');
        await save('web-done', theme);

        await run(`document.getElementById('add').click(); form.elements.name.value = 'Meditate';
            form.elements.description.value = 'Ten minutes'; form.elements.category.value = 'Wellness'`);
        await save('web-add', theme);
        await run(`editor.close(); document.querySelector('[aria-label="Edit: Read a book"]').click()`);
        await save('web-edit', theme);

        await run(`editor.close(); document.getElementById('open-settings').click()`);
        await until(`document.getElementById('version').textContent`, 'the version');
        await save('web-settings', theme);
        await run(`document.getElementById('whats-new').click()`);
        await until(`document.querySelector('#reader-content li')`, 'the changelog');
        await save('web-whats-new', theme);
        await run(`document.getElementById('close-reader').click(); document.getElementById('export').click();
            passwordForm.elements.password.value = passwordForm.elements.repeated.value = 'example password'`);
        await save('web-password', theme);
        await run('passwordForm.requestSubmit()');
        await until(`!document.getElementById('backup-message').hidden`, 'the export message');
        await run(`document.getElementById('backup-message').scrollIntoView({ block: 'center' })`);
        await save('web-backup', theme);
        await run(`document.getElementById('close-settings').click()`);
    }

    // Pretend that a new version was published
    await run('navigator.serviceWorker.ready.then(() => true)');
    await open();
    server.publish('2.0.0');
    await run(`document.getElementById('check-updates').click()`);
    await until(`!document.getElementById('update-notice').hidden`, 'the update notice');
    for (const theme of THEMES) {
        await useTheme(theme);
        await save('web-update', theme);
    }
    await run(`document.querySelector('#update-notice button').click()`);
    await until(`document.getElementById('version').textContent === 'Version 2.0.0'`, 'the new version');

    // The lock, with a password that is only used here
    await run(`document.getElementById('turn-on-lock').click();
        passwordForm.elements.password.value = passwordForm.elements.repeated.value = 'example password';
        passwordForm.requestSubmit()`);
    await until('!passwordDialog.open', 'the lock');
    await open();
    await until(`!document.getElementById('unlock').hidden`, 'the locked page');
    for (const theme of THEMES) {
        await useTheme(theme);
        await save('web-lock', theme);
    }
    await run(`localStorage.clear(); localStore.request('POST', '/import', ${BACKUP}).then(() => true)`);

    // The server is stopped, so the page comes from the copy that the browser saved
    await run('navigator.serviceWorker.ready.then(() => true)');
    server.closeAllConnections();
    await new Promise((resolve) => server.close(resolve));
    for (const theme of THEMES) {
        await useTheme(theme);
        await open();
        await until(shows('Drink water'), 'habits while offline');
        await save('web-offline', theme);
    }
}

// Runs a command. With answers, it runs in a separate terminal, which types them when asked.
function output(command, answers) {
    const typing = answers?.map((answer) => `sleep 1; echo '${answer}'`).join('; ');
    return execFileSync('bash', ['-c', answers ? `(${typing}; sleep 2) | script -qec '${command}' /dev/null` : `${command} 2>&1`],
        { cwd: FOLDER, encoding: 'utf8', env: { ...process.env, XDG_CONFIG_HOME: FOLDER, PATH: `${FOLDER}:${process.env.PATH}` } })
        .replaceAll('\r', '').trimEnd();
}

// --- CLI and REST API: runs each command and draws what it printed
async function terminal(name, commands) {
    const lines = commands.map((item) => {
        const [command, answers] = [item].flat();
        return { command, output: output(command, answers) };
    });
    await send('Page.navigate', { url: 'about:blank' });
    await until(`location.href === 'about:blank' && document.readyState === 'complete'`, 'an empty page');
    for (const theme of THEMES) {
        const [background, text, prompt] = theme === 'dark' ? ['#101716', '#e8efed', '#5eead4'] : ['#ffffff', '#17211f', '#0f766e'];
        await run(`(() => {
            document.body.style.cssText = 'margin:0;background:${background}';
            const box = document.createElement('pre');
            box.style.cssText = 'box-sizing:border-box;width:760px;min-height:260px;margin:0;padding:24px;white-space:pre-wrap;' +
                'overflow-wrap:anywhere;font:16px/1.5 "Ubuntu Mono","DejaVu Sans Mono",monospace;color:${text}';
            for (const { command, output } of ${JSON.stringify(lines)}) {
                const line = document.createElement('div');
                line.style.color = '${prompt}';
                line.textContent = '$ ' + command;
                const result = document.createElement('div');
                result.style.marginBottom = '12px';
                result.textContent = output;
                box.append(line, result);
            }
            document.body.replaceChildren(box);
        })()`);
        const height = await run(`document.querySelector('pre').offsetHeight`);
        await save(name, theme, { x: 0, y: 0, width: 760, height, scale: 1 });
    }
}

async function commands() {
    await send('Emulation.setDeviceMetricsOverride', { width: 760, height: 260, deviceScaleFactor: 2, mobile: false });

    // Replace the sample habits in the temporary database and start numbering from 1
    const cli = (...args) => execFileSync(`${FOLDER}/rhythmo-cli`, args, { cwd: FOLDER, encoding: 'utf8' });
    execFileSync('docker', ['exec', process.env.NAME, 'psql', '-q', '-h', '127.0.0.1', '-U', process.env.DB_USER,
        '-d', process.env.DB_NAME, '-c', 'TRUNCATE habits RESTART IDENTITY']);
    writeFileSync(`${FOLDER}/start.json`, BACKUP);
    cli('import', 'start.json');

    await terminal('help-command', ['rhythmo-cli --help']);
    await terminal('list-command', ['rhythmo-cli list']);
    await terminal('add-command', ['rhythmo-cli add "Meditate" --category wellness --reminder 07:00', 'rhythmo-cli list']);
    await terminal('done-command', ['rhythmo-cli done 2', 'rhythmo-cli list']);
    await terminal('edit-command', ['rhythmo-cli edit 5 --name "Meditate for ten minutes" --priority high', 'rhythmo-cli list']);
    await terminal('export-command', [['rhythmo-cli export habits.json', ['example password', 'example password']], 'cut -c 1-72 habits.json']);
    await terminal('delete-command', ['rhythmo-cli delete 5', 'rhythmo-cli list']);
    await terminal('import-command', [['rhythmo-cli import habits.json', ['example password']], 'rhythmo-cli list']);
    await terminal('sync-command', ['rhythmo-cli sync']);
    await terminal('update-command', ['rhythmo-cli update --auto on', 'rhythmo-cli update --help']);
    await terminal('web-api', [`curl -s ${process.env.API}/api/habits/2 | jq`]);
    await terminal('api-create', [`curl -s -X POST ${process.env.API}/api/habits \\\n    -H "Content-Type: application/json" \\\n    -d '{"name": "Stretch", "frequency": "daily"}' | jq '{id, name, frequency, status, streak}'`,
        `curl -s -X PUT ${process.env.API}/api/habits/7/done | jq '{id, name, lastDone, streak, done}'`]);
}

try {
    rmSync(IMAGES, { recursive: true, force: true }); // Remove old screenshots
    await website();
    await commands();
    console.log('Saved the screenshots in assets/screenshots.');
} finally {
    for (const action of cleanUp) await action();
    server.close();
}
