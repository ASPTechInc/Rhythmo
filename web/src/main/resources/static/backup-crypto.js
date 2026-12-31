// Encrypts backups and the website's saved habits when it has a lock. This happens in the browser,
// so the password is never sent to a server.
// cli/model/encryption.go reads and writes the same files and docs/md/backup-format.md describes
// them, so change all three.
(function (root) {
    const CIPHER = 'AES-256-GCM';
    const KDF = 'PBKDF2-SHA256';
    const ITERATIONS = 600000; // Makes guessing passwords slow
    const MAX_ITERATIONS = 10000000; // So that a file cannot keep the browser busy for hours

    const toBase64 = (bytes) => btoa(Array.from(bytes, (byte) => String.fromCharCode(byte)).join(''));
    const fromBase64 = (text) => Uint8Array.from(atob(text), (character) => character.charCodeAt(0));

    // Turns a password into a key. The salt gives every file a separate key, even with the same password.
    async function deriveKey(password, salt, iterations) {
        // The same letter can be typed in two ways, e.g. é as one character or as e and an accent
        const bytes = new TextEncoder().encode(password.normalize('NFC'));
        const material = await crypto.subtle.importKey('raw', bytes, 'PBKDF2', false, ['deriveKey']);
        return crypto.subtle.deriveKey({ name: 'PBKDF2', hash: 'SHA-256', salt, iterations }, material,
            { name: 'AES-GCM', length: 256 }, false, ['encrypt', 'decrypt']);
    }

    // A key for new files. It holds everything that has to be written next to the data.
    async function newKey(password) {
        const salt = crypto.getRandomValues(new Uint8Array(16));
        return { key: await deriveKey(password, salt, ITERATIONS), salt: toBase64(salt), iterations: ITERATIONS };
    }

    // Encrypts a value. The iv must never repeat for the same key, so each time gets a new one.
    async function seal({ key, salt, iterations }, value) {
        const iv = crypto.getRandomValues(new Uint8Array(12));
        const data = await crypto.subtle.encrypt({ name: 'AES-GCM', iv }, key, new TextEncoder().encode(JSON.stringify(value)));
        return {
            app: 'rhythmo',
            version: 1,
            encryption: { cipher: CIPHER, kdf: KDF, iterations, salt, iv: toBase64(iv) },
            data: toBase64(new Uint8Array(data)),
        };
    }

    // Makes the key of an existing file from its password. unseal() finds out whether it is right.
    async function keyFor(file, password) {
        const { cipher, kdf, iterations, salt } = file.encryption;
        if (file.version !== 1 || cipher !== CIPHER || kdf !== KDF
                || !Number.isInteger(iterations) || iterations < 1 || iterations > MAX_ITERATIONS) {
            throw new Error('This file is encrypted in a way that this version of Rhythmo does not know.');
        }
        return { key: await deriveKey(password, fromBase64(salt), iterations), salt, iterations };
    }

    async function unseal({ key }, file) {
        try {
            const iv = fromBase64(file.encryption.iv);
            const data = await crypto.subtle.decrypt({ name: 'AES-GCM', iv }, key, fromBase64(file.data));
            return JSON.parse(new TextDecoder().decode(data));
        } catch {
            // AES-GCM also notices changes to the file, but cannot tell them from a wrong password
            throw new Error('The password is wrong or the file is damaged.');
        }
    }

    root.backupCrypto = {
        newKey,
        seal,
        keyFor,
        unseal,
        encrypt: async (backup, password) => seal(await newKey(password), backup),
        decrypt: async (file, password) => unseal(await keyFor(file, password), file),
        isEncrypted: (file) => Boolean(file?.encryption),
        // Browsers only allow encryption over HTTPS and on localhost
        available: () => Boolean(root.crypto?.subtle),
    };
})(globalThis);
