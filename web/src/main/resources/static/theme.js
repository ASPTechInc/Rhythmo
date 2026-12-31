// Applies the chosen theme before the page is drawn. Without a choice, it follows the device.
(function () {
    const KEY = 'rhythmo.theme';
    const root = document.documentElement;

    function read() {
        try {
            const theme = localStorage.getItem(KEY);
            return theme === 'light' || theme === 'dark' ? theme : 'system';
        } catch {
            return 'system'; // The browser is blocking storage
        }
    }

    function apply(theme) {
        if (theme === 'system') delete root.dataset.theme;
        else root.dataset.theme = theme;
    }

    window.theme = {
        read,
        set(theme) {
            apply(theme);
            try {
                localStorage.setItem(KEY, theme);
            } catch { /* The theme still applies until the page is closed */ }
        },
    };
    apply(read());
})();
