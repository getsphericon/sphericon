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
 * A Set field Step that copies one property of an Event: whose it is in `subject`, its key in a field of its own, so a key holding a dot is one key. `trigger` is the Event the Enrollment began with. `awaited` is the Event the Wait for event it names arrived on, which must be one that can come before the Step; where the Enrollment keeps no copy of it (the wait timed out), the Step is skipped with `no_property`, as it is where the Event lacks the property.
*/
class SetFieldStepProperty implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SetFieldStepProperty and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SetFieldStepProperty
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SetFieldStepProperty {
        return new SetFieldStepProperty();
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
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(SetFieldStepProperty_kind::class)),
            'subject' => fn(ParseNode $n) => $o->setSubject($n->getObjectValue([StepPropertySource::class, 'createFromDiscriminatorValue'])),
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
     * @return SetFieldStepProperty_kind|null
    */
    public function getKind(): ?SetFieldStepProperty_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof SetFieldStepProperty_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the subject property value. Whose property it is
     * @return StepPropertySource|null
    */
    public function getSubject(): ?StepPropertySource {
        $val = $this->getBackingStore()->get('subject');
        if (is_null($val) || $val instanceof StepPropertySource) {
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
     * @param SetFieldStepProperty_kind|null $value Value to set for the kind property.
    */
    public function setKind(?SetFieldStepProperty_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the subject property value. Whose property it is
     * @param StepPropertySource|null $value Value to set for the subject property.
    */
    public function setSubject(?StepPropertySource $value): void {
        $this->getBackingStore()->set('subject', $value);
    }

}
