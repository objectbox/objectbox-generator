// Runs against the bindings and model generated from testdata/typeful/typeful.fbs, with a real database.
import assert from 'node:assert/strict';
import { UniqueViolationError } from '#objectbox/js/exceptions.js';
import { done, test, withStore } from '../helpers.mjs';
import { createModel } from './objectbox-model.js';
import { Typeful, Typeful_ } from './typeful.obx.js';

const values = {
    id: 0n,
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

test('all property types round-trip through the database', () => {
    withStore('typeful', createModel, (store) => {
        const box = store.box(Typeful);
        const id = box.put({ ...values });
        assert.deepEqual({ ...box.get(id) }, { ...values, id });
    });
});

test('queries work with the generated property metadata, including the HNSW index', () => {
    withStore('typeful-query', createModel, (store) => {
        const box = store.box(Typeful);
        const id = box.put({ ...values });
        const otherId = box.put({ ...values, id: 0n, int: 2, string: 't', floats: [10, 10] });

        assert.deepEqual(box.query(Typeful_.string.equals('s')).build().find().map((o) => o.id), [id]);
        assert.deepEqual(box.query(Typeful_.int.lessOrEqual(2)).build().find().map((o) => o.id), [otherId]);
        const nearest = box.query(Typeful_.floats.nearestNeighbors([0.5, -1.5], 1)).build().find();
        assert.deepEqual(nearest.map((o) => o.id), [id]);
    });
});

test('the unique index rejects a duplicate value', () => {
    withStore('typeful-unique', createModel, (store) => {
        const box = store.box(Typeful);
        box.put({ ...values });
        assert.throws(() => box.put({ ...values, id: 0n }), UniqueViolationError);
    });
});

done();
