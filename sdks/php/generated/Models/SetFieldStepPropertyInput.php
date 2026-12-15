<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A Set field Step's copy of one property, as a request writes it
*/
class SetFieldStepPropertyInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SetFieldStepPropertyInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SetFieldStepPropertyInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SetFieldStepPropertyInput {
        return new SetFieldStepPropertyInput();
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
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(SetFieldStepPropertyInput_kind::class)),
            'subject' => fn(ParseNode $n) => $o->setSubject($n->getObjectValue([StepPropertySourceInput::class, 'createFromDiscriminatorValue'])),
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
     * @return SetFieldStepPropertyInput_kind|null
    */
    public function getKind(): ?SetFieldStepPropertyInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof SetFieldStepPropertyInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the subject property value. Whose property it is: `trigger`, `awaited` with the name of a Wait for event, or `http` with the name of an HTTP step, that can come before the Step (refused on save otherwise)
     * @return StepPropertySourceInput|null
    */
    public function getSubject(): ?StepPropertySourceInput {
        $val = $this->getBackingStore()->get('subject');
        if (is_null($val) || $val instanceof StepPropertySourceInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'subject'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('key', $this->getKey());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeObjectValue('subject', $this->getSubject());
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
     * @param SetFieldStepPropertyInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?SetFieldStepPropertyInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the subject property value. Whose property it is: `trigger`, `awaited` with the name of a Wait for event, or `http` with the name of an HTTP step, that can come before the Step (refused on save otherwise)
     * @param StepPropertySourceInput|null $value Value to set for the subject property.
    */
    public function setSubject(?StepPropertySourceInput $value): void {
        $this->getBackingStore()->set('subject', $value);
    }

}
