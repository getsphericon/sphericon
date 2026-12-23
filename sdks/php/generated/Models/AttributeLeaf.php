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
 * A test of a Contact's text attribute
*/
class AttributeLeaf implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AttributeLeaf and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AttributeLeaf
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AttributeLeaf {
        return new AttributeLeaf();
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
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(AttributeLeaf_kind::class)),
            'test' => fn(ParseNode $n) => $o->setTest($n->getObjectValue([AttributeTest::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return AttributeLeaf_kind|null
    */
    public function getKind(): ?AttributeLeaf_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof AttributeLeaf_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the test property value. What it asks of the attribute
     * @return AttributeTest|null
    */
    public function getTest(): ?AttributeTest {
        $val = $this->getBackingStore()->get('test');
        if (is_null($val) || $val instanceof AttributeTest) {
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
     * @param AttributeLeaf_kind|null $value Value to set for the kind property.
    */
    public function setKind(?AttributeLeaf_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the test property value. What it asks of the attribute
     * @param AttributeTest|null $value Value to set for the test property.
    */
    public function setTest(?AttributeTest $value): void {
        $this->getBackingStore()->set('test', $value);
    }

}
