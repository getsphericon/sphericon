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
 * Composed type wrapper for classes ElementFilter, ElementPropertyLeaf
*/
class ElementFilterNode implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ElementFilterNode and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ElementFilterNode
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ElementFilterNode {
        $result = new ElementFilterNode();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('group' === $mappingValue) {
                $result->setElementFilter(new ElementFilter());
            } else if ('property' === $mappingValue) {
                $result->setElementPropertyLeaf(new ElementPropertyLeaf());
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
     * Gets the ElementFilter property value. Composed type representation for type ElementFilter
     * @return ElementFilter|null
    */
    public function getElementFilter(): ?ElementFilter {
        $val = $this->getBackingStore()->get('elementFilter');
        if (is_null($val) || $val instanceof ElementFilter) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'elementFilter'");
    }

    /**
     * Gets the ElementPropertyLeaf property value. Composed type representation for type ElementPropertyLeaf
     * @return ElementPropertyLeaf|null
    */
    public function getElementPropertyLeaf(): ?ElementPropertyLeaf {
        $val = $this->getBackingStore()->get('elementPropertyLeaf');
        if (is_null($val) || $val instanceof ElementPropertyLeaf) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'elementPropertyLeaf'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getElementFilter() !== null) {
            return $this->getElementFilter()->getFieldDeserializers();
        } else if ($this->getElementPropertyLeaf() !== null) {
            return $this->getElementPropertyLeaf()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getElementFilter() !== null) {
            $writer->writeObjectValue(null, $this->getElementFilter());
        } else if ($this->getElementPropertyLeaf() !== null) {
            $writer->writeObjectValue(null, $this->getElementPropertyLeaf());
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
     * Sets the ElementFilter property value. Composed type representation for type ElementFilter
     * @param ElementFilter|null $value Value to set for the ElementFilter property.
    */
    public function setElementFilter(?ElementFilter $value): void {
        $this->getBackingStore()->set('elementFilter', $value);
    }

    /**
     * Sets the ElementPropertyLeaf property value. Composed type representation for type ElementPropertyLeaf
     * @param ElementPropertyLeaf|null $value Value to set for the ElementPropertyLeaf property.
    */
    public function setElementPropertyLeaf(?ElementPropertyLeaf $value): void {
        $this->getBackingStore()->set('elementPropertyLeaf', $value);
    }

}
