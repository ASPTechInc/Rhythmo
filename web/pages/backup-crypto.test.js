// Run with: node --test web/pages/*.test.js
const { test } = require('node:test');
const assert = require('node:assert/strict');
const { readFileSync } = require('node:fs');
const { join } = require('node:path');

require('../src/main/resources/static/backup-crypto.js');
const { encrypt, decrypt, isEncrypted } = globalThis.backupCrypto;
const backup = { app: 'rhythmo', version: 1, habits: [{ name: 'Café' }] };

test('a backup opens only with its password', async () => {
    const file = await encrypt(backup, 'caf\u00e9 password');
    assert.ok(isEncrypted(file) && !isEncrypted(backup) && !isEncrypted(null));
    assert.ok(!JSON.stringify(file).includes('Caf'));
    assert.deepEqual(await decrypt(file, 'cafe\u0301 password'), backup, 'é typed in another way');
    await assert.rejects(decrypt(file, 'other password'), /password is wrong/);

    const again = await encrypt(backup, 'caf\u00e9 password');
    assert.notEqual(again.encryption.salt, file.encryption.salt);
    assert.notEqual(again.data, file.data);
});

test('damaged and unknown files are refused', async () => {
    const file = await encrypt(backup, 'password');
    const changed = (file.data[0] === 'A' ? 'B' : 'A') + file.data.slice(1);
    await assert.rejects(decrypt({ ...file, data: changed }, 'password'), /damaged/);
    for (const change of [{ cipher: 'none' }, { kdf: 'none' }, { iterations: 1e12 }, { iterations: 0 }]) {
        await assert.rejects(decrypt({ ...file, encryption: { ...file.encryption, ...change } }, 'password'), /does not know/);
    }
});

// cli/model/encryption_test.go opens the same two files
test('files from the website and the CLI can be opened', async () => {
    for (const name of ['website', 'cli']) {
        const file = JSON.parse(readFileSync(join(__dirname, `../../cli/model/testdata/${name}-backup.json`), 'utf8'));
        const { habits } = await decrypt(file, 'example password');
        assert.equal(habits[0].name, 'Café', name);
    }
});
