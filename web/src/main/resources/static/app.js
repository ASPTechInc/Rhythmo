// Shows and changes habits through the REST API or in the browser's own storage on the
// public website, where local-store.js is loaded first.
const list = document.getElementById('habits');
const message = document.getElementById('message');
const editor = document.getElementById('editor');
const form = document.getElementById('form');
const formError = document.getElementById('form-error');
const UNITS = { daily: 'day', weekly: 'week', monthly: 'month' };
let editingId = null; // null while a new habit is being added

// Sends a request and returns the answer. Errors have a message that can be shown as it is.
async function request(method, path = '', body) {
    if (window.localStore) return window.localStore.request(method, path, body);
    let response;
    try {
        response = await fetch('api/habits' + path, {
            method,
            headers: body ? { 'Content-Type': 'application/json' } : {},
            body: body && JSON.stringify(body),
        });
    } catch {
        throw new Error('Could not reach Rhythmo. Check that the server is running.');
    }
    if (!response.ok) {
        const problem = await response.json().catch(() => ({}));
        throw new Error(problem.detail || 'Something went wrong. Please try again.');
    }
    return response.status === 204 ? null : response.json();
}

function showMessage(text) {
    message.textContent = text;
    message.hidden = !text;
}

// Uses textContent, so that a habit's name is never treated as HTML
function element(tag, text, className) {
    const node = document.createElement(tag);
    node.textContent = text;
    if (className) node.className = className;
    return node;
}

// A button on a habit's card. Its label names the habit, for people who use a screen reader.
function button(text, habit, action, className) {
    const node = element('button', text, className);
    node.type = 'button';
    node.setAttribute('aria-label', `${text}: ${habit.name}`);
    node.addEventListener('click', async () => {
        node.disabled = true; // So that a double click does not run it twice
        try {
            await action();
        } catch (error) {
            showMessage(error.message);
        }
        node.disabled = false;
    });
    return node;
}

// Builds the card for one habit
function card(habit) {
    const item = document.createElement('li');
    const unit = UNITS[habit.frequency.toLowerCase()] || 'day';
    item.append(element('h2', habit.name));
    if (habit.description) item.append(element('p', habit.description));
    item.append(element('p', [habit.category, habit.frequency, habit.priority && `${habit.priority} priority`]
        .filter(Boolean).join(' · ')));
    item.append(element('p', `Streak: ${habit.streak} ${unit}${habit.streak === 1 ? '' : 's'}`, 'streak'));

    const done = button(habit.done ? 'Done ✓' : 'Mark as done', habit, async () => {
        await request('PUT', `/${habit.id}/done?date=${today()}`);
        await load();
    }, 'primary');
    done.disabled = habit.done;

    const actions = element('div', '', 'actions');
    actions.append(
        done,
        button('Edit', habit, async () => openEditor(habit)),
        button('Delete', habit, async () => {
            if (!confirm(`Delete "${habit.name}"? This cannot be undone.`)) return;
            await request('DELETE', `/${habit.id}`);
            await load();
        }, 'danger'),
    );
    item.append(actions);
    return item;
}

// The date where the user is, which can differ from the server's
function today() {
    const now = new Date();
    return [now.getFullYear(), now.getMonth() + 1, now.getDate()]
        .map((part) => String(part).padStart(2, '0')).join('-');
}

// Gets every habit again and redraws the list
async function load() {
    try {
        const habits = await request('GET');
        list.replaceChildren(...habits.map(card));
        showMessage(habits.length ? '' : 'No habits yet. Choose "Add habit" to create your first one.');
    } catch (error) {
        showMessage(error.message);
    }
}

// Opens the form, filled in with a habit's details when one is given
function openEditor(habit) {
    editingId = habit ? habit.id : null;
    form.reset();
    formError.hidden = true;
    document.getElementById('editor-title').textContent = habit ? 'Edit habit' : 'Add habit';
    if (habit) {
        for (const field of ['name', 'description', 'category', 'frequency', 'priority']) {
            if (habit[field]) form.elements[field].value = habit[field];
        }
    }
    editor.showModal();
}

document.getElementById('add').addEventListener('click', () => openEditor());
document.getElementById('cancel').addEventListener('click', () => editor.close());
form.addEventListener('submit', async (event) => {
    event.preventDefault();
    try {
        await request(editingId ? 'PUT' : 'POST', editingId ? `/${editingId}` : '',
            Object.fromEntries(new FormData(form)));
        editor.close();
        await load();
    } catch (error) {
        formError.textContent = error.message;
        formError.hidden = false;
    }
});

