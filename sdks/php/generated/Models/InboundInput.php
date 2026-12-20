<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The Inbound adapter to read provider callbacks with, and its settings. Changing the adapter requires its settings in full: no secret carries over. A blank secret stays as saved; a new value rotates it
*/
class InboundInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new InboundInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return InboundInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): InboundInput {
        return new InboundInput();
    }

    /**
     * Gets the adapter property value. The adapter's name, as the Provider's manifest in the provider catalog lists it
     * @return string|null
    */
    public function getAdapter(): ?string {
        $val = $this->getBackingStore()->get('adapter');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'adapter'");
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
            'adapter' => fn(ParseNode $n) => $o->setAdapter($n->getStringValue()),
            'values' => fn(ParseNode $n) => $o->setValues($n->getObjectValue([InboundValues::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the values property value. The value of each field of an Inbound adapter, by the property names of the adapter's schema in the provider catalog; a secret is a field the schema marks `writeOnly`
     * @return InboundValues|null
    */
    public function getValues(): ?InboundValues {
        $val = $this->getBackingStore()->get('values');
        if (is_null($val) || $val instanceof InboundValues) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'values'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('adapter', $this->getAdapter());
        $writer->writeObjectValue('values', $this->getValues());
    }

    /**
     * Sets the adapter property value. The adapter's name, as the Provider's manifest in the provider catalog lists it
     * @param string|null $value Value to set for the adapter property.
    */
    public function setAdapter(?string $value): void {
        $this->getBackingStore()->set('adapter', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the values property value. The value of each field of an Inbound adapter, by the property names of the adapter's schema in the provider catalog; a secret is a field the schema marks `writeOnly`
     * @param InboundValues|null $value Value to set for the values property.
    */
    public function setValues(?InboundValues $value): void {
        $this->getBackingStore()->set('values', $value);
    }

}
