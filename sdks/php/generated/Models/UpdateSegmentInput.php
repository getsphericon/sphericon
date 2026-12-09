<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Request body for updating a segment
*/
class UpdateSegmentInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new UpdateSegmentInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return UpdateSegmentInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): UpdateSegmentInput {
        return new UpdateSegmentInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the condition property value. Segment condition: the tree of tests; an empty group matches all contacts
     * @return SegmentConditionInput|null
    */
    public function getCondition(): ?SegmentConditionInput {
        $val = $this->getBackingStore()->get('condition');
        if (is_null($val) || $val instanceof SegmentConditionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'condition'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'condition' => fn(ParseNode $n) => $o->setCondition($n->getObjectValue([SegmentConditionInput::class, 'createFromDiscriminatorValue'])),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the name property value. Segment name
     * @return string|null
    */
    public function getName(): ?string {
        $val = $this->getBackingStore()->get('name');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'name'");
    }

    /**
     * Gets the revision property value. The segment's `revision` the edit was made on (ADR 0119): the one it was read with
     * @return int|null
    */
    public function getRevision(): ?int {
        $val = $this->getBackingStore()->get('revision');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revision'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('condition', $this->getCondition());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeIntegerValue('revision', $this->getRevision());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the condition property value. Segment condition: the tree of tests; an empty group matches all contacts
     * @param SegmentConditionInput|null $value Value to set for the condition property.
    */
    public function setCondition(?SegmentConditionInput $value): void {
        $this->getBackingStore()->set('condition', $value);
    }

    /**
     * Sets the name property value. Segment name
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the revision property value. The segment's `revision` the edit was made on (ADR 0119): the one it was read with
     * @param int|null $value Value to set for the revision property.
    */
    public function setRevision(?int $value): void {
        $this->getBackingStore()->set('revision', $value);
    }

}
