<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A test of the Contact's date of birth
*/
class BirthdayLeafInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new BirthdayLeafInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return BirthdayLeafInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): BirthdayLeafInput {
        return new BirthdayLeafInput();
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
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(BirthdayLeafInput_kind::class)),
            'test' => fn(ParseNode $n) => $o->setTest($n->getObjectValue([BirthdayTestInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return BirthdayLeafInput_kind|null
    */
    public function getKind(): ?BirthdayLeafInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof BirthdayLeafInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the test property value. What it asks of the birthday
     * @return BirthdayTestInput|null
    */
    public function getTest(): ?BirthdayTestInput {
        $val = $this->getBackingStore()->get('test');
        if (is_null($val) || $val instanceof BirthdayTestInput) {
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
     * @param BirthdayLeafInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?BirthdayLeafInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the test property value. What it asks of the birthday
     * @param BirthdayTestInput|null $value Value to set for the test property.
    */
    public function setTest(?BirthdayTestInput $value): void {
        $this->getBackingStore()->set('test', $value);
    }

}
