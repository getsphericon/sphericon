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
 * Composed type wrapper for classes EventFilter, FilterPropertyLeaf, SentByLeaf
*/
class EventFilterNode implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EventFilterNode and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EventFilterNode
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EventFilterNode {
        $result = new EventFilterNode();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('group' === $mappingValue) {
                $result->setEventFilter(new EventFilter());
            } else if ('property' === $mappingValue) {
                $result->setFilterPropertyLeaf(new FilterPropertyLeaf());
            } else if ('sentBy' === $mappingValue) {
                $result->setSentByLeaf(new SentByLeaf());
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
     * Gets the EventFilter property value. Composed type representation for type EventFilter
     * @return EventFilter|null
    */
    public function getEventFilter(): ?EventFilter {
        $val = $this->getBackingStore()->get('eventFilter');
        if (is_null($val) || $val instanceof EventFilter) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'eventFilter'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getEventFilter() !== null) {
            return $this->getEventFilter()->getFieldDeserializers();
        } else if ($this->getFilterPropertyLeaf() !== null) {
            return $this->getFilterPropertyLeaf()->getFieldDeserializers();
        } else if ($this->getSentByLeaf() !== null) {
            return $this->getSentByLeaf()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the FilterPropertyLeaf property value. Composed type representation for type FilterPropertyLeaf
     * @return FilterPropertyLeaf|null
    */
    public function getFilterPropertyLeaf(): ?FilterPropertyLeaf {
        $val = $this->getBackingStore()->get('filterPropertyLeaf');
        if (is_null($val) || $val instanceof FilterPropertyLeaf) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'filterPropertyLeaf'");
    }

    /**
     * Gets the SentByLeaf property value. Composed type representation for type SentByLeaf
     * @return SentByLeaf|null
    */
    public function getSentByLeaf(): ?SentByLeaf {
        $val = $this->getBackingStore()->get('sentByLeaf');
        if (is_null($val) || $val instanceof SentByLeaf) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sentByLeaf'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getEventFilter() !== null) {
            $writer->writeObjectValue(null, $this->getEventFilter());
        } else if ($this->getFilterPropertyLeaf() !== null) {
            $writer->writeObjectValue(null, $this->getFilterPropertyLeaf());
        } else if ($this->getSentByLeaf() !== null) {
            $writer->writeObjectValue(null, $this->getSentByLeaf());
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
     * Sets the EventFilter property value. Composed type representation for type EventFilter
     * @param EventFilter|null $value Value to set for the EventFilter property.
    */
    public function setEventFilter(?EventFilter $value): void {
        $this->getBackingStore()->set('eventFilter', $value);
    }

    /**
     * Sets the FilterPropertyLeaf property value. Composed type representation for type FilterPropertyLeaf
     * @param FilterPropertyLeaf|null $value Value to set for the FilterPropertyLeaf property.
    */
    public function setFilterPropertyLeaf(?FilterPropertyLeaf $value): void {
        $this->getBackingStore()->set('filterPropertyLeaf', $value);
    }

    /**
     * Sets the SentByLeaf property value. Composed type representation for type SentByLeaf
     * @param SentByLeaf|null $value Value to set for the SentByLeaf property.
    */
    public function setSentByLeaf(?SentByLeaf $value): void {
        $this->getBackingStore()->set('sentByLeaf', $value);
    }

}
