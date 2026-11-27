// Runs against the bindings generated from nan-as-null.fbs with the NaNAsNull option.
import assert from 'node:assert/strict';
import { roundTrip, test } from '../../helpers.mjs';
import { Floats } from './nan-as-null.obx.js';

test('NaN values are stored as null', () => {
    const read = roundTrip(Floats, { id: 1n, float: NaN, double: NaN });
    assert.deepEqual([read.float, read.double], [null, null]);
});

test('other values round-trip', () => {
    const read = roundTrip(Floats, { id: 1n, float: 1.5, double: -2.25 });
    assert.deepEqual([read.float, read.double], [1.5, -2.25]);
});
