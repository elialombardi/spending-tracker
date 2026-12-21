import assert from 'node:assert/strict'
import test from 'node:test'
import { moveSession, sortSessions } from '../src/domains/productivity/workouts/sessionOrder.ts'

test('sorting and moving preserve repeated workout occurrences and the manual library order', () => {
    const a = { id: 1, instanceId: 'first', name: 'Circuit 10' }
    const b = { id: 2, instanceId: 'second', name: 'Circuit 2' }
    const repeat = { ...a, instanceId: 'third' }
    const sessions = [a, b, repeat]
    assert.deepEqual(sortSessions(sessions, 'nameAsc'), [b, a, repeat])
    assert.deepEqual(sortSessions(sessions, 'nameDesc'), [a, repeat, b])
    assert.deepEqual(moveSession(sessions, 2, 0), [repeat, a, b])
    assert.deepEqual(moveSession(sessions, 0, 2), [b, repeat, a])
    assert.deepEqual(sessions, [a, b, repeat])
})

test('duration sort includes preparation once, repeated rounds and rests between cycles', () => {
    const circuit = {
        timers: [{ duration: 4 }, { duration: 6 }], rounds: 2, cycles: 3,
        roundPrepareDuration: 5, CycleRestDuration: 10,
    }
    const shorter = { timers: [{ duration: 84 }] }
    const longer = { timers: [{ duration: 86 }] }
    const sessions = [circuit, longer, shorter]
    assert.deepEqual(sortSessions(sessions, 'shortest'), [shorter, circuit, longer])
    assert.deepEqual(sortSessions(sessions, 'longest'), [longer, circuit, shorter])
})
