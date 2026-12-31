// The settings window: theme, backup and information about Rhythmo.
(function () {
    const settings = document.getElementById('settings');
    const reader = document.getElementById('reader');
    const content = document.getElementById('reader-content');

    document.getElementById('open-settings').addEventListener('click', () => settings.showModal());
    document.getElementById('close-settings').addEventListener('click', () => settings.close());
    document.getElementById('close-reader').addEventListener('click', () => reader.close());

    const theme = document.getElementById('theme');
    theme.value = window.theme.read();
    theme.addEventListener('change', () => window.theme.set(theme.value));

    // The documents are part of the application, so they also open without a connection
    async function read(title, file, show) {
        document.getElementById('reader-title').textContent = title;
        content.replaceChildren('Loading…');
        reader.showModal();
        try {
            const response = await fetch(`about/${file}`);
            if (!response.ok) throw new Error();
            content.replaceChildren(...show(await response.text()));
        } catch {
            content.replaceChildren('This page could not be loaded.');
        }
        reader.scrollTop = 0;
    }

    const { parse, versions, render } = window.markdown;
    const withoutTitle = (blocks) => blocks.filter((block) => block.type !== 'heading' || block.level > 1);
    document.getElementById('whats-new').addEventListener('click', () =>
        read("What's new", 'CHANGELOG.md', (text) => render(versions(parse(text)))));
    document.getElementById('privacy').addEventListener('click', () =>
        read('Privacy policy', 'PRIVACY_POLICY.md', (text) => render(withoutTitle(parse(text)))));
    document.getElementById('licence').addEventListener('click', () =>
        read('Licence', 'LICENSE.txt', (text) => text.trim().split(/\n\s*\n/)
            .map((part) => Object.assign(document.createElement('p'), { textContent: part }))));

    fetch('about/version.json').then((response) => response.json())
        .then(({ version }) => { document.getElementById('version').textContent = `Version ${version}`; })
        .catch(() => {});
})();
