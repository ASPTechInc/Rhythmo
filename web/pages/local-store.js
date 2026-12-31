// Used only on the public website (GitHub Pages), which has no server or database. It answers the
// requests that app.js makes in the same way as the REST API, but keeps habits in this browser.
(function (root) {
    const KEY = 'rhythmo.habits';
    const FREQUENCIES = ['daily', 'weekly', 'monthly'];
    const FIELDS = ['name', 'description', 'category', 'frequency', 'priority', 'status', 'reminder', 'startDate', 'endDate'];
    const BACKUP_VERSION = 1;

    // Streak rules: the same as Streaks.java and cli/model/streak.go, so change all three.
    // Dates are YYYY-MM-DD text.
    function period(frequency, date) {
        const [year, month, day] = date.split('-').map(Number);
        if (frequency === 'monthly') return year * 12 + month;
        const days = Date.UTC(year, month - 1, day) / 86400000;
        return frequency === 'weekly' ? Math.floor((days + 3) / 7) : days; // 1970-01-01 was a Thursday
    }

    function streakAfter(frequency, streak, lastDone, date) {
        if (!lastDone) return 1;
        const gap = period(frequency, date) - period(frequency, lastDone);
        if (gap === 0) return Math.max(streak, 1);
        return gap === 1 ? streak + 1 : 1;
    }

    function currentStreak(frequency, streak, lastDone, today) {
        return lastDone && period(frequency, today) - period(frequency, lastDone) <= 1 ? streak : 0;
    }

    function isDone(frequency, lastDone, today) {
        return Boolean(lastDone) && period(frequency, lastDone) >= period(frequency, today);
    }

    function today() {
        const now = new Date();
        return [now.getFullYear(), now.getMonth() + 1, now.getDate()]
            .map((part) => String(part).padStart(2, '0')).join('-');
    }

    // What the browser holds: a list of habits or an encrypted file when the lock is on
    function stored() {
        let text;
        try {
            text = root.localStorage.getItem(KEY);
        } catch {
            throw new Error('Your browser is blocking storage for this site, so habits cannot be saved.');
        }
        return text ? JSON.parse(text) : [];
    }

    let key = null; // Set while the lock is on and open. It is never saved.
    const isLocked = (content) => root.backupCrypto?.isEncrypted(content) ?? false;

    async function read() {
        const content = stored();
        if (!isLocked(content)) return content;
        if (!key) throw new Error('Rhythmo is locked.');
        return root.backupCrypto.unseal(key, content);
    }

    async function write(habits) {
        const content = key ? await root.backupCrypto.seal(key, habits) : habits;
        try {
            root.localStorage.setItem(KEY, JSON.stringify(content));
        } catch {
            throw new Error('Your browser could not save the change. Its storage may be full or blocked.');
        }
    }

    // Copies the fields that were sent, then checks the result. Fields left out stay the same.
    function apply(habit, body) {
        for (const field of FIELDS) {
            if (body[field] !== undefined && body[field] !== null) habit[field] = String(body[field]).trim();
        }
        if (!habit.name || habit.name.length > 100) {
            throw new Error('The name is required and can have up to 100 characters.');
        }
        if (!FREQUENCIES.includes(habit.frequency)) {
            throw new Error('The frequency must be daily, weekly or monthly.');
        }
    }

    // What the page shows: the streak as of today and whether the habit is done
    function view(habit) {
        return {
            ...habit,
            streak: currentStreak(habit.frequency, habit.streak, habit.lastDone, today()),
            done: isDone(habit.frequency, habit.lastDone, today()),
        };
    }

    // Makes a habit with the next free ID, without saving it
    function create(habits, body) {
        const id = habits.reduce((highest, habit) => Math.max(highest, habit.id), 0) + 1;
        const habit = { id, frequency: 'daily', status: 'active', startDate: today(), streak: 0, lastDone: null };
        apply(habit, body);
        return habit;
    }

    // Adds every new habit in a backup or none of them if one is not valid
    async function importBackup(habits, backup) {
        if (backup?.version !== BACKUP_VERSION || !Array.isArray(backup.habits)) {
            throw new Error('This is not a Rhythmo backup file or it is from a newer version.');
        }
        const names = new Set(habits.map((habit) => habit.name.toLowerCase()));
        const result = [...habits];
        backup.habits.forEach((body, index) => {
            const name = String(body?.name ?? '').trim().toLowerCase();
            if (names.has(name)) return;
            try {
                const habit = create(result, body ?? {});
                if (body.lastDone != null) {
                    if (!/^\d{4}-\d{2}-\d{2}$/.test(body.lastDone) || Number.isNaN(Date.parse(body.lastDone))
                            || body.lastDone > today()) {
                        throw new Error('The last completion must be a date that is not in the future.');
                    }
                    habit.lastDone = body.lastDone;
                    habit.streak = Number.isInteger(body.streak) && body.streak > 0 ? body.streak : 0;
                }
                result.push(habit);
                names.add(name);
            } catch (error) {
                throw new Error(`Habit ${index + 1}: ${error.message}`);
            }
        });
        await write(result);
        const imported = result.length - habits.length;
        return { imported, skipped: backup.habits.length - imported };
    }

    // Takes the same method, path and body as the REST API, e.g. ('PUT', '/3/done')
    async function answer(method, path, body) {
        const habits = await read();
        if (method === 'GET') return habits.map(view);

        if (method === 'POST') {
            if (path === '/import') return importBackup(habits, body);
            const habit = create(habits, body);
            await write([...habits, habit]);
            return view(habit);
        }

        const url = new URL(path, 'http://local'); // Only used to split the path; nothing is sent
        const [, id, action] = url.pathname.split('/');
        const habit = habits.find((item) => item.id === Number(id));
        if (!habit) throw new Error('This habit no longer exists. Reload the page.');

        if (method === 'DELETE') {
            await write(habits.filter((item) => item !== habit));
            return null;
        }
        if (action === 'done') {
            const date = url.searchParams.get('date') || today();
            if (habit.lastDone && date < habit.lastDone) {
                throw new Error(`This habit was already marked as done on ${habit.lastDone}.`);
            }
            habit.streak = streakAfter(habit.frequency, habit.streak, habit.lastDone, date);
            habit.lastDone = date;
        } else {
            apply(habit, body);
        }
        await write(habits);
        return view(habit);
    }

    // Encryption takes a moment, so a second change could start from the old habits and undo the first.
    // One at a time prevents that, in all tabs where the browser supports it.
    let last = Promise.resolve();
    function oneAtATime(action) {
        if (root.navigator?.locks) return root.navigator.locks.request(KEY, action);
        const result = last.then(action);
        last = result.catch(() => {});
        return result;
    }

    const lock = {
        isOn: () => isLocked(stored()),
        isOpen: () => key !== null,
        turnOn: (password) => oneAtATime(async () => {
            const habits = await read();
            const previous = key;
            key = await root.backupCrypto.newKey(password);
            try {
                await write(habits);
            } catch (error) {
                key = previous; // The habits are still saved as they were
                throw error;
            }
        }),
        async open(password) {
            const content = stored();
            const candidate = await root.backupCrypto.keyFor(content, password);
            await root.backupCrypto.unseal(candidate, content); // Fails if the password is wrong
            key = candidate;
        },
        turnOff: (password) => oneAtATime(async () => {
            const content = stored();
            const habits = await root.backupCrypto.unseal(await root.backupCrypto.keyFor(content, password), content);
            const previous = key;
            key = null;
            try {
                await write(habits);
            } catch (error) {
                key = previous;
                throw error;
            }
        }),
        erase() {
            key = null;
            root.localStorage.removeItem(KEY);
        },
    };

    const request = (method, path, body) => oneAtATime(() => answer(method, path, body));
    root.localStore = { request, lock, streakAfter, currentStreak };

    if (root.document) {
        const footer = document.createElement('footer');
        footer.textContent = 'Your habits are saved only in this browser. Clearing its site data deletes them, '
            + 'so export a backup from the settings now and then.';
        document.querySelector('main').after(footer);

        // Keeps a copy of the page, so that it opens without an internet connection
        if (root.navigator.serviceWorker) root.navigator.serviceWorker
            .register('service-worker.js', { updateViaCache: 'none' }).catch(() => {});
    }
})(globalThis);
