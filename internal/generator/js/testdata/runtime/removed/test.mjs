// Runs against the bindings generated from removed.before.fbs and then removed.fbs.
import assert from 'node:assert/strict';
import { roundTrip, test } from '../../helpers.mjs';
import { Removed } from './removed.obx.js';

test('a property after a gap of removed property IDs round-trips', () => {
    assert.equal(roundTrip(Removed, { id: 1n, c: 'hello' }).c, 'hello');
});
