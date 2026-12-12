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
 * Composed type wrapper for classes LineFilter, LineFilterPropertyLeaf
*/
class LineFilterNode implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new LineFilterNode and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return LineFilterNode
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): LineFilterNode {
        $result = new LineFilterNode();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('group' === $mappingValue) {
                $result->setLineFilter(new LineFilter());
            } else if ('property' === $mappingValue) {
                $result->setLineFilterPropertyLeaf(new LineFilterPropertyLeaf());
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getLineFilter() !== null) {
            return $this->getLineFilter()->getFieldDeserializers();
        } else if ($this->getLineFilterPropertyLeaf() !== null) {
            return $this->getLineFilterPropertyLeaf()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the LineFilter property value. Composed type representation for type LineFilter
     * @return LineFilter|null
    */
    public function getLineFilter(): ?LineFilter {
        $val = $this->getBackingStore()->get('lineFilter');
        if (is_null($val) || $val instanceof LineFilter) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'lineFilter'");
    }

    /**
     * Gets the LineFilterPropertyLeaf property value. Composed type representation for type LineFilterPropertyLeaf
     * @return LineFilterPropertyLeaf|null
    */
    public function getLineFilterPropertyLeaf(): ?LineFilterPropertyLeaf {
        $val = $this->getBackingStore()->get('lineFilterPropertyLeaf');
        if (is_null($val) || $val instanceof LineFilterPropertyLeaf) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'lineFilterPropertyLeaf'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getLineFilter() !== null) {
            $writer->writeObjectValue(null, $this->getLineFilter());
        } else if ($this->getLineFilterPropertyLeaf() !== null) {
            $writer->writeObjectValue(null, $this->getLineFilterPropertyLeaf());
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
     * Sets the LineFilter property value. Composed type representation for type LineFilter
     * @param LineFilter|null $value Value to set for the LineFilter property.
    */
    public function setLineFilter(?LineFilter $value): void {
        $this->getBackingStore()->set('lineFilter', $value);
    }

    /**
     * Sets the LineFilterPropertyLeaf property value. Composed type representation for type LineFilterPropertyLeaf
     * @param LineFilterPropertyLeaf|null $value Value to set for the LineFilterPropertyLeaf property.
    */
    public function setLineFilterPropertyLeaf(?LineFilterPropertyLeaf $value): void {
        $this->getBackingStore()->set('lineFilterPropertyLeaf', $value);
    }

}
