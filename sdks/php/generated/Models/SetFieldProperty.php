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
 * A Set field that copies one property of an Event: whose it is in `subject`, its key in a fieldof its own, so a key holding a dot is one key. A Rule admits only the Event it fired on. Wherethe Event lacks the property, the Action is skipped with `no_property`; where the Customfield's type does not read the value, with `type_mismatch`; where the field is gone from thecatalogue, with `no_field`.
*/
class SetFieldProperty implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SetFieldProperty and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SetFieldProperty
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SetFieldProperty {
        return new SetFieldProperty();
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
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(SetFieldProperty_kind::class)),
            'subject' => fn(ParseNode $n) => $o->setSubject($n->getObjectValue([RulePropertySource::class, 'createFromDiscriminatorValue'])),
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
     * @return SetFieldProperty_kind|null
    */
    public function getKind(): ?SetFieldProperty_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof SetFieldProperty_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the subject property value. Whose property it is
     * @return RulePropertySource|null
    */
    public function getSubject(): ?RulePropertySource {
        $val = $this->getBackingStore()->get('subject');
        if (is_null($val) || $val instanceof RulePropertySource) {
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
     * @param SetFieldProperty_kind|null $value Value to set for the kind property.
    */
    public function setKind(?SetFieldProperty_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the subject property value. Whose property it is
     * @param RulePropertySource|null $value Value to set for the subject property.
    */
    public function setSubject(?RulePropertySource $value): void {
        $this->getBackingStore()->set('subject', $value);
    }

}
