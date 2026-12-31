// Reads the simple Markdown used in CHANGELOG.md and PRIVACY_POLICY.md, so that the application can show
// them itself: headings, paragraphs, lists, code blocks, **bold**, `code` and links.
(function (root) {
    // Splits a line into { type: 'text' | 'strong' | 'code', text }
    function inline(text) {
        const parts = [];
        const plain = text.replace(/\[([^\]]+)\]\(([^)]+)\)/g, (match, label, url) =>
            (/^https?:/.test(url) && label !== url ? `${label} (${url})` : label));
        for (const piece of plain.split(/(\*\*[^*]+\*\*|`[^`]+`)/)) {
            if (/^\*\*[^*]+\*\*$/.test(piece)) parts.push({ type: 'strong', text: piece.slice(2, -2) });
            else if (/^`[^`]+`$/.test(piece)) parts.push({ type: 'code', text: piece.slice(1, -1) });
            else if (piece) parts.push({ type: 'text', text: piece });
        }
        return parts;
    }

    // Splits a document into { type: 'heading', level, text }, { type: 'paragraph', text },
    // { type: 'list', items } and { type: 'code', text }
    function parse(source) {
        const blocks = [];
        let open = null; // The paragraph or list that the next line can continue
        let code = null;
        for (const line of source.replace(/\r/g, '').split('\n')) {
            if (line.startsWith('```')) {
                if (code) blocks.push({ type: 'code', text: code.join('\n') });
                code = code ? null : [];
                open = null;
                continue;
            }
            if (code) {
                code.push(line);
                continue;
            }
            const heading = line.match(/^(#{1,6}) (.+)$/);
            const item = line.match(/^[-*] (.+)$/);
            if (!line.trim() || line === '---') {
                open = null;
            } else if (heading) {
                blocks.push({ type: 'heading', level: heading[1].length, text: heading[2].replace(/\[([^\]]+)\]\([^)]+\)/g, '$1') });
                open = null;
            } else if (item) {
                if (open?.type !== 'list') blocks.push(open = { type: 'list', items: [] });
                open.items.push(item[1]);
            } else if (open?.type === 'list') {
                open.items[open.items.length - 1] += ` ${line.trim()}`;
            } else if (open) {
                open.text += ` ${line.trim()}`;
            } else {
                blocks.push(open = { type: 'paragraph', text: line.trim() });
            }
        }
        return blocks;
    }

    // The part of a changelog that lists the versions, without the title and introduction
    function versions(blocks) {
        const first = blocks.findIndex((block) => block.type === 'heading' && /^v?\d+\.\d+/.test(block.text));
        return first === -1 ? blocks : blocks.slice(first);
    }

    // Turns blocks into elements. Text is never treated as HTML.
    function render(blocks) {
        const fill = (node, text) => {
            for (const part of inline(text)) {
                if (part.type === 'text') node.append(part.text);
                else node.append(Object.assign(document.createElement(part.type), { textContent: part.text }));
            }
            return node;
        };
        return blocks.map((block) => {
            if (block.type === 'heading') return fill(document.createElement(block.level <= 2 ? 'h3' : 'h4'), block.text);
            if (block.type === 'paragraph') return fill(document.createElement('p'), block.text);
            if (block.type === 'code') return Object.assign(document.createElement('pre'), { textContent: block.text });
            const list = document.createElement('ul');
            list.className = 'plain';
            list.append(...block.items.map((item) => fill(document.createElement('li'), item)));
            return list;
        });
    }

    root.markdown = { inline, parse, versions, render };
})(globalThis);
