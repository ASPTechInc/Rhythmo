// Tests the public website in Chrome or Chromium, including without a connection.
// Run with: ./scripts/build-pages.sh && node --test web/pages/browser.test.mjs
// Set CHROME to the browser's path if it is not found.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { openPage, serve, sleep } from './browser.mjs';

const shows = (text) => `document.querySelector('#habits').innerText.includes(${JSON.stringify(text)})`;
const press = (label) => `document.querySelector('[aria-label=${JSON.stringify(label)}]').click()`;
const fill = (fields) => `for (const [name, value] of Object.entries(${JSON.stringify(fields)})) form.elements[name].value = value`;

test('the website works in a browser', { timeout: 60000 }, async (t) => {
    const server = await serve();
    t.after(() => { server.closeAllConnections(); server.close(); });
    const address = `http://127.0.0.1:${server.address().port}/Rhythmo/`;
    const { send, run, until, errors } = await openPage(t);
    const open = async () => {
        await send('Page.navigate', { url: address });
        await until(`document.readyState === 'complete' && Boolean(window.localStore)`, 'the page to load');
    };
    const add = async (fields) => {
        await run(`document.getElementById('add').click(); ${fill(fields)}; form.requestSubmit()`);
        await until(shows(fields.name), `${fields.name} to be added`);
    };

    await t.test('habits can be added, completed and edited', async () => {
        await open();
        await until(`message.textContent.includes('No habits yet')`, 'the empty message');
        await add({ name: '<b>Read</b>', category: 'Learning', frequency: 'weekly' });
        await add({ name: 'Drink water' });

        await run(press('Mark as done: Drink water'));
        await until(shows('Streak: 1 day'), 'the streak');
        await run(`${press('Edit: <b>Read</b>')}; ${fill({ name: 'Read a book' })}; form.requestSubmit()`);
        await until(shows('Read a book'), 'the new name');
        await open();
        await until(`${shows('Read a book')} && ${shows('Streak: 1 day')}`, 'habits to be kept after reloading');
    });

    await t.test('a backup can be exported and imported', async () => {
        // Presses Export, then runs an action in the password form and returns the file
        const password = (fields) => `for (const [name, value] of Object.entries(${JSON.stringify(fields)}))
            passwordForm.elements[name].value = value; passwordForm.requestSubmit()`;
        const exported = (action) => run(`new Promise((resolve) => {
            const original = URL.createObjectURL;
            URL.createObjectURL = (blob) => { blob.text().then(resolve); URL.createObjectURL = original; return original(blob); };
            document.getElementById('export').click();
            ${action};
        })`);
        const closed = `!passwordDialog.open && passwordForm.elements.password.value === ''`;

        const plain = await exported(`document.getElementById('without-password').click()`);
        await until(closed, 'the form to close');
        assert.deepEqual(JSON.parse(plain).habits.map((habit) => habit.name), ['Read a book', 'Drink water']);
        assert.match(await run('backupMessage.textContent'), /without encryption/);

        await run(`document.getElementById('export').click(); ${password({ password: 'short', repeated: 'short' })}`);
        await until(`passwordError.textContent.includes('at least 8')`, 'a short password to be refused');
        await run(password({ password: 'long enough', repeated: 'long enoug' }));
        await until(`passwordError.textContent.includes('not the same')`, 'different passwords to be refused');
        await run(`document.getElementById('cancel-password').click()`);

        const backup = await exported(password({ password: 'long enough', repeated: 'long enough' }));
        await until(closed, 'the form to close');
        assert.ok(!backup.includes('Read a book') && JSON.parse(backup).encryption, 'the file is encrypted');

        for (const name of ['Read a book', 'Drink water']) {
            await run(press(`Delete: ${name}`));
            await until(`!${shows(name)}`, `${name} to be deleted`);
        }
        const choose = (text) => run(`(() => {
            const files = new DataTransfer();
            files.items.add(new File([${JSON.stringify(text)}], 'backup.json'));
            document.getElementById('import-file').files = files.files;
            document.getElementById('import-file').dispatchEvent(new Event('change'));
        })()`);
        await choose('not a backup');
        await until(`document.getElementById('backup-message').textContent.includes('not a Rhythmo backup')`, 'an error');
        await choose(backup);
        await until('passwordDialog.open', 'the password form');
        await run(password({ password: 'wrong password' }));
        await until(`passwordError.textContent.includes('password is wrong')`, 'a wrong password to be refused');
        await run(password({ password: 'long enough' }));
        await until(closed, 'the form to close');
        await until(`${shows('Read a book')} && ${shows('Streak: 1 day')}`, 'the habits to come back');
    });

    await t.test('the theme can be chosen and is remembered', async () => {
        const background = 'getComputedStyle(document.body).backgroundColor';
        const device = (value) => send('Emulation.setEmulatedMedia', { features: [{ name: 'prefers-color-scheme', value }] });
        const choose = (theme) => run(`(() => { const select = document.getElementById('theme');
            select.value = '${theme}'; select.dispatchEvent(new Event('change')); })()`);
        const [light, dark] = ['rgb(246, 248, 248)', 'rgb(16, 23, 22)'];

        await device('dark');
        assert.equal(await run(background), dark, 'follows the device at first');
        await choose('light');
        assert.equal(await run(background), light);
        await open();
        assert.equal(await run(background), light, 'remembered after reloading');
        assert.equal(await run(`document.getElementById('theme').value`), 'light');
        await device('light');
        await choose('dark');
        assert.equal(await run(background), dark);
        await choose('system');
        assert.equal(await run(background), light);
    });

    await t.test('the settings show the documents inside the application', async () => {
        await run(`document.getElementById('open-settings').click()`);
        const reader = `document.getElementById('reader-content').innerText`;
        for (const [button, text] of [['whats-new', 'Added'], ['privacy', 'Summary'], ['licence', 'Permission is hereby granted']]) {
            await run(`document.getElementById('${button}').click()`);
            await until(`${reader}.includes(${JSON.stringify(text)})`, button);
            assert.equal(await run(`/\\*\\*|\`|\\]\\(/.test(${reader})`), false, `${button} shows raw Markdown`);
            assert.equal(await run(`document.querySelectorAll('#reader a').length`), 0);
            await run(`document.getElementById('close-reader').click()`);
        }
        assert.match(await run(`document.getElementById('version').textContent`), /^Version ./);
        assert.deepEqual(await run(`[...document.querySelectorAll('a')].map((link) => link.textContent + ' ' + link.href)`), [
            'Source code https://github.com/ASPTechInc/Rhythmo',
            'Report a problem https://github.com/ASPTechInc/Rhythmo/issues/new/choose',
        ]);
        await run(`document.getElementById('close-settings').click()`);
    });

    await t.test('the lock encrypts the saved habits until the password is entered', async () => {
        const saved = `localStorage.getItem('rhythmo.habits')`;
        const enter = (fields) => `for (const [name, value] of Object.entries(${JSON.stringify(fields)}))
            passwordForm.elements[name].value = value; passwordForm.requestSubmit()`;
        const unlock = (password) => run(`(() => { const form = document.getElementById('unlock');
            form.elements.password.value = '${password}'; form.requestSubmit(); })()`);
        const locked = `!document.getElementById('unlock')?.hidden && document.readyState === 'complete'`;

        await run(`document.getElementById('turn-on-lock').click(); ${enter({ password: 'my password', repeated: 'my password' })}`);
        await until('!passwordDialog.open', 'the lock to be on');
        assert.equal(await run(`${saved}.includes('Read a book')`), false, 'the saved habits are encrypted');
        await add({ name: 'Added while unlocked' });

        await open();
        await until(locked, 'the lock after reloading');
        assert.equal(await run(`document.getElementById('habits').children.length`), 0);
        assert.equal(await run(`document.getElementById('add').disabled && document.getElementById('export').disabled`), true);
        await unlock('wrong password');
        await until(`document.getElementById('unlock-error').textContent.includes('password is wrong')`, 'the error');
        await unlock('my password');
        await until(`${shows('Read a book')} && ${shows('Added while unlocked')}`, 'the habits');
        assert.equal(await run(`message.hidden && document.getElementById('unlock').elements.password.value === ''`), true);

        // Sixteen minutes later
        await run(`setTimeout(() => { const now = Date.now; Date.now = () => now() + 16 * 60 * 1000;
            document.dispatchEvent(new Event('visibilitychange')); })`);
        await until(`${locked} && document.getElementById('habits').children.length === 0`, 'the lock after a while');
        await unlock('my password');
        await until(shows('Read a book'), 'the habits');

        await run(press('Delete: Added while unlocked'));
        await run(`document.getElementById('turn-off-lock').click(); ${enter({ password: 'wrong password' })}`);
        await until(`passwordError.textContent.includes('password is wrong')`, 'a wrong password to be refused');
        await run(enter({ password: 'my password' }));
        await until('!passwordDialog.open', 'the lock to be off');
        assert.equal(await run(`${saved}.includes('Read a book') && !${saved}.includes('Added while')`), true);
    });

    await t.test('updates wait for permission or install themselves when that is turned on', async () => {
        const version = (text) => `document.getElementById('version').textContent === 'Version ${text}'`;
        await run('navigator.serviceWorker.ready.then(() => true)');
        await open();
        await run(`document.getElementById('check-updates').click()`);
        await until(`document.getElementById('update-message').textContent.includes('newest version')`, 'no update');

        server.publish('2.0.0');
        await run(`document.getElementById('check-updates').click()`);
        await until(`!document.getElementById('update-notice').hidden`, 'the notice');
        assert.equal(await run(version('2.0.0')), false, 'nothing changes without permission');
        await run(`document.querySelector('#update-notice button').click()`);
        await until(version('2.0.0'), 'version 2.0.0');

        await run(`document.getElementById('auto-update').click()`);
        await until(`document.getElementById('update-message').textContent.includes('newest version')`, 'the first check');
        // Text being typed is not lost: the page waits for the form to close
        await run(`document.getElementById('add').click(); ${fill({ name: 'Unsaved' })}`);
        server.publish('3.0.0');
        await run(`document.getElementById('check-updates').click()`);
        await sleep(1500);
        assert.equal(await run('editor.open && form.elements.name.value'), 'Unsaved');
        await run('editor.close()');
        await until(version('3.0.0'), 'version 3.0.0');
        assert.equal(await run(`document.getElementById('auto-update').checked`), true);
        await until(shows('Read a book'), 'habits to be kept');
    });

    await t.test('nothing is loaded from other websites', async () => {
        const addresses = await run(`performance.getEntriesByType('resource').map((entry) => entry.name)`);
        assert.deepEqual(addresses.filter((item) => !item.startsWith(address) && !item.startsWith('blob:')), []);
        assert.equal(await run('document.cookie'), '');
        // Even if text on the page were ever treated as HTML, the browser would not run it
        await run(`document.body.append(Object.assign(document.createElement('script'), { textContent: 'window.injected = true' }))`);
        assert.equal(await run('window.injected'), undefined);
    });

    await t.test('buttons and fields have names and nothing is cut off on a phone', async () => {
        assert.equal(await run(`[...document.querySelectorAll('button, input, select')].filter((item) =>
            !item.textContent.trim() && !item.labels?.length && !item.ariaLabel).length`), 0);
        assert.equal(await run('document.documentElement.scrollWidth <= innerWidth'), true);
    });

    await t.test('it opens without a connection', async () => {
        await run('navigator.serviceWorker.ready.then(() => true)');
        server.closeAllConnections();
        await new Promise((resolve) => server.close(resolve));
        await open();
        await until(shows('Read a book'), 'habits while offline');
        await add({ name: 'Added offline' });
        await run(press('Delete: Added offline'));
    });

    assert.deepEqual(errors, [], 'JavaScript errors on the page');
});

