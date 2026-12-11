<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A test of a Contact's Orders (ADR 0162): how many they placed, the net revenue of those in a currency, or when the last one was placed.The window and the last one read an Order's placement time, the source time of its`Order Completed`.
*/
class OrderLeafInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new OrderLeafInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return OrderLeafInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): OrderLeafInput {
        return new OrderLeafInput();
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
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(OrderLeafInput_kind::class)),
            'test' => fn(ParseNode $n) => $o->setTest($n->getObjectValue([OrderTestInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return OrderLeafInput_kind|null
    */
    public function getKind(): ?OrderLeafInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof OrderLeafInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the test property value. What it measures and the bound
     * @return OrderTestInput|null
    */
    public function getTest(): ?OrderTestInput {
        $val = $this->getBackingStore()->get('test');
        if (is_null($val) || $val instanceof OrderTestInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'test'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeObjectValue('test', $this->getTest());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the kind property value. The kind property
     * @param OrderLeafInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?OrderLeafInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the test property value. What it measures and the bound
     * @param OrderTestInput|null $value Value to set for the test property.
    */
    public function setTest(?OrderTestInput $value): void {
        $this->getBackingStore()->set('test', $value);
    }

}
