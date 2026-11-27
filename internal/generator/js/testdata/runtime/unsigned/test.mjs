// Runs against the bindings generated from unsigned.fbs.
import assert from 'node:assert/strict';
import { roundTrip, test } from '../../helpers.mjs';
import { Unsigned } from './unsigned.obx.js';

test('unsigned vector elements round-trip at their maximum', () => {
    const max = { ushorts: [65535], uints: [4294967295], ulongs: [2n ** 64n - 1n] };
    const read = roundTrip(Unsigned, { id: 1n, ...max });
    assert.deepEqual({ ushorts: read.ushorts, uints: read.uints, ulongs: read.ulongs }, max);
});

test('signed byte vector elements round-trip', () => {
    const bytes = Int8Array.from([-128, -1, 127]);
    assert.deepEqual(roundTrip(Unsigned, { id: 1n, bytes }).bytes, bytes);
});

test('unsigned scalars round-trip at their maximum', () => {
    const max = { ubyte: 255, ushort: 65535, uint: 4294967295, ulong: 2n ** 64n - 1n };
    const read = roundTrip(Unsigned, { id: 1n, ...max });
    assert.deepEqual({ ubyte: read.ubyte, ushort: read.ushort, uint: read.uint, ulong: read.ulong }, max);
});