test('the self-hosted page uses the REST API and only reports updates', { timeout: 60000 }, async (t) => {
    const habits = [];
    let working = true;
    const server = await serve((method, path, body) => {
        if (!working) return [500, { detail: 'The database is not running.' }];
        if (path === 'updates') return [200, { current: '1.0.0', latest: '9.0.0', available: true }];
        if (method === 'GET') return [200, habits];
        if (method === 'POST' && body.name === 'Refused') return [400, { detail: 'This name is refused.' }];
        if (method === 'POST') habits.push({ id: 1, streak: 0, done: false, ...body });
        if (method === 'PUT') Object.assign(habits[0], path.includes('/done') ? { streak: 1, done: true } : body);
        if (method === 'DELETE') habits.pop();
        return method === 'DELETE' ? [204] : [200, habits[0]];
    });
    t.after(() => { server.closeAllConnections(); server.close(); });
    const { send, run, until, errors } = await openPage(t);
    await send('Page.navigate', { url: `http://127.0.0.1:${server.address().port}/Rhythmo/` });
    await until(`document.readyState === 'complete' && message.textContent.includes('No habits yet')`, 'the page to load');

    await run(`document.getElementById('add').click(); ${fill({ name: 'Refused' })}; form.requestSubmit()`);
    await until(`formError.textContent === 'This name is refused.' && editor.open`, 'the reason in the form');
    await run(`${fill({ name: 'Read' })}; form.requestSubmit()`);
    await until(shows('Read'), 'the new habit');
    await run(press('Mark as done: Read'));
    await until(shows('Streak: 1 day'), 'the streak');

    // Nothing is asked or shown until the user wants updates and nothing links away from Rhythmo
    assert.equal(await run(`document.getElementById('update-notice').hidden`), true);
    await run(`document.getElementById('auto-update').click()`);
    await until(`document.getElementById('update-notice').innerText.includes('9.0.0 is available')`, 'the notice');
    assert.equal(await run(`document.querySelectorAll('#update-notice a, #update-notice button').length`), 0);

    await run(press('Delete: Read'));
    await until(`message.textContent.includes('No habits yet')`, 'the habit to be deleted');
    working = false;
    await run('load()');
    await until(`message.textContent === 'The database is not running.'`, 'the reason');
    server.closeAllConnections();
    await new Promise((resolve) => server.close(resolve));
    await run('load()');
    await until(`message.textContent.includes('Could not reach Rhythmo')`, 'the connection error');
    assert.deepEqual(errors, [], 'JavaScript errors on the page');
});
