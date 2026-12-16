import assert from 'node:assert/strict'
import test from 'node:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createRoutesFromElements, matchRoutes, MemoryRouter } from 'react-router-dom'
import { createServer } from 'vite'

test('domain routes preserve deep links and admin-only access', async () => {
    const server = await createServer({
        configFile: false,
        optimizeDeps: { noDiscovery: true },
        server: { middlewareMode: true, hmr: false, ws: false, watch: null },
    })
    try {
        const { AppRoutes } = await server.ssrLoadModule('/src/app/AppRoutes.tsx')
        const routeTable = (isAdmin, canWrite) => createRoutesFromElements(AppRoutes({ isAdmin, canWrite }).props.children)
        const reader = routeTable(false, false)
        const writer = routeTable(false, true)
        const admin = routeTable(true, true)
        const match = (routes, path) => matchRoutes(routes, path)?.[0].route.element

        assert.equal(match(reader, '/').props.to, '/map')
        assert.equal(match(admin, '/').props.to, '/tasks')
        assert.ok(match(reader, '/calendar'))
        for (const path of ['/tasks', '/users', '/dashboard', '/fuel-manager', '/admin/tags', '/telegram-test']) {
            assert.equal(match(writer, path), undefined, path)
            assert.ok(match(admin, path), path)
        }
        for (const path of ['/map', '/cognitive', '/workout', '/notes?folderId=12', '/diary', '/boxing-events', '/youtube-manager', '/search', '/devices', '/passkeys', '/authenticator', '/fantacalcio', '/fantacalcio/42', '/fantacalcio/rules']) {
            assert.ok(match(reader, path), path)
        }
        assert.equal(match(reader, '/notes?folderId=12').props.canWrite, false)
        assert.equal(match(writer, '/notes?folderId=12').props.canWrite, true)
        const { default: Rules } = await server.ssrLoadModule('/src/domains/integrations/fantacalcio/RulesPage.tsx')
        const rules = renderToStaticMarkup(createElement(MemoryRouter, null, createElement(Rules)))
        assert.match(rules, /Fantacalcio rules/)
        assert.match(rules, /Below 66 points: 0 goals/)
    } finally {
        await server.close()
    }
})

test('AI replies only apply to the requested lot or round', async () => {
    const server = await createServer({
        configFile: false,
        optimizeDeps: { noDiscovery: true },
        server: { middlewareMode: true, hmr: false, ws: false, watch: null },
    })
    try {
        const { aiAction } = await server.ssrLoadModule('/src/domains/integrations/fantacalcio/game.ts')
        const bid = { kind: 'bid', lot: { player: 12, bid: 5 } }
        assert.deepEqual(aiAction('```json\n{"player":12,"bid":6}\n```', bid, 2), { kind: 'bid', player: 12, bid: 6, team: 2 })
        assert.equal(aiAction('{"player":12,"bid":0}', bid, 2), null)
        assert.throws(() => aiAction('{"player":13,"bid":6}', bid, 2), /current lot or round/)
        assert.throws(() => aiAction('{"round":3,"starters":["12"],"bench":[]}', { kind: 'lineup', round: { number: 3 } }, 2), /JSON format/)
    } finally {
        await server.close()
    }
})

test('sidebar prioritizes the main tools and collapses secondary navigation', async () => {
    const server = await createServer({
        configFile: false,
        optimizeDeps: { noDiscovery: true },
        server: { middlewareMode: true, hmr: false, ws: false, watch: null },
    })
    try {
        const { default: SidebarNav } = await server.ssrLoadModule('/src/app/navigation/SidebarNav.tsx')
        const { getNavigationSections } = await server.ssrLoadModule('/src/app/navigation/navigationConfig.ts')
        const render = (isAdmin, currentPath) => renderToStaticMarkup(createElement(
            MemoryRouter, { initialEntries: [currentPath] },
            createElement(SidebarNav, {
                isDesktop: true, open: false, onClose() {}, collapsed: false, onCollapse() {},
                sections: getNavigationSections(isAdmin), currentPath,
            }),
        ))
        const main = render(true, '/notes')
        assert.match(main, /aria-label="Main navigation"/)
        assert.match(main, /aria-label="Collapse navigation"/)
        assert.deepEqual([...main.matchAll(/<a [^>]*href="([^"]+)"/g)].map(match => match[1]), [
            '/notes', '/fuel-manager', '/dashboard', '/tasks',
        ])
        assert.match(main, /aria-expanded="false"[^>]*>.*?More tools/)
        assert.match(main, /<a (?=[^>]*aria-current="page")(?=[^>]*href="\/notes")[^>]*>/)

        const secondary = render(true, '/diary')
        assert.match(secondary, /aria-expanded="true"/)
        assert.match(secondary, /<a (?=[^>]*aria-current="page")(?=[^>]*href="\/diary")[^>]*>/)
        assert.equal((secondary.match(/aria-current="page"/g) || []).length, 1)

        const reader = render(false, '/map')
        assert.deepEqual([...reader.matchAll(/<a [^>]*href="([^"]+)"/g)].map(match => match[1]), [
            '/map', '/calendar', '/search', '/fantacalcio', '/cognitive', '/workout',
        ])
        assert.match(reader, /<a (?=[^>]*aria-current="page")(?=[^>]*href="\/map")[^>]*>/)
    } finally {
        await server.close()
    }
})

test('collapsed desktop navigation renders nothing and the sidebar footer hosts the account menu', async () => {
    const server = await createServer({
        configFile: false,
        optimizeDeps: { noDiscovery: true },
        server: { middlewareMode: true, hmr: false, ws: false, watch: null },
    })
    try {
        const { default: SidebarNav } = await server.ssrLoadModule('/src/app/navigation/SidebarNav.tsx')
        const render = props => renderToStaticMarkup(createElement(MemoryRouter, null,
            createElement(SidebarNav, {
                isDesktop: true, open: false, collapsed: false,
                onClose() {}, onCollapse() {}, sections: [], currentPath: '/notes',
                footer: createElement('button', { 'aria-label': 'Account menu' }, 'test'),
                ...props,
            }),
        ))
        assert.equal(render({ collapsed: true }), '')
        const expanded = render({})
        assert.match(expanded, /aria-label="Main navigation"/)
        assert.match(expanded, /aria-label="Collapse navigation"/)
        assert.match(expanded, /aria-label="Account menu"/)
        assert.doesNotMatch(expanded, /<header/)
    } finally {
        await server.close()
    }
})
