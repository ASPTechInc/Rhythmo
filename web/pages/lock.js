// Used only on the public website. The lock keeps the saved habits encrypted with a password:
// local-store.js does the work and this file adds the settings and the page that asks for it.
// The key is only in memory, so locking is the same as reloading the page.
(function () {
    const { lock } = window.localStore;
    if (!window.backupCrypto.available()) return;
    const IDLE = 15 * 60 * 1000;
    const main = document.querySelector('main');
    const addButton = document.getElementById('add');

    // Rhythmo can be open in several tabs. When one locks or changes the password, all of them reload.
    const tabs = new BroadcastChannel('rhythmo.lock');
    tabs.onmessage = () => location.reload();
    const lockNow = () => {
        tabs.postMessage('reload');
        location.reload();
    };

    // --- Settings
    const section = document.createElement('section');
    section.innerHTML = `
        <h3>Lock</h3>
        <p></p>
        <div class="actions">
            <button id="turn-on-lock" type="button">Set a password</button>
            <button id="lock-now" type="button">Lock now</button>
            <button id="turn-off-lock" type="button">Turn off</button>
        </div>`;
    document.getElementById('appearance').after(section);
    const [turnOn, now, turnOff] = section.querySelectorAll('button');

    function show() {
        const on = lock.isOn();
        const locked = on && !lock.isOpen();
        section.querySelector('p').textContent = on
            ? 'Your habits are encrypted. Rhythmo locks when you close or reload it or after 15 minutes without use.'
            : 'Encrypt the habits saved in this browser and ask for a password to open them.';
        turnOn.hidden = on;
        now.hidden = turnOff.hidden = !on || locked;
        unlockForm.hidden = !locked;
        addButton.disabled = locked;
        for (const id of ['export', 'import']) document.getElementById(id).disabled = locked;
    }

    turnOn.addEventListener('click', () => askPassword({
        title: 'Lock your habits',
        help: 'If you forget this password, your habits cannot be recovered. Export a backup first.',
        submit: 'Turn on',
        choosing: true,
    }, async (password) => {
        await lock.turnOn(password);
        tabs.postMessage('reload');
        show();
    }));
    turnOff.addEventListener('click', () => askPassword({
        title: 'Turn off the lock',
        help: 'Your habits will be saved in this browser without encryption.',
        submit: 'Turn off',
    }, async (password) => {
        await lock.turnOff(password);
        tabs.postMessage('reload');
        show();
    }));
    now.addEventListener('click', lockNow);

    // --- The page while it is locked
    const unlockForm = document.createElement('form');
    unlockForm.id = 'unlock';
    unlockForm.hidden = true;
    unlockForm.innerHTML = `
        <label>Password <input name="password" type="password" autocomplete="current-password" required></label>
        <p id="unlock-error" role="alert" hidden></p>
        <div class="actions">
            <button id="erase" type="button" class="danger">Forgot the password</button>
            <button class="primary" type="submit">Unlock</button>
        </div>`;
    main.append(unlockForm);
    const unlockError = unlockForm.querySelector('#unlock-error');
    const submit = unlockForm.querySelector('[type=submit]');

    unlockForm.addEventListener('submit', async (event) => {
        event.preventDefault();
        submit.disabled = true;
        unlockError.hidden = true;
        try {
            await lock.open(unlockForm.elements.password.value);
            unlockForm.reset();
            show();
            await load();
        } catch (error) {
            unlockError.textContent = error.message;
            unlockError.hidden = false;
        }
        submit.disabled = false;
    });
    unlockForm.querySelector('#erase').addEventListener('click', () => {
        if (!confirm('Nobody can recover the password. Delete the habits saved in this browser and start again? '
            + 'You can then import a backup.')) return;
        lock.erase();
        lockNow();
    });

    // --- Lock after a while without use. The time is also checked when the page is shown again,
    // because timers stop while a phone or computer sleeps.
    let lastUse = Date.now();
    const lockIfIdle = () => {
        if (lock.isOpen() && Date.now() - lastUse > IDLE) lockNow();
    };
    for (const name of ['pointerdown', 'keydown']) {
        document.addEventListener(name, () => {
            lockIfIdle();
            lastUse = Date.now();
        }, true);
    }
    document.addEventListener('visibilitychange', lockIfIdle);
    setInterval(lockIfIdle, 30 * 1000);

    show();
})();
