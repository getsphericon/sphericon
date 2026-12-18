<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Composed type wrapper for classes DateTrigger, EventTrigger, SegmentTrigger
*/
class AutomationTrigger implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationTrigger and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationTrigger
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationTrigger {
        $result = new AutomationTrigger();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('date' === $mappingValue) {
                $result->setDateTrigger(new DateTrigger());
            } else if ('event' === $mappingValue) {
                $result->setEventTrigger(new EventTrigger());
            } else if ('segment' === $mappingValue) {
                $result->setSegmentTrigger(new SegmentTrigger());
            }
        }
        return $result;
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the DateTrigger property value. Composed type representation for type DateTrigger
     * @return DateTrigger|null
    */
    public function getDateTrigger(): ?DateTrigger {
        $val = $this->getBackingStore()->get('dateTrigger');
        if (is_null($val) || $val instanceof DateTrigger) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'dateTrigger'");
    }

    /**
     * Gets the EventTrigger property value. Composed type representation for type EventTrigger
     * @return EventTrigger|null
    */
    public function getEventTrigger(): ?EventTrigger {
        $val = $this->getBackingStore()->get('eventTrigger');
        if (is_null($val) || $val instanceof EventTrigger) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'eventTrigger'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getDateTrigger() !== null) {
            return $this->getDateTrigger()->getFieldDeserializers();
        } else if ($this->getEventTrigger() !== null) {
            return $this->getEventTrigger()->getFieldDeserializers();
        } else if ($this->getSegmentTrigger() !== null) {
            return $this->getSegmentTrigger()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the SegmentTrigger property value. Composed type representation for type SegmentTrigger
     * @return SegmentTrigger|null
    */
    public function getSegmentTrigger(): ?SegmentTrigger {
        $val = $this->getBackingStore()->get('segmentTrigger');
        if (is_null($val) || $val instanceof SegmentTrigger) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'segmentTrigger'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getDateTrigger() !== null) {
            $writer->writeObjectValue(null, $this->getDateTrigger());
        } else if ($this->getEventTrigger() !== null) {
            $writer->writeObjectValue(null, $this->getEventTrigger());
        } else if ($this->getSegmentTrigger() !== null) {
            $writer->writeObjectValue(null, $this->getSegmentTrigger());
        }
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the DateTrigger property value. Composed type representation for type DateTrigger
     * @param DateTrigger|null $value Value to set for the DateTrigger property.
    */
    public function setDateTrigger(?DateTrigger $value): void {
        $this->getBackingStore()->set('dateTrigger', $value);
    }

    /**
     * Sets the EventTrigger property value. Composed type representation for type EventTrigger
     * @param EventTrigger|null $value Value to set for the EventTrigger property.
    */
    public function setEventTrigger(?EventTrigger $value): void {
        $this->getBackingStore()->set('eventTrigger', $value);
    }

    /**
     * Sets the SegmentTrigger property value. Composed type representation for type SegmentTrigger
     * @param SegmentTrigger|null $value Value to set for the SegmentTrigger property.
    */
    public function setSegmentTrigger(?SegmentTrigger $value): void {
        $this->getBackingStore()->set('segmentTrigger', $value);
    }

}
