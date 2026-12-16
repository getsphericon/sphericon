<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A test of one property of an Event: whose it is in `of`, its key in a field of its own, so akey holding a dot is one key
*/
class WaitForEventPropertyLeaf implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WaitForEventPropertyLeaf and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WaitForEventPropertyLeaf
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WaitForEventPropertyLeaf {
        return new WaitForEventPropertyLeaf();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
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
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(WaitForEventPropertyLeaf_kind::class)),
            'of' => fn(ParseNode $n) => $o->setOf($n->getObjectValue([WaitForEventPropertySource::class, 'createFromDiscriminatorValue'])),
            'test' => fn(ParseNode $n) => $o->setTest($n->getObjectValue([EventPropertyTest::class, 'createFromDiscriminatorValue'])),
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
     * @return WaitForEventPropertyLeaf_kind|null
    */
    public function getKind(): ?WaitForEventPropertyLeaf_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof WaitForEventPropertyLeaf_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the of property value. Whose property it is
     * @return WaitForEventPropertySource|null
    */
    public function getOf(): ?WaitForEventPropertySource {
        $val = $this->getBackingStore()->get('of');
        if (is_null($val) || $val instanceof WaitForEventPropertySource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'of'");
    }

    /**
     * Gets the test property value. What it asks of the property's value
     * @return EventPropertyTest|null
    */
    public function getTest(): ?EventPropertyTest {
        $val = $this->getBackingStore()->get('test');
        if (is_null($val) || $val instanceof EventPropertyTest) {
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
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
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
     * @param WaitForEventPropertyLeaf_kind|null $value Value to set for the kind property.
    */
    public function setKind(?WaitForEventPropertyLeaf_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the of property value. Whose property it is
     * @param WaitForEventPropertySource|null $value Value to set for the of property.
    */
    public function setOf(?WaitForEventPropertySource $value): void {
        $this->getBackingStore()->set('of', $value);
    }

    /**
     * Sets the test property value. What it asks of the property's value
     * @param EventPropertyTest|null $value Value to set for the test property.
    */
    public function setTest(?EventPropertyTest $value): void {
        $this->getBackingStore()->set('test', $value);
    }

}
