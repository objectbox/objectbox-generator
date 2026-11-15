// Stub of the ObjectBox JS runtime's property classes (objectbox-typescript: src/model/property.ts).
// Generated bindings only construct them for queries, so the stubs just keep the constructor arguments.
// Add a class here when the generator starts emitting a new one.

class Property {
    constructor(id, uid, ...more) {
        this.id = id;
        this.uid = uid;
        this.more = more;
    }
}

export const PropertyType = { Long: 'Long' };

export class IdProperty extends Property {}
export class BoolProperty extends Property {}
export class ByteProperty extends Property {}
export class ShortProperty extends Property {}
export class IntProperty extends Property {}
export class LongProperty extends Property {}
export class FloatProperty extends Property {}
export class DoubleProperty extends Property {}
export class StringProperty extends Property {}
export class DateProperty extends Property {}
export class DateNanoProperty extends Property {}
export class FlexProperty extends Property {}
export class BoolVectorProperty extends Property {}
export class ByteVectorProperty extends Property {}
export class Int16VectorProperty extends Property {}
export class Int32VectorProperty extends Property {}
export class Int64VectorProperty extends Property {}
export class Float32VectorProperty extends Property {}
export class Float64VectorProperty extends Property {}
export class StringVectorProperty extends Property {}
export class DateVectorProperty extends Property {}
export class DateNanoVectorProperty extends Property {}
export class RelationToOneProperty extends Property {}
export class RelationToManyInfo {
    constructor(relationId) {
        this.relationId = relationId;
    }
}
