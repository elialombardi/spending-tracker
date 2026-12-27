import assert from 'node:assert/strict'
import test from 'node:test'
import { findGuide, needsGuide, validImageUrl } from '../src/domains/productivity/workouts/exerciseGuides.ts'
import { findPhotos, loadPhotos } from '../src/domains/productivity/workouts/exercisePhotos.ts'

test('photos match English names and Italian aliases without guessing variations', () => {
    const lunge = { name: 'Dumbbell Lunges' }
    assert.equal(findPhotos([lunge], ' Affondi con manubri '), lunge)
    assert.equal(findPhotos([lunge], 'dumbbell-lunges'), lunge)
    assert.equal(findPhotos([lunge], 'Affondi laterali con manubri'), undefined)
    assert.equal(findPhotos([lunge], 'Lunges'), undefined)
    assert.equal(findPhotos([lunge, { ...lunge }], lunge.name), undefined)
})

test('photo library retries failures, caches only illustrated entries and restricts image paths', async t => {
    const fetch = t.mock.method(globalThis, 'fetch', async (_url, options) => {
        assert.equal(options.credentials, 'omit')
        assert.equal(options.referrerPolicy, 'no-referrer')
        return Response.json([
            { name: 'Pushups', equipment: 'body only', images: ['Pushups/0.jpg', 'Pushups/1.jpg', '../other.jpg'] },
            { name: 'Empty', images: [] },
            { name: 'External', images: ['https://example.org/1.jpg'] },
        ])
    })
    fetch.mock.mockImplementationOnce(async () => new Response(null, { status: 503 }))
    await assert.rejects(loadPhotos(), /503/)
    const entries = await loadPhotos()
    assert.deepEqual(entries.map(entry => entry.name), ['Pushups'])
    assert.deepEqual(entries[0].images, [0, 1].map(i =>
        `https://raw.githubusercontent.com/yuhonas/free-exercise-db/main/exercises/Pushups/${i}.jpg`))
    assert.equal(await loadPhotos(), entries)
    assert.equal(fetch.mock.callCount(), 2)
})

test('guide matching recognizes exact aliases but never infers a different exercise variation', () => {
    assert.equal(findGuide('  PUSH  UPS  ').name, 'Push-up')
    assert.equal(findGuide('Wall push-ups').name, 'Wall push-up')
    assert.equal(findGuide('Marcia sul posto').name, 'March in place')
    assert.equal(findGuide('Jump squats'), undefined)
    assert.equal(findGuide('Side plank'), undefined)
    assert.equal(findGuide('Plank'), undefined)
})

test('review unknown exercises and custom notes, but not plain rest timers', () => {
    assert.equal(needsGuide({ name: 'Rest' }), false)
    assert.equal(needsGuide({ name: 'Rest', description: 'Coach note' }), true)
    assert.equal(needsGuide({ name: 'Unfamiliar movement' }), true)
})

test('external exercise references require an HTTPS host', () => {
    assert.equal(validImageUrl('https://example.org/exercise.png'), true)
    for (const url of ['https://', 'http://example.org/image', 'data:image/png,foo', 'https://bad host']) {
        assert.equal(validImageUrl(url), false)
    }
})
