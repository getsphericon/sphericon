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
 * An Action that gives one Custom field of the Contact a value, or clears it. It never creates aCustom field and never writes a core attribute.
*/
class SetFieldAction implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SetFieldAction and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SetFieldAction
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SetFieldAction {
        return new SetFieldAction();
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
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(SetFieldAction_type::class)),
            'value' => fn(ParseNode $n) => $o->setValue($n->getObjectValue([SetFieldValue::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the type property value. The type property
     * @return SetFieldAction_type|null
    */
    public function getType(): ?SetFieldAction_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof SetFieldAction_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Gets the value property value. What it writes
     * @return SetFieldValue|null
    */
    public function getValue(): ?SetFieldValue {
        $val = $this->getBackingStore()->get('value');
        if (is_null($val) || $val instanceof SetFieldValue) {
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
     * Sets the field property value. The Custom field's key, one of the Workspace's catalogue
     * @param string|null $value Value to set for the field property.
    */
    public function setField(?string $value): void {
        $this->getBackingStore()->set('field', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param SetFieldAction_type|null $value Value to set for the type property.
    */
    public function setType(?SetFieldAction_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

    /**
     * Sets the value property value. What it writes
     * @param SetFieldValue|null $value Value to set for the value property.
    */
    public function setValue(?SetFieldValue $value): void {
        $this->getBackingStore()->set('value', $value);
    }

}
