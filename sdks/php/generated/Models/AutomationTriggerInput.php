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
 * Composed type wrapper for classes DateTriggerInput, EventTriggerInput
*/
class AutomationTriggerInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationTriggerInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationTriggerInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationTriggerInput {
        $result = new AutomationTriggerInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('date' === $mappingValue) {
                $result->setDateTriggerInput(new DateTriggerInput());
            } else if ('event' === $mappingValue) {
                $result->setEventTriggerInput(new EventTriggerInput());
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
     * Gets the DateTriggerInput property value. Composed type representation for type DateTriggerInput
     * @return DateTriggerInput|null
    */
    public function getDateTriggerInput(): ?DateTriggerInput {
        $val = $this->getBackingStore()->get('dateTriggerInput');
        if (is_null($val) || $val instanceof DateTriggerInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'dateTriggerInput'");
    }

    /**
     * Gets the EventTriggerInput property value. Composed type representation for type EventTriggerInput
     * @return EventTriggerInput|null
    */
    public function getEventTriggerInput(): ?EventTriggerInput {
        $val = $this->getBackingStore()->get('eventTriggerInput');
        if (is_null($val) || $val instanceof EventTriggerInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'eventTriggerInput'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getDateTriggerInput() !== null) {
            return $this->getDateTriggerInput()->getFieldDeserializers();
        } else if ($this->getEventTriggerInput() !== null) {
            return $this->getEventTriggerInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getDateTriggerInput() !== null) {
            $writer->writeObjectValue(null, $this->getDateTriggerInput());
        } else if ($this->getEventTriggerInput() !== null) {
            $writer->writeObjectValue(null, $this->getEventTriggerInput());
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
     * Sets the DateTriggerInput property value. Composed type representation for type DateTriggerInput
     * @param DateTriggerInput|null $value Value to set for the DateTriggerInput property.
    */
    public function setDateTriggerInput(?DateTriggerInput $value): void {
        $this->getBackingStore()->set('dateTriggerInput', $value);
    }

    /**
     * Sets the EventTriggerInput property value. Composed type representation for type EventTriggerInput
     * @param EventTriggerInput|null $value Value to set for the EventTriggerInput property.
    */
    public function setEventTriggerInput(?EventTriggerInput $value): void {
        $this->getBackingStore()->set('eventTriggerInput', $value);
    }

}
