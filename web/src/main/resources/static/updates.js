// Updates. Building with NO_UPDATES=1 leaves this file out, for application stores and Linux distributions
// that install updates themselves. Nothing here runs automatically until the user turns it on.
(function () {
    const KEY = 'rhythmo.updates';
    const DAY = 24 * 60 * 60 * 1000;
    const isWebsite = Boolean(window.localStore);

    const section = document.createElement('section');
    section.innerHTML = `
        <h3>Updates</h3>
        <label class="switch"><input id="auto-update" type="checkbox" role="switch"> <span></span></label>
        <p></p>
        <div class="actions"><button id="check-updates" type="button">Check for updates</button></div>
        <p id="update-message" role="status" hidden></p>`;
    const toggle = section.querySelector('input');
    const message = section.querySelector('#update-message');
    section.querySelector('span').textContent = isWebsite ? 'Update automatically' : 'Check for updates automatically';
    section.querySelector('label + p').textContent = isWebsite
        ? 'New versions are installed when they are found. Your habits are kept.'
        : 'Once a day, your server asks GitHub for the newest version number. You choose when to install it.';
    document.getElementById('appearance').after(section);

    // A notice on the main page, so that an update is not hidden in the settings
    const notice = document.createElement('div');
    notice.id = 'update-notice';
    notice.setAttribute('role', 'status');
    notice.hidden = true;
    document.querySelector('main').prepend(notice);

    const say = (text) => { message.textContent = text; message.hidden = !text; };
    const read = () => {
        try { return JSON.parse(localStorage.getItem(KEY)) || {}; } catch { return {}; }
    };
    const save = (changes) => {
        try { localStorage.setItem(KEY, JSON.stringify({ ...read(), ...changes })); } catch { /* Blocked */ }
    };
    const announce = (...parts) => { notice.replaceChildren(...parts); notice.hidden = false; };

    // --- Website: the browser keeps a saved copy and a new one waits until it may replace it
    function website() {
        const workers = navigator.serviceWorker;
        if (!workers) return { check: async () => say('Your browser always loads the newest version.'), start() {} };
        const hadCopy = Boolean(workers.controller);
        const install = (registration) => registration.waiting?.postMessage('update');

        function found(registration) {
            if (!registration.waiting || !workers.controller) return;
            if (toggle.checked) {
                install(registration);
                return;
            }
            const button = Object.assign(document.createElement('button'), { type: 'button', textContent: 'Update' });
            button.addEventListener('click', () => install(registration));
            announce('A new version of Rhythmo is ready. ', button);
            say('A new version is ready.');
        }

        // Shows the new version, but not while a form is open, because typed text would be lost
        workers.addEventListener('controllerchange', () => {
            if (!hadCopy) return;
            const editor = document.getElementById('editor');
            if (editor.open) editor.addEventListener('close', () => location.reload(), { once: true });
            else location.reload();
        });

        const waitFor = (worker) => new Promise((resolve) => {
            const done = () => { if (['installed', 'activated', 'redundant'].includes(worker.state)) resolve(); };
            worker.addEventListener('statechange', done);
            done();
        });

        return {
            async check() {
                const registration = await workers.ready;
                await registration.update();
                if (registration.installing) await waitFor(registration.installing);
                if (registration.waiting) found(registration);
                else say('You have the newest version.');
            },
            async start() {
                const registration = await workers.ready;
                found(registration);
                registration.addEventListener('updatefound', async () => {
                    await waitFor(registration.installing);
                    found(registration);
                });
            },
        };
    }

    // --- Self-hosted: only reports a new version, because there is no sign-in to protect installing it
    function server() {
        return {
            async check() {
                const response = await fetch('api/updates');
                if (!response.ok) throw new Error();
                const { latest, available } = await response.json();
                save({ checked: Date.now() });
                if (!available) {
                    say('You have the newest version.');
                    return;
                }
                say(`Version ${latest} is available. To get it, open Source code below and choose Releases.`);
                announce(`Rhythmo ${latest} is available. See Settings > About > Source code.`);
            },
            start() {},
        };
    }

    const updates = isWebsite ? website() : server();
    const check = async (quiet) => {
        if (!quiet) say('Checking…');
        try {
            await updates.check();
        } catch {
            if (!quiet) say('Could not check for updates. Try again later.');
        }
    };

    toggle.checked = read().auto === true;
    toggle.addEventListener('change', () => {
        save({ auto: toggle.checked });
        if (toggle.checked) check(false);
    });
    section.querySelector('button').addEventListener('click', () => check(false));

    updates.start();
    const automatic = () => {
        if (toggle.checked && (isWebsite || Date.now() - (read().checked || 0) > DAY)) check(true);
    };
    automatic();
    setInterval(automatic, 60 * 60 * 1000); // For pages that stay open
})();
