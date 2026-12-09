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
 * A test of the Contact's date of birth
*/
class BirthdayLeaf implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new BirthdayLeaf and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return BirthdayLeaf
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): BirthdayLeaf {
        return new BirthdayLeaf();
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
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(BirthdayLeaf_kind::class)),
            'test' => fn(ParseNode $n) => $o->setTest($n->getObjectValue([BirthdayTest::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return BirthdayLeaf_kind|null
    */
    public function getKind(): ?BirthdayLeaf_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof BirthdayLeaf_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the test property value. What it asks of the birthday
     * @return BirthdayTest|null
    */
    public function getTest(): ?BirthdayTest {
        $val = $this->getBackingStore()->get('test');
        if (is_null($val) || $val instanceof BirthdayTest) {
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
     * Sets the kind property value. The kind property
     * @param BirthdayLeaf_kind|null $value Value to set for the kind property.
    */
    public function setKind(?BirthdayLeaf_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the test property value. What it asks of the birthday
     * @param BirthdayTest|null $value Value to set for the test property.
    */
    public function setTest(?BirthdayTest $value): void {
        $this->getBackingStore()->set('test', $value);
    }

}
