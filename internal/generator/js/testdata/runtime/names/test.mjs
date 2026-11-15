// Runs against the bindings generated from names.fbs.
import assert from 'node:assert/strict';
import { roundTrip, test } from '../../helpers.mjs';
import { Order } from './names.obx.js';

test('a property renamed in the database round-trips', () => {
    assert.equal(roundTrip(Order, { id: 1n, label: 'x' }).label, 'x');
});

test('a to-one relation renamed in the database round-trips', () => {
    const order = new Order();
    order.id = 1n;
    order.customer.targetId = 7n;
    assert.equal(roundTrip(Order, order).customer.targetId, 7n);
});
