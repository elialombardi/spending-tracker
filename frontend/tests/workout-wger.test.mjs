import assert from 'node:assert/strict'
import test from 'node:test'
import { loadCatalog, loadExercise, searchCatalog } from '../src/domains/productivity/workouts/wger.ts'

const entry = { exercise: 12, name: 'Seated Hip Adduction', language: 2 }

test('wger never auto-selects a partial or ambiguous match and deduplicates translations', () => {
    const italian = { exercise: 12, name: 'Adduzione', language: 13 }
    const entries = [entry, italian]
    assert.equal(searchCatalog(entries, 'seated HIP-adduction').exact, entry)
    assert.equal(searchCatalog(entries, 'adduzione').exact, italian)
    assert.equal(searchCatalog(entries, 'hip').exact, undefined)
    assert.equal(searchCatalog(entries, '').results.length, 1)
    assert.equal(searchCatalog([...entries, { ...entry, exercise: 99 }], entry.name).exact, undefined)
})

test('public lookup pages through names and only returns non-AI wger images for the matching exercise', async t => {
    const requests = []
    t.mock.method(globalThis, 'fetch', async (url, options) => {
        requests.push(url)
        assert.equal(options.credentials, 'omit')
        if (url.includes('license/')) return Response.json({ results: [] })
        if (url.includes('exerciseinfo/')) return Response.json({
            id: 12, translations: [entry], equipment: [], muscles: [],
            images: [
                { image: 'https://wger.de/media/1.jpg' },
                { image: 'https://wger.de/media/2.jpg', is_ai_generated: true },
                { image: 'https://example.com/3.jpg' },
            ],
        })
        return Response.json(url.includes('language=2') && url.includes('offset=0')
            ? { results: [entry], next: 'next' } : { results: [], next: null })
    })
    assert.deepEqual(await loadCatalog(), [entry])
    await loadCatalog()
    assert.equal(requests.length, 3)
    const info = await loadExercise(entry)
    assert.deepEqual(info.images.map(image => image.image), ['https://wger.de/media/1.jpg'])
    await assert.rejects(loadExercise({ ...entry, name: 'Different' }), /changed/)
})
