// Runs against the bindings and model generated from testdata/relations/relations.fbs, with a real database.
import assert from 'node:assert/strict';
import { done, test, withStore } from '../helpers.mjs';
import { createModel } from './objectbox-model.js';
import { Customer, Order, Order_, Tag } from './relations.obx.js';

test('to-one and standalone to-many relations round-trip through the database', () => {
    withStore('relations', createModel, (store) => {
        const customer = { id: 0n, name: 'c1' };
        store.box(Customer).put(customer);
        const tag = { id: 0n, name: 't1' };
        store.box(Tag).put(tag);

        const order = new Order();
        order.id = 0n;
        order.label = 'o1';
        order.customer.target = customer;
        order.tags.add(tag);
        const orderId = store.box(Order).put(order); // also attaches the relations
        order.tags.applyToDb(); // to-many changes are persisted explicitly

        const read = store.box(Order).get(orderId);
        assert.equal(read.label, 'o1');
        assert.equal(read.customer.target.name, 'c1');
        assert.deepEqual(read.tags.getAll().map((t) => t.name), ['t1']);
        assert.equal(store.box(Order).query(Order_.label.equals('o1')).build().count(), 1);
    });
});

done();
