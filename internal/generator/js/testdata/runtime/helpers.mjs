// Helpers shared by the test.mjs scripts of the JS runtime tests (see README.md).
import * as fb from 'flatbuffers';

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

/** Encodes the given object with the given entity binding and decodes the result again. */
export function roundTrip(entity, object) {
    return entity.fromFlatbuffers(entity.toFlatbuffers(new fb.Builder(256), object));
}
