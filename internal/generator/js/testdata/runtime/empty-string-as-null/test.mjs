// Runs against the bindings generated from empty-string-as-null.fbs with the EmptyStringAsNull option.
import assert from 'node:assert/strict';
import { roundTrip, test } from '../../helpers.mjs';
import { Strings } from './empty-string-as-null.obx.js';

test('empty strings are stored as null', () => {
    assert.equal(roundTrip(Strings, { id: 1n, text: '' }).text, null);
});

test('other strings round-trip', () => {
    for (const text of ['a', ' ', null]) {
        assert.equal(roundTrip(Strings, { id: 1n, text }).text, text);
    }
});

test('string vector elements are kept, like in C++', () => {
    assert.deepEqual(roundTrip(Strings, { id: 1n, texts: ['', 'a'] }).texts, ['', 'a']);
});
