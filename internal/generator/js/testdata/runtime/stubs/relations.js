// Stub of the ObjectBox JS runtime's relation classes (objectbox-typescript: src/relations.ts),
// mirroring the parts generated bindings use: constructors, attach() and the target ID.

export class ToOne {
    #targetId = 0n;

    constructor(targetEntity) {
        this.targetEntity = targetEntity;
    }

    attach(store) {
        this.store = store;
    }

    get targetId() {
        return this.#targetId;
    }

    set targetId(id) {
        this.#targetId = BigInt(id);
    }
}

export class ToMany {
    constructor(relationId, sourceEntity, targetEntity) {
        this.relationId = relationId;
        this.sourceEntity = sourceEntity;
        this.targetEntity = targetEntity;
    }

    attach(store, sourceObject) {
        this.store = store;
        this.sourceId = this.sourceEntity.getId(sourceObject) ?? 0n;
    }
}
