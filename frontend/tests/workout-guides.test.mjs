import assert from 'node:assert/strict'
import test from 'node:test'
import { findGuide, needsGuide, validImageUrl } from '../src/domains/productivity/workouts/exerciseGuides.ts'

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
