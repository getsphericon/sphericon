<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A test of one property of an Event: whose it is in `of`, its key in a field of its own, so akey holding a dot is one key
*/
class WaitForEventPropertyLeafInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WaitForEventPropertyLeafInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WaitForEventPropertyLeafInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WaitForEventPropertyLeafInput {
        return new WaitForEventPropertyLeafInput();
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
            'key' => fn(ParseNode $n) => $o->setKey($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(WaitForEventPropertyLeafInput_kind::class)),
            'of' => fn(ParseNode $n) => $o->setOf($n->getObjectValue([WaitForEventPropertySourceInput::class, 'createFromDiscriminatorValue'])),
            'test' => fn(ParseNode $n) => $o->setTest($n->getObjectValue([EventPropertyTestInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the key property value. The property's key
     * @return string|null
    */
    public function getKey(): ?string {
        $val = $this->getBackingStore()->get('key');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'key'");
    }

    /**
     * Gets the kind property value. The kind property
     * @return WaitForEventPropertyLeafInput_kind|null
    */
    public function getKind(): ?WaitForEventPropertyLeafInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof WaitForEventPropertyLeafInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the of property value. Whose property it is
     * @return WaitForEventPropertySourceInput|null
    */
    public function getOf(): ?WaitForEventPropertySourceInput {
        $val = $this->getBackingStore()->get('of');
        if (is_null($val) || $val instanceof WaitForEventPropertySourceInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'of'");
    }

    /**
     * Gets the test property value. What it asks of the property's value
     * @return EventPropertyTestInput|null
    */
    public function getTest(): ?EventPropertyTestInput {
        $val = $this->getBackingStore()->get('test');
        if (is_null($val) || $val instanceof EventPropertyTestInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'test'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('key', $this->getKey());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeObjectValue('of', $this->getOf());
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
     * Sets the key property value. The property's key
     * @param string|null $value Value to set for the key property.
    */
    public function setKey(?string $value): void {
        $this->getBackingStore()->set('key', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param WaitForEventPropertyLeafInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?WaitForEventPropertyLeafInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the of property value. Whose property it is
     * @param WaitForEventPropertySourceInput|null $value Value to set for the of property.
    */
    public function setOf(?WaitForEventPropertySourceInput $value): void {
        $this->getBackingStore()->set('of', $value);
    }

    /**
     * Sets the test property value. What it asks of the property's value
     * @param EventPropertyTestInput|null $value Value to set for the test property.
    */
    public function setTest(?EventPropertyTestInput $value): void {
        $this->getBackingStore()->set('test', $value);
    }

}
