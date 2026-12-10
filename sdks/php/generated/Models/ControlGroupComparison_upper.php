<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\ParseNodeHelper;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Composed type wrapper for classes ControlGroupComparison_upperMember1, float
*/
class ControlGroupComparison_upper implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ControlGroupComparison_upper and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ControlGroupComparison_upper
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ControlGroupComparison_upper {
        $result = new ControlGroupComparison_upper();
        if ($parseNode->getFloatValue() !== null) {
            $result->setDouble($parseNode->getFloatValue());
        } else {
            $result->setControlGroupComparisonUpperMember1(new ControlGroupComparison_upperMember1());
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
     * Gets the ControlGroupComparison_upperMember1 property value. Composed type representation for type ControlGroupComparison_upperMember1
     * @return ControlGroupComparison_upperMember1|null
    */
    public function getControlGroupComparisonUpperMember1(): ?ControlGroupComparison_upperMember1 {
        $val = $this->getBackingStore()->get('controlGroupComparison_upperMember1');
        if (is_null($val) || $val instanceof ControlGroupComparison_upperMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'controlGroupComparison_upperMember1'");
    }

    /**
     * Gets the double property value. Composed type representation for type float
     * @return float|null
    */
    public function getDouble(): ?float {
        $val = $this->getBackingStore()->get('double');
        if (is_null($val) || is_float($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'double'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getControlGroupComparisonUpperMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getControlGroupComparisonUpperMember1());
        }
        return [];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getDouble() !== null) {
            $writer->writeFloatValue(null, $this->getDouble());
        } else {
            $writer->writeObjectValue(null, $this->getControlGroupComparisonUpperMember1());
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
     * Sets the ControlGroupComparison_upperMember1 property value. Composed type representation for type ControlGroupComparison_upperMember1
     * @param ControlGroupComparison_upperMember1|null $value Value to set for the ControlGroupComparison_upperMember1 property.
    */
    public function setControlGroupComparisonUpperMember1(?ControlGroupComparison_upperMember1 $value): void {
        $this->getBackingStore()->set('controlGroupComparison_upperMember1', $value);
    }

    /**
     * Sets the double property value. Composed type representation for type float
     * @param float|null $value Value to set for the double property.
    */
    public function setDouble(?float $value): void {
        $this->getBackingStore()->set('double', $value);
    }

}
