<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A test of a Contact's text attribute
*/
class AttributeLeafInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AttributeLeafInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AttributeLeafInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AttributeLeafInput {
        return new AttributeLeafInput();
    }

    /**
     * Gets the attribute property value. The attribute tested. A Contact holds a `country` as its ISO 3166-1 alpha-2 code (`DE`), a`locale` as a language tag (`en-US`), a `time_zone` as an IANA name (`Europe/Berlin`) and a `phone`as an E.164 number (`+4930123456`).
     * @return ContactAttribute|null
    */
    public function getAttribute(): ?ContactAttribute {
        $val = $this->getBackingStore()->get('attribute');
        if (is_null($val) || $val instanceof ContactAttribute) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'attribute'");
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
            'attribute' => fn(ParseNode $n) => $o->setAttribute($n->getEnumValue(ContactAttribute::class)),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(AttributeLeafInput_kind::class)),
            'test' => fn(ParseNode $n) => $o->setTest($n->getObjectValue([AttributeTestInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return AttributeLeafInput_kind|null
    */
    public function getKind(): ?AttributeLeafInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof AttributeLeafInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the test property value. What it asks of the attribute
     * @return AttributeTestInput|null
    */
    public function getTest(): ?AttributeTestInput {
        $val = $this->getBackingStore()->get('test');
        if (is_null($val) || $val instanceof AttributeTestInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'test'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('attribute', $this->getAttribute());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeObjectValue('test', $this->getTest());
    }

    /**
     * Sets the attribute property value. The attribute tested. A Contact holds a `country` as its ISO 3166-1 alpha-2 code (`DE`), a`locale` as a language tag (`en-US`), a `time_zone` as an IANA name (`Europe/Berlin`) and a `phone`as an E.164 number (`+4930123456`).
     * @param ContactAttribute|null $value Value to set for the attribute property.
    */
    public function setAttribute(?ContactAttribute $value): void {
        $this->getBackingStore()->set('attribute', $value);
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
     * @param AttributeLeafInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?AttributeLeafInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the test property value. What it asks of the attribute
     * @param AttributeTestInput|null $value Value to set for the test property.
    */
    public function setTest(?AttributeTestInput $value): void {
        $this->getBackingStore()->set('test', $value);
    }

}
