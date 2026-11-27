// Runs against the bindings generated from testdata/relations/relations.fbs.
import assert from 'node:assert/strict';
import { roundTrip, test } from '../../helpers.mjs';
import { Customer, Order, Tag } from './relations.obx.js';

const store = { name: 'stub store' };

test('to-one relation: the target ID round-trips', () => {
    const order = new Order();
    order.id = 1n;
    order.customer.targetId = 7n;
    const read = roundTrip(Order, order);
    assert.equal(read.customer.targetId, 7n);
    assert.equal(read.customer.targetEntity, Customer);
});

test('to-one relation: no target is read back as target ID 0', () => {
    assert.equal(roundTrip(Order, new Order()).customer.targetId, 0n);
});

test('attach() attaches to-one and standalone relations', () => {
    const order = new Order();
    order.id = 3n;
    Order.attach(order, store);
    assert.equal(order.customer.store, store);
    assert.equal(order.tags.store, store);
    assert.equal(order.tags.sourceId, 3n);
    assert.equal(order.tags.targetEntity, Tag);
});

test('attach() accepts a plain object without relation instances', () => {
    // Box.put() writes the object first and then calls attach(); plain objects are valid input for put().
    Order.attach({ id: 1n, label: 'plain' }, store);
});
