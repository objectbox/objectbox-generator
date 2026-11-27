// Runs against the bindings generated from testdata/typeful/typeful.fbs.
import assert from 'node:assert/strict';
import { roundTrip, test } from '../../helpers.mjs';
import { Typeful } from './typeful.obx.js';

const values = {
    id: 1n,
    bool: true,
    byte: -2,
    short: -3,
    int: 4,
    long: 5n,
    float: 1.5,
    double: 2.25,
    string: 's',
    date: new Date(1700000000123),
    dateNano: 1700000000123456789n,
    flex: { a: 1, b: [true, 'x'] },
    bools: [true, false],
    bytes: Uint8Array.from([1, 255]),
    shorts: [-1, 2],
    ints: [-3, 4],
    longs: [-5n, 6n],
    floats: [0.5, -1.5],
    doubles: [0.25, -2.5],
    strings: ['p', 'q'],
    dates: [new Date(1), new Date(2000)],
    dateNanos: [1n, 2n],
};

test('all property types round-trip', () => {
    assert.deepEqual({ ...roundTrip(Typeful, values) }, values);
});

test('zero and empty values round-trip (not read back as null)', () => {
    const zeros = {
        ...Object.fromEntries(Object.keys(values).map((key) => [key, []])),
        id: 1n, bool: false, byte: 0, short: 0, int: 0, long: 0n, float: 0, double: 0, string: '',
        date: new Date(0), dateNano: 0n, flex: 0, bytes: new Uint8Array(0),
    };
    assert.deepEqual({ ...roundTrip(Typeful, zeros) }, zeros);
});

test('null values round-trip', () => {
    const nulls = { ...Object.fromEntries(Object.keys(values).map((key) => [key, null])), id: 1n };
    assert.deepEqual({ ...roundTrip(Typeful, nulls) }, nulls);
});

test('a null string vector element is rejected', () => {
    // Writing it would store a corrupt offset (which happens to read back as '').
    assert.throws(() => roundTrip(Typeful, { id: 1n, strings: ['a', null] }), TypeError);
    assert.throws(() => roundTrip(Typeful, { id: 1n, strings: ['a', undefined] }), TypeError);
});
