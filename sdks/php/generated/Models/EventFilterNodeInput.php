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
 * Composed type wrapper for classes EventFilterInput, FilterPropertyLeafInput, SentByLeafInput
*/
class EventFilterNodeInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EventFilterNodeInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EventFilterNodeInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EventFilterNodeInput {
        $result = new EventFilterNodeInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('group' === $mappingValue) {
                $result->setEventFilterInput(new EventFilterInput());
            } else if ('property' === $mappingValue) {
                $result->setFilterPropertyLeafInput(new FilterPropertyLeafInput());
            } else if ('sentBy' === $mappingValue) {
                $result->setSentByLeafInput(new SentByLeafInput());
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
     * Gets the EventFilterInput property value. Composed type representation for type EventFilterInput
     * @return EventFilterInput|null
    */
    public function getEventFilterInput(): ?EventFilterInput {
        $val = $this->getBackingStore()->get('eventFilterInput');
        if (is_null($val) || $val instanceof EventFilterInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'eventFilterInput'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getEventFilterInput() !== null) {
            return $this->getEventFilterInput()->getFieldDeserializers();
        } else if ($this->getFilterPropertyLeafInput() !== null) {
            return $this->getFilterPropertyLeafInput()->getFieldDeserializers();
        } else if ($this->getSentByLeafInput() !== null) {
            return $this->getSentByLeafInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the FilterPropertyLeafInput property value. Composed type representation for type FilterPropertyLeafInput
     * @return FilterPropertyLeafInput|null
    */
    public function getFilterPropertyLeafInput(): ?FilterPropertyLeafInput {
        $val = $this->getBackingStore()->get('filterPropertyLeafInput');
        if (is_null($val) || $val instanceof FilterPropertyLeafInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'filterPropertyLeafInput'");
    }

    /**
     * Gets the SentByLeafInput property value. Composed type representation for type SentByLeafInput
     * @return SentByLeafInput|null
    */
    public function getSentByLeafInput(): ?SentByLeafInput {
        $val = $this->getBackingStore()->get('sentByLeafInput');
        if (is_null($val) || $val instanceof SentByLeafInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sentByLeafInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getEventFilterInput() !== null) {
            $writer->writeObjectValue(null, $this->getEventFilterInput());
        } else if ($this->getFilterPropertyLeafInput() !== null) {
            $writer->writeObjectValue(null, $this->getFilterPropertyLeafInput());
        } else if ($this->getSentByLeafInput() !== null) {
            $writer->writeObjectValue(null, $this->getSentByLeafInput());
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
     * Sets the EventFilterInput property value. Composed type representation for type EventFilterInput
     * @param EventFilterInput|null $value Value to set for the EventFilterInput property.
    */
    public function setEventFilterInput(?EventFilterInput $value): void {
        $this->getBackingStore()->set('eventFilterInput', $value);
    }

    /**
     * Sets the FilterPropertyLeafInput property value. Composed type representation for type FilterPropertyLeafInput
     * @param FilterPropertyLeafInput|null $value Value to set for the FilterPropertyLeafInput property.
    */
    public function setFilterPropertyLeafInput(?FilterPropertyLeafInput $value): void {
        $this->getBackingStore()->set('filterPropertyLeafInput', $value);
    }

    /**
     * Sets the SentByLeafInput property value. Composed type representation for type SentByLeafInput
     * @param SentByLeafInput|null $value Value to set for the SentByLeafInput property.
    */
    public function setSentByLeafInput(?SentByLeafInput $value): void {
        $this->getBackingStore()->set('sentByLeafInput', $value);
    }

}
