// Run with: node --test web/pages/*.test.js
const { test } = require('node:test');
const assert = require('node:assert/strict');
const { readFileSync } = require('node:fs');
const { join } = require('node:path');

require('../src/main/resources/static/markdown.js');
const { inline, parse, versions } = globalThis.markdown;
const read = (name) => readFileSync(join(__dirname, '../..', name), 'utf8');

test('Markdown is split into blocks', () => {
    assert.deepEqual(parse('# Title\r\nOne\ntwo\n\n- a\n  b\n- c\n\n---\n```bash\n# not a title\n\n- x\n```\nEnd'), [
        { type: 'heading', level: 1, text: 'Title' },
        { type: 'paragraph', text: 'One two' },
        { type: 'list', items: ['a b', 'c'] },
        { type: 'code', text: '# not a title\n\n- x' },
        { type: 'paragraph', text: 'End' },
    ]);
});

test('bold, code and links are understood', () => {
    assert.deepEqual(inline('**A** `b` [c](https://d.example) [e](F.md) <i>'), [
        { type: 'strong', text: 'A' }, { type: 'text', text: ' ' }, { type: 'code', text: 'b' },
        { type: 'text', text: ' c (https://d.example) e <i>' },
    ]);
});

test('the changelog starts with a version that has changes', () => {
    const [version, ...rest] = versions(parse(read('CHANGELOG.md')));
    assert.match(version.text, /^v\d+\.\d+\.\d+ \(\d{4}-\d\d-\d\d\)$/);
    assert.ok(rest.some((block) => block.type === 'list' && block.items.length > 0));
});
