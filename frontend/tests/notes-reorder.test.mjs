import assert from 'node:assert/strict'
import test from 'node:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createServer } from 'vite'

const serverOptions = {
    configFile: false,
    optimizeDeps: { noDiscovery: true },
    server: { middlewareMode: true, hmr: false, ws: false, watch: null },
}

test('reordering persists unique positions for tied, sparse, and already ordered siblings', async () => {
    const server = await createServer(serverOptions)
    try {
        const { reorderItems } = await server.ssrLoadModule('/src/domains/productivity/notes/components/utils/noteTreeUtils.ts')
        for (const positions of [[0, 0, 0], [4, 12, 30], [0, 1, 2]]) {
            for (const [id, direction, expected] of [[2, -1, [2, 1, 3]], [2, 1, [1, 3, 2]]]) {
                const items = positions.map((position, index) => ({ id: index + 1, position }))
                const original = structuredClone(items)
                const stored = structuredClone(items)
                const calls = []
                const updates = await reorderItems(items, id, direction, async (id, position) => {
                    calls.push({ id, position })
                    stored.find(item => item.id === id).position = position
                })
                assert.deepEqual(calls, updates)
                assert.deepEqual(stored.sort((a, b) => a.position - b.position).map(item => item.id), expected)
                assert.deepEqual(stored.map(item => item.position), [0, 1, 2])
                assert.deepEqual(items, original, 'does not mutate the rendered tree')
                assert.equal(updates.every(update => original.find(item => item.id === update.id).position !== update.position), true)
            }
        }
        for (const [id, direction] of [[1, -1], [3, 1], [999, 1]]) {
            assert.deepEqual(await reorderItems(
                [1, 2, 3].map((id, position) => ({ id, position })),
                id, direction, () => assert.fail('boundary move must not save'),
            ), [])
        }
        assert.deepEqual(await reorderItems([], 1, 1, () => assert.fail('empty list must not save')), [])
    } finally {
        await server.close()
    }
})

test('reordering stops and reports a failed save instead of returning success', async () => {
    const server = await createServer(serverOptions)
    try {
        const { reorderItems } = await server.ssrLoadModule('/src/domains/productivity/notes/components/utils/noteTreeUtils.ts')
        const calls = []
        await assert.rejects(reorderItems(
            [1, 2, 3].map(id => ({ id, position: 0 })),
            1, 1, async (id, position) => {
                calls.push({ id, position })
                throw new Error('Save failed')
            },
        ), /Save failed/)
        assert.equal(calls.length, 1)
    } finally {
        await server.close()
    }
})

test('drag moves insert at any sibling position without swapping or disturbing the other siblings', async () => {
    const server = await createServer(serverOptions)
    try {
        const { reorderItems } = await server.ssrLoadModule('/src/domains/productivity/notes/components/utils/noteTreeUtils.ts')
        for (const positions of [[0, 0, 0, 0, 0], [3, 10, 25, 30, 70], [0, 1, 2, 3, 4]]) {
            for (let source = 0; source < positions.length; source++) {
                for (let target = 0; target < positions.length; target++) {
                    if (source === target) continue
                    const items = positions.map((position, index) => ({ id: index + 1, position }))
                    const original = structuredClone(items)
                    const stored = structuredClone(items)
                    const expected = items.map(item => item.id)
                    const [moved] = expected.splice(source, 1)
                    expected.splice(target, 0, moved)
                    await reorderItems(items, source + 1, target - source, async (id, position) => {
                        stored.find(item => item.id === id).position = position
                    })
                    assert.deepEqual(stored.sort((a, b) => a.position - b.position).map(item => item.id), expected)
                    assert.deepEqual(stored.map(item => item.position), [0, 1, 2, 3, 4])
                    assert.deepEqual(items, original)
                }
            }
        }
        for (const offset of [0, -1, 5, 0.5, NaN, Infinity]) {
            assert.deepEqual(await reorderItems(
                [1, 2, 3, 4, 5].map((id, position) => ({ id, position })),
                1, offset, () => assert.fail('invalid or unchanged destination must not save'),
            ), [])
        }
    } finally {
        await server.close()
    }
})

