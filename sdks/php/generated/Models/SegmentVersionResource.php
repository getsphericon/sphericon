<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * One state of a segment's condition (ADR 0316): immutable, numbered from 1 within the segment. Saving a changed condition makes the next one; a rename, an archive and a save that changes nothing make none.
*/
class SegmentVersionResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SegmentVersionResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SegmentVersionResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SegmentVersionResource {
        return new SegmentVersionResource();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the author property value. Who made the version; null for the first version of a segment that existed before versions were kept, and for a version a job made. Both its times are the version's `createdAt`
     * @return Author|null
    */
    public function getAuthor(): ?Author {
        $val = $this->getBackingStore()->get('author');
        if (is_null($val) || $val instanceof Author) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'author'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the condition property value. The condition of this state: the tree of tests
     * @return SegmentCondition|null
    */
    public function getCondition(): ?SegmentCondition {
        $val = $this->getBackingStore()->get('condition');
        if (is_null($val) || $val instanceof SegmentCondition) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'condition'");
    }

    /**
     * Gets the createdAt property value. When the version was made
     * @return DateTime|null
    */
    public function getCreatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('createdAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createdAt'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'author' => fn(ParseNode $n) => $o->setAuthor($n->getObjectValue([Author::class, 'createFromDiscriminatorValue'])),
            'condition' => fn(ParseNode $n) => $o->setCondition($n->getObjectValue([SegmentCondition::class, 'createFromDiscriminatorValue'])),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'number' => fn(ParseNode $n) => $o->setNumber($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the number property value. The version's number within its segment: 1 for the first state, then 2, 3
     * @return int|null
    */
    public function getNumber(): ?int {
        $val = $this->getBackingStore()->get('number');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'number'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('author', $this->getAuthor());
        $writer->writeObjectValue('condition', $this->getCondition());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeIntegerValue('number', $this->getNumber());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the author property value. Who made the version; null for the first version of a segment that existed before versions were kept, and for a version a job made. Both its times are the version's `createdAt`
     * @param Author|null $value Value to set for the author property.
    */
    public function setAuthor(?Author $value): void {
        $this->getBackingStore()->set('author', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the condition property value. The condition of this state: the tree of tests
     * @param SegmentCondition|null $value Value to set for the condition property.
    */
    public function setCondition(?SegmentCondition $value): void {
        $this->getBackingStore()->set('condition', $value);
    }

    /**
     * Sets the createdAt property value. When the version was made
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the number property value. The version's number within its segment: 1 for the first state, then 2, 3
     * @param int|null $value Value to set for the number property.
    */
    public function setNumber(?int $value): void {
        $this->getBackingStore()->set('number', $value);
    }

}
