// Helpers shared by the test.mjs scripts of the JS DB smoke tests (see README.md).
import { Store } from '#objectbox/js/index.js';

/** Runs the given test function and reports the outcome; a failure makes Node exit with a non-zero code. */
export function test(name, fn) {
    try {
        fn();
        console.log(`ok - ${name}`);
    } catch (e) {
        process.exitCode = 1;
        console.log(`not ok - ${name}\n${e.stack}`);
    }
}

/** Opens an in-memory store with the given generated model, passes it to fn and closes it afterwards. */
export function withStore(name, createModel, fn) {
    const store = new Store({ directory: `memory:${name}`, model: createModel() });
    try {
        fn(store);
    } finally {
        store.close();
    }
}

/** Ends the test script; must be called at the end as the runtime keeps Node alive after closing the stores. */
export function done() {
    process.exit();
}