test('folder drops and keyboard moves distinguish insertion, nesting and promotion', async () => {
    const server = await createServer(serverOptions)
    try {
        const { folderDropPlacement, folderKeyMove } = await server.ssrLoadModule('/src/domains/productivity/notes/components/utils/noteTreeUtils.ts')
        const first = { id: 1, children: [] }
        const last = { id: 2, children: [] }
        const parent = { id: 3, children: [first, last] }
        const root = { id: 4, children: [parent] }
        assert.equal(folderDropPlacement(last, first, 0.1), 'before')
        assert.equal(folderDropPlacement(last, first, 0.5), 'inside')
        assert.equal(folderDropPlacement(last, parent, 0.9), 'after')
        assert.equal(folderDropPlacement(root, last, 0.5), null)
        assert.equal(folderDropPlacement(parent, parent, 0.1), null)
        assert.deepEqual(folderKeyMove('ArrowRight', parent.children, 1, parent), { target: first, placement: 'inside' })
        assert.deepEqual(folderKeyMove('ArrowLeft', parent.children, 0, parent), { target: parent, placement: 'after' })
        assert.deepEqual(folderKeyMove('ArrowDown', parent.children, 0), { target: last, placement: 'after' })
        assert.deepEqual(folderKeyMove('ArrowUp', parent.children, 1), { target: first, placement: 'before' })
        assert.equal(folderKeyMove('ArrowRight', parent.children, 0, parent), null)
        assert.equal(folderKeyMove('ArrowLeft', [root], 0), null)
    } finally {
        await server.close()
    }
})

test('whole note and folder rows are draggable only when reorderable, without dragging bookmark URLs', async () => {
    const server = await createServer(serverOptions)
    try {
        const { NoteTree } = await server.ssrLoadModule('/src/domains/productivity/notes/components/NoteTree.tsx')
        const { NoteList } = await server.ssrLoadModule('/src/domains/productivity/notes/components/NoteList.tsx')
        const folder = (id, name) => ({ id, name, position: 0, children: [], notes: [] })
        const tree = [folder(1, 'First'), folder(2, 'Last')]
        tree[0].children = [folder(3, 'Only child')]
        const treeProps = { tree, selectedFolderID: 1, onSelectFolder() {}, onMoveFolder() {} }
        const renderTree = (canWrite, isBusy = false) => renderToStaticMarkup(createElement(NoteTree, {
            ...treeProps, canWrite, isBusy,
        }))
        const dragFlags = (markup, tag) => Array.from(
            markup.matchAll(new RegExp(`<${tag}\\b[^>]* draggable="(true|false)"`, 'g')),
            match => match[1] === 'true',
        )
        const writable = renderTree(true)
        assert.deepEqual(dragFlags(writable, 'div'), [true, true, true], 'an only child can move to another parent')
        const single = renderToStaticMarkup(createElement(NoteTree, {
            ...treeProps, tree: [folder(1, 'Only root')], canWrite: true, isBusy: false,
        }))
        assert.deepEqual(dragFlags(single, 'div'), [false])
        assert.deepEqual(dragFlags(renderTree(true, true), 'div'), [false, false, false])
        assert.deepEqual(dragFlags(renderTree(false), 'div'), [false, false, false])
        assert.doesNotMatch(writable, /aria-label="Drag folder/)

        for (const type of ['buy_list', 'tasks_list', 'diary']) {
            const listProps = {
                folder: { ...folder(1, 'Items'), notes: [
                    { id: 1, type, title: 'First item', position: 0 },
                    { id: 2, type: 'links', title: 'Last item', url: 'https://example.com/', position: 0 },
                ] },
                selectedNoteID: 1, onSelectNote() {}, onToggleCompleted() {}, onMoveNote() {},
            }
            const renderList = (canWrite, isBusy = false) => renderToStaticMarkup(createElement(NoteList, {
                ...listProps, canWrite, isBusy,
            }))
            const markup = renderList(true)
            assert.deepEqual(dragFlags(markup, 'li'), [true, true])
            assert.deepEqual(dragFlags(renderList(true, true), 'li'), [false, false])
            assert.deepEqual(dragFlags(renderList(false), 'li'), [false, false])
            assert.doesNotMatch(markup, /aria-label="Drag item/)
            const bookmark = markup.match(/<a\b[^>]*aria-label="Open bookmark: Last item"[^>]*>/)?.[0]
            assert.ok(bookmark)
            assert.match(bookmark, /href="https:\/\/example\.com\/"/)
            assert.match(bookmark, /draggable="false"/)
        }
    } finally {
        await server.close()
    }
})