// Backup: docs/md/backup-format.md describes the file
const backupMessage = document.getElementById('backup-message');
const importFile = document.getElementById('import-file');
const passwordDialog = document.getElementById('password-dialog');
const passwordForm = document.getElementById('password-form');
const passwordError = document.getElementById('password-error');
const MIN_PASSWORD = 8;
let usePassword = null; // What to do with the password once it is given

const count = (number) => `${number} habit${number === 1 ? '' : 's'}`;

function showBackupMessage(text) {
    backupMessage.textContent = text;
    backupMessage.hidden = false;
}

// Opens the password form. It has a second field when choosing a new password and a button to do
// without one when 'optional' is its text. The website's lock uses this form too.
function askPassword({ title, help, submit, choosing = false, optional = '' }, action) {
    const { password, repeated } = passwordForm.elements;
    const possible = backupCrypto.available();
    usePassword = action;
    document.getElementById('password-title').textContent = title;
    document.getElementById('password-help').textContent = possible ? help
        : 'Your browser only allows encryption over HTTPS or on the computer that runs Rhythmo.';
    password.autocomplete = choosing ? 'new-password' : 'off';
    password.disabled = !possible;
    password.parentElement.hidden = !possible;
    repeated.disabled = !possible || !choosing;
    repeated.parentElement.hidden = repeated.disabled;
    const without = document.getElementById('without-password');
    without.textContent = optional;
    without.hidden = !optional;
    const use = document.getElementById('use-password');
    use.textContent = submit;
    use.hidden = !possible;
    passwordError.hidden = true;
    passwordDialog.showModal();
}

// Uses the password. The form stays open after an error, so that the password can be corrected.
async function runWithPassword(password) {
    const buttons = passwordForm.querySelectorAll('button');
    passwordError.hidden = true;
    buttons.forEach((item) => { item.disabled = true; });
    try {
        await usePassword(password);
        passwordDialog.close();
    } catch (error) {
        passwordError.textContent = error.message;
        passwordError.hidden = false;
    }
    buttons.forEach((item) => { item.disabled = false; });
}

passwordForm.addEventListener('submit', (event) => {
    event.preventDefault();
    const { password, repeated } = passwordForm.elements;
    let problem = '';
    if (!repeated.disabled) {
        if ([...password.value].length < MIN_PASSWORD) problem = `The password needs at least ${MIN_PASSWORD} characters.`;
        else if (password.value !== repeated.value) problem = 'The passwords are not the same.';
    }
    passwordError.textContent = problem;
    passwordError.hidden = !problem;
    if (!problem) runWithPassword(password.value);
});
document.getElementById('without-password').addEventListener('click', () => runWithPassword(''));
document.getElementById('cancel-password').addEventListener('click', () => passwordDialog.close());
passwordDialog.addEventListener('close', () => passwordForm.reset()); // Does not leave the password on the page

async function exportHabits(password) {
    const habits = await request('GET');
    let file = { app: 'rhythmo', version: 1, exportedAt: new Date().toISOString(), habits };
    if (password) file = await backupCrypto.encrypt(file, password);
    const link = document.createElement('a');
    link.href = URL.createObjectURL(new Blob([JSON.stringify(file, null, 2)], { type: 'application/json' }));
    link.download = `rhythmo-${today()}.json`;
    link.click();
    // The browser needs the address until the download has started
    setTimeout(() => URL.revokeObjectURL(link.href), 10000);
    showBackupMessage(`Exported ${count(habits.length)}${password ? '' : ' without encryption'}.`);
}

async function importHabits(content) {
    const { imported, skipped } = await request('POST', '/import', content);
    await load();
    showBackupMessage(`Imported ${count(imported)}.` + (skipped ? ` Skipped ${count(skipped)} you already have.` : ''));
}

document.getElementById('export').addEventListener('click', () => askPassword({
    title: 'Protect your backup',
    help: `Choose a password of at least ${MIN_PASSWORD} characters. Without it, nobody can open the backup, so keep it safe.`,
    submit: 'Export',
    choosing: true,
    optional: 'Export without a password',
}, exportHabits));
document.getElementById('import').addEventListener('click', () => importFile.click());
importFile.addEventListener('change', async () => {
    const [file] = importFile.files;
    try {
        const content = await file.text().then(JSON.parse)
            .catch(() => { throw new Error('This is not a Rhythmo backup file.'); });
        if (backupCrypto.isEncrypted(content)) {
            askPassword({
                title: 'Open your backup',
                help: 'This backup is encrypted. Enter the password you chose when you exported it.',
                submit: 'Import',
            }, async (password) => importHabits(await backupCrypto.decrypt(content, password)));
        } else {
            await importHabits(content);
        }
    } catch (error) {
        showBackupMessage(error.message);
    }
    importFile.value = ''; // So that the same file can be chosen again
});

load();
