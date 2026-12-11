<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A test of when a Contact's last Order was placed: a Contact with no Order, or only cancelledones, matches none of them (ADR 0162)
*/
class OrderLastTestInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new OrderLastTestInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return OrderLastTestInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): OrderLastTestInput {
        return new OrderLastTestInput();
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
        $o = $this;
        return  [
            'measure' => fn(ParseNode $n) => $o->setMeasure($n->getEnumValue(OrderLastTestInput_measure::class)),
            'when' => fn(ParseNode $n) => $o->setWhen($n->getObjectValue([OrderLastWhenInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the measure property value. The measure property
     * @return OrderLastTestInput_measure|null
    */
    public function getMeasure(): ?OrderLastTestInput_measure {
        $val = $this->getBackingStore()->get('measure');
        if (is_null($val) || $val instanceof OrderLastTestInput_measure) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'measure'");
    }

    /**
     * Gets the when property value. Before or after a moment, or within the last days, of the placement of the last Order
     * @return OrderLastWhenInput|null
    */
    public function getWhen(): ?OrderLastWhenInput {
        $val = $this->getBackingStore()->get('when');
        if (is_null($val) || $val instanceof OrderLastWhenInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'when'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('measure', $this->getMeasure());
        $writer->writeObjectValue('when', $this->getWhen());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the measure property value. The measure property
     * @param OrderLastTestInput_measure|null $value Value to set for the measure property.
    */
    public function setMeasure(?OrderLastTestInput_measure $value): void {
        $this->getBackingStore()->set('measure', $value);
    }

    /**
     * Sets the when property value. Before or after a moment, or within the last days, of the placement of the last Order
     * @param OrderLastWhenInput|null $value Value to set for the when property.
    */
    public function setWhen(?OrderLastWhenInput $value): void {
        $this->getBackingStore()->set('when', $value);
    }

}
