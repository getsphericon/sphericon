<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * An Action that sets a Custom field, as a request writes it. A key the catalogue has no fieldof, and a literal the field's type does not read, are refused.
*/
class SetFieldActionInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SetFieldActionInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SetFieldActionInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SetFieldActionInput {
        return new SetFieldActionInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the field property value. The Custom field's key, one of the Workspace's catalogue
     * @return string|null
    */
    public function getField(): ?string {
        $val = $this->getBackingStore()->get('field');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'field'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'field' => fn(ParseNode $n) => $o->setField($n->getStringValue()),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(SetFieldActionInput_type::class)),
            'value' => fn(ParseNode $n) => $o->setValue($n->getObjectValue([SetFieldValueInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the type property value. The type property
     * @return SetFieldActionInput_type|null
    */
    public function getType(): ?SetFieldActionInput_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof SetFieldActionInput_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Gets the value property value. What it writes
     * @return SetFieldValueInput|null
    */
    public function getValue(): ?SetFieldValueInput {
        $val = $this->getBackingStore()->get('value');
        if (is_null($val) || $val instanceof SetFieldValueInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'value'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('field', $this->getField());
        $writer->writeEnumValue('type', $this->getType());
        $writer->writeObjectValue('value', $this->getValue());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the field property value. The Custom field's key, one of the Workspace's catalogue
     * @param string|null $value Value to set for the field property.
    */
    public function setField(?string $value): void {
        $this->getBackingStore()->set('field', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param SetFieldActionInput_type|null $value Value to set for the type property.
    */
    public function setType(?SetFieldActionInput_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

    /**
     * Sets the value property value. What it writes
     * @param SetFieldValueInput|null $value Value to set for the value property.
    */
    public function setValue(?SetFieldValueInput $value): void {
        $this->getBackingStore()->set('value', $value);
    }

}
