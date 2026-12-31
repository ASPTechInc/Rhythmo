// Run with: node --test web/pages/*.test.js
const { test, beforeEach } = require('node:test');
const assert = require('node:assert/strict');

let saved = {};
Object.defineProperty(globalThis, 'localStorage', {
    value: { getItem: (key) => saved[key] ?? null, setItem: (key, value) => { saved[key] = value; },
        removeItem: (key) => { delete saved[key]; } },
});
require('../src/main/resources/static/backup-crypto.js');
require('./local-store.js');
const { request, lock, streakAfter, currentStreak } = globalThis.localStore;

beforeEach(() => lock.erase());

// StreaksTest.java and cli/model/streak_test.go check the same cases
test('streaks follow the frequency', () => {
    for (const [frequency, lastDone, date, after, current] of [
        ['daily', '2026-12-29', '2026-12-29', 4, 4],
        ['daily', '2026-12-29', '2026-12-30', 5, 4],
        ['daily', '2026-12-28', '2026-12-30', 1, 0],
        ['weekly', '2026-12-21', '2026-12-27', 4, 4],
        ['weekly', '2026-12-27', '2026-12-28', 5, 4],
        ['weekly', '2026-12-20', '2026-12-28', 1, 0],
        ['monthly', '2026-12-01', '2027-01-31', 5, 4],
        ['monthly', '2026-11-30', '2027-01-01', 1, 0],
    ]) {
        assert.equal(streakAfter(frequency, 4, lastDone, date), after, `${frequency} ${lastDone} ${date}`);
        assert.equal(currentStreak(frequency, 4, lastDone, date), current, `${frequency} ${lastDone} ${date}`);
    }
});

test('a habit can be added, completed, edited and deleted', async () => {
    const { id } = await request('POST', '', { name: ' Read ', frequency: 'weekly' });
    const done = await request('PUT', `/${id}/done`);
    assert.equal(done.streak, 1);
    assert.equal(done.done, true);

    await request('PUT', `/${id}`, { name: 'Read more' });
    const [habit] = await request('GET', '');
    assert.equal(habit.name, 'Read more');
    assert.equal(habit.frequency, 'weekly');

    await request('DELETE', `/${id}`);
    assert.deepEqual(await request('GET', ''), []);
});

test('a missed day ends a streak and an earlier date is refused', async () => {
    const day = (offset) => {
        const date = new Date();
        date.setDate(date.getDate() + offset);
        return [date.getFullYear(), date.getMonth() + 1, date.getDate()].map((part) => String(part).padStart(2, '0')).join('-');
    };
    await request('POST', '/import', { version: 1, habits: [{ name: 'Read', streak: 5, lastDone: day(-3) }] });
    const [habit] = await request('GET', '');
    assert.deepEqual([habit.streak, habit.done], [0, false]);
    assert.equal((await request('PUT', `/1/done?date=${day(-1)}`)).streak, 1);
    assert.equal((await request('PUT', `/1/done?date=${day(0)}`)).streak, 2);
    await assert.rejects(request('PUT', `/1/done?date=${day(-2)}`), /already marked as done/);
});

test('invalid changes are refused and not saved', async () => {
    await assert.rejects(request('POST', '', { name: ' ' }), /name is required/);
    await assert.rejects(request('POST', '', { name: 'A', frequency: 'hourly' }), /frequency/);
    await assert.rejects(request('DELETE', '/9'), /no longer exists/);
    assert.deepEqual(await request('GET', ''), []);
});

test('a backup can be imported without replacing habits', async () => {
    await request('POST', '', { name: 'Read' });
    const { lastDone } = await request('PUT', '/1/done');
    const backup = { version: 1, habits: [
        { id: 1, name: 'READ', streak: 9 },
        { id: 1, name: 'Run', streak: 5, lastDone, status: 'paused', reminder: '09:00:00', description: null },
    ] };
    assert.deepEqual(await request('POST', '/import', backup), { imported: 1, skipped: 1 });
    assert.deepEqual(await request('POST', '/import', backup), { imported: 0, skipped: 2 });

    const [read, run] = await request('GET', '');
    assert.equal(read.streak, 1);
    assert.deepEqual([run.id, run.streak, run.status, run.reminder], [2, 5, 'paused', '09:00:00']);
});

test('an invalid backup changes nothing', async () => {
    for (const backup of [null, [], {}, { version: 2, habits: [] }, { version: 1 }, { version: 1, habits: [null] },
        { version: 1, habits: [{ name: 'Good' }, { name: 'Bad', frequency: 'hourly' }] },
        { version: 1, habits: [{ name: 'Bad', lastDone: '2999-01-01' }] },
        { version: 1, habits: [{ name: 'Bad', lastDone: 'soon' }] }]) {
        await assert.rejects(request('POST', '/import', backup), Error, JSON.stringify(backup));
    }
    assert.deepEqual(await request('GET', ''), []);
});

test('blocked or full storage is reported', async (t) => {
    t.mock.method(globalThis.localStorage, 'setItem', () => { throw new Error('QuotaExceeded'); });
    await assert.rejects(request('POST', '', { name: 'Read' }), /could not save/);
    t.mock.method(globalThis.localStorage, 'getItem', () => { throw new Error('SecurityError'); });
    await assert.rejects(request('GET', ''), /blocking storage/);
});

test('the lock encrypts habits and a wrong password changes nothing', async (t) => {
    const text = () => saved['rhythmo.habits'];
    await request('POST', '', { name: 'Read' });
    const before = text();

    const full = t.mock.method(globalThis.localStorage, 'setItem', () => { throw new Error('QuotaExceeded'); });
    await assert.rejects(lock.turnOn('my password'), /could not save/);
    full.mock.restore();
    assert.deepEqual([text(), lock.isOn(), lock.isOpen()], [before, false, false], 'nothing is lost when storage is full');

    await lock.turnOn('my password');
    assert.ok(lock.isOn() && lock.isOpen() && !text().includes('Read'));
    await assert.rejects(lock.turnOff('wrong password'), /password is wrong/);
    assert.equal((await request('GET', ''))[0].name, 'Read');

    await lock.turnOff('my password');
    assert.equal(text(), before);
});

test('habits cannot be read or changed while locked', async () => {
    await request('POST', '', { name: 'Read' });
    await lock.turnOn('my password');
    const locked = saved['rhythmo.habits'];
    lock.erase(); // Forgets the key, as closing the page does
    saved['rhythmo.habits'] = locked;

    for (const [method, path, body] of [['GET', ''], ['POST', '', { name: 'Run' }], ['DELETE', '/1'],
        ['POST', '/import', { version: 1, habits: [{ name: 'Run' }] }]]) {
        await assert.rejects(request(method, path, body), /is locked/);
    }
    await assert.rejects(lock.open('wrong password'), /password is wrong/);
    assert.equal(lock.isOpen(), false);
    assert.equal(saved['rhythmo.habits'], locked);
    await lock.open('my password');
    assert.equal((await request('GET', ''))[0].name, 'Read');
});

test('changes made at the same moment are all kept', async () => {
    await lock.turnOn('my password');
    await Promise.all(['Read', 'Run', 'Swim'].map((name) => request('POST', '', { name })));
    assert.deepEqual((await request('GET', '')).map(({ id, name }) => `${id} ${name}`), ['1 Read', '2 Run', '3 Swim']);
});
